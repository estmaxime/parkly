import type { ExploreParkingItem } from '@/services/parking';
import {
  buildExploreMapClusters,
  type ExploreMapClusterNode,
  regionFromMapCluster,
} from '@/utils/explore-clusters';

const SPOTS: ExploreParkingItem[] = [
  {
    id: '1',
    title: 'One',
    addressShort: 'One St',
    latitude: 48.1486,
    longitude: 17.1077,
    priceFrom: 4,
    pricingMode: 'per_hour',
    ratingAvg: 4.8,
    ratingCount: 12,
    distanceMeters: 100,
    coverPhotoId: null,
  },
  {
    id: '2',
    title: 'Two',
    addressShort: 'Two St',
    latitude: 48.149,
    longitude: 17.108,
    priceFrom: 5,
    pricingMode: 'per_hour',
    ratingAvg: 4.7,
    ratingCount: 10,
    distanceMeters: 120,
    coverPhotoId: null,
  },
  {
    id: '3',
    title: 'Three',
    addressShort: 'Three St',
    latitude: 48.16,
    longitude: 17.12,
    priceFrom: 6,
    pricingMode: 'per_hour',
    ratingAvg: 4.6,
    ratingCount: 8,
    distanceMeters: 700,
    coverPhotoId: null,
  },
];

describe('explore map clustering', () => {
  it('clusters nearby projected parking markers in screen space', () => {
    const nodes = buildExploreMapClusters(
      SPOTS,
      {
        '1': { x: 100, y: 100 },
        '2': { x: 124, y: 112 },
        '3': { x: 320, y: 280 },
      },
      null,
    );

    expect(nodes).toHaveLength(2);
    expect(nodes[0]).toEqual(
      expect.objectContaining({
        id: 'cluster:1-2',
        kind: 'cluster',
        point: { x: 112, y: 106 },
      }),
    );
    expect((nodes[0] as ExploreMapClusterNode).spots.map((spot) => spot.id)).toEqual(['1', '2']);
    expect(nodes[1]).toEqual(
      expect.objectContaining({
        id: 'marker:3',
        kind: 'marker',
      }),
    );
  });

  it('keeps the selected parking as an individual marker above clusters', () => {
    const nodes = buildExploreMapClusters(
      SPOTS,
      {
        '1': { x: 100, y: 100 },
        '2': { x: 124, y: 112 },
        '3': { x: 320, y: 280 },
      },
      '1',
    );

    expect(nodes.map((node) => node.id)).toEqual(['marker:2', 'marker:3', 'marker:1']);
  });

  it('builds a zoom target around clustered parking spots', () => {
    const [cluster] = buildExploreMapClusters(
      SPOTS.slice(0, 2),
      {
        '1': { x: 100, y: 100 },
        '2': { x: 124, y: 112 },
      },
      null,
    );

    const region = regionFromMapCluster(cluster as ExploreMapClusterNode, {
      latitude: 48.1488,
      latitudeDelta: 0.012,
      longitude: 17.1078,
      longitudeDelta: 0.012,
    });

    expect(region?.latitude).toBeCloseTo(48.1488);
    expect(region?.latitudeDelta).toBeCloseTo(0.0054);
    expect(region?.longitude).toBeCloseTo(17.10785);
    expect(region?.longitudeDelta).toBeCloseTo(0.0054);
  });
});
