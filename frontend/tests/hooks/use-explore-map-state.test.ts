import {
  getExploreRegionSearchRadiusMeters,
  shouldRefetchExploreRegion,
} from '@/hooks/use-explore-map-state';

describe('useExploreMapState map fetch helpers', () => {
  it('expands search radius to cover a zoomed-out viewport', () => {
    const radius = getExploreRegionSearchRadiusMeters(
      {
        latitude: 37.7749,
        longitude: -122.4194,
        latitudeDelta: 0.14,
        longitudeDelta: 0.14,
      },
      1200,
    );

    expect(radius).toBeGreaterThan(9000);
  });

  it('refetches when zoom changes even if the map center does not move', () => {
    const lastRegion = {
      latitude: 37.7749,
      longitude: -122.4194,
      latitudeDelta: 0.012,
      longitudeDelta: 0.012,
    };
    const nextRegion = {
      ...lastRegion,
      latitudeDelta: 0.06,
      longitudeDelta: 0.06,
    };

    expect(shouldRefetchExploreRegion(lastRegion, nextRegion, 1200)).toBe(true);
  });
});
