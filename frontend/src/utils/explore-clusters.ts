import type { ExploreParkingItem } from '@/services/parking';
import type { MapPoint, MapRegion } from '@/types/map';

export const DEFAULT_EXPLORE_CLUSTER_RADIUS = 56;
const MIN_CLUSTER_EXPANSION_DELTA = 0.0008;

export type ExploreMapMarkerNode = {
  id: string;
  kind: 'marker';
  point: MapPoint;
  spot: ExploreParkingItem;
};

export type ExploreMapClusterNode = {
  id: string;
  kind: 'cluster';
  point: MapPoint;
  spots: ExploreParkingItem[];
};

export type ExploreMapNode = ExploreMapMarkerNode | ExploreMapClusterNode;

type ClusterWorkItem = {
  point: MapPoint;
  spots: ExploreParkingItem[];
  sumX: number;
  sumY: number;
};

type BuildExploreMapClustersOptions = {
  clusterRadius?: number;
};

export function buildExploreMapClusters(
  spots: ExploreParkingItem[],
  markerPoints: Record<string, MapPoint>,
  selectedParkingId: string | null,
  { clusterRadius = DEFAULT_EXPLORE_CLUSTER_RADIUS }: BuildExploreMapClustersOptions = {},
): ExploreMapNode[] {
  const radius = Math.max(0, clusterRadius);
  const radiusSquared = radius * radius;
  const clusters: ClusterWorkItem[] = [];
  let selectedMarker: ExploreMapMarkerNode | null = null;

  for (const spot of spots) {
    const point = markerPoints[spot.id];
    if (!isUsablePoint(point)) {
      continue;
    }

    if (spot.id === selectedParkingId) {
      selectedMarker = { id: `marker:${spot.id}`, kind: 'marker', point, spot };
      continue;
    }

    if (radius === 0) {
      clusters.push({ point, spots: [spot], sumX: point.x, sumY: point.y });
      continue;
    }

    const cluster = findNearestCluster(clusters, point, radiusSquared);
    if (!cluster) {
      clusters.push({ point, spots: [spot], sumX: point.x, sumY: point.y });
      continue;
    }

    cluster.spots.push(spot);
    cluster.sumX += point.x;
    cluster.sumY += point.y;
    cluster.point = {
      x: cluster.sumX / cluster.spots.length,
      y: cluster.sumY / cluster.spots.length,
    };
  }

  const nodes = clusters.map((cluster): ExploreMapNode => {
    if (cluster.spots.length === 1) {
      const spot = cluster.spots[0]!;
      return {
        id: `marker:${spot.id}`,
        kind: 'marker',
        point: cluster.point,
        spot,
      };
    }

    return {
      id: getClusterNodeId(cluster.spots),
      kind: 'cluster',
      point: cluster.point,
      spots: cluster.spots,
    };
  });

  if (selectedMarker) {
    nodes.push(selectedMarker);
  }

  return nodes;
}

export function regionFromMapCluster(
  cluster: ExploreMapClusterNode,
  currentRegion: MapRegion,
): MapRegion | null {
  if (cluster.spots.length === 0) {
    return null;
  }

  const first = cluster.spots[0]!;
  let minLatitude = first.latitude;
  let maxLatitude = first.latitude;
  let minLongitude = first.longitude;
  let maxLongitude = first.longitude;

  for (const spot of cluster.spots.slice(1)) {
    minLatitude = Math.min(minLatitude, spot.latitude);
    maxLatitude = Math.max(maxLatitude, spot.latitude);
    minLongitude = Math.min(minLongitude, spot.longitude);
    maxLongitude = Math.max(maxLongitude, spot.longitude);
  }

  return {
    latitude: (minLatitude + maxLatitude) / 2,
    latitudeDelta: Math.max(
      MIN_CLUSTER_EXPANSION_DELTA,
      (maxLatitude - minLatitude) * 1.8,
      currentRegion.latitudeDelta * 0.45,
    ),
    longitude: (minLongitude + maxLongitude) / 2,
    longitudeDelta: Math.max(
      MIN_CLUSTER_EXPANSION_DELTA,
      (maxLongitude - minLongitude) * 1.8,
      currentRegion.longitudeDelta * 0.45,
    ),
  };
}

function findNearestCluster(
  clusters: ClusterWorkItem[],
  point: MapPoint,
  radiusSquared: number,
): ClusterWorkItem | null {
  let nearest: ClusterWorkItem | null = null;
  let nearestDistance = Number.POSITIVE_INFINITY;

  for (const cluster of clusters) {
    const distance = squaredDistance(point, cluster.point);
    if (distance <= radiusSquared && distance < nearestDistance) {
      nearest = cluster;
      nearestDistance = distance;
    }
  }

  return nearest;
}

function squaredDistance(a: MapPoint, b: MapPoint): number {
  const x = a.x - b.x;
  const y = a.y - b.y;
  return x * x + y * y;
}

function getClusterNodeId(spots: ExploreParkingItem[]): string {
  return `cluster:${spots.length}:${hashClusterSpotIds(spots)}`;
}

function hashClusterSpotIds(spots: ExploreParkingItem[]): string {
  let hash = 2166136261;

  for (const spot of spots) {
    for (let index = 0; index < spot.id.length; index += 1) {
      hash ^= spot.id.charCodeAt(index);
      hash = Math.imul(hash, 16777619);
    }
    hash ^= 31;
    hash = Math.imul(hash, 16777619);
  }

  return (hash >>> 0).toString(36);
}

function isUsablePoint(point: MapPoint | undefined): point is MapPoint {
  return !!point && Number.isFinite(point.x) && Number.isFinite(point.y);
}
