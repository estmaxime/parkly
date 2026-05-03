import React, { forwardRef } from 'react';
import MapView from 'react-native-maps';

import type { MapPoint, MapRegion } from '@/types/map';
import type { Coordinate } from '@/utils/geo';

export type ExploreMapViewHandle = MapView & {
  animateToRegion(region: MapRegion, duration?: number): void;
  pointForCoordinate(coordinate: Coordinate): Promise<MapPoint>;
};

type ExploreMapViewProps = React.ComponentProps<typeof MapView>;

export const ExploreMapView = forwardRef<ExploreMapViewHandle, ExploreMapViewProps>(
  function ExploreMapView(props, ref) {
    return <MapView ref={ref as React.Ref<MapView>} {...props} />;
  },
);
