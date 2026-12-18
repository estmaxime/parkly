import React, { forwardRef, useEffect, useImperativeHandle, useRef, useState } from 'react';
import type { LayoutChangeEvent, ViewProps } from 'react-native';
import { Pressable } from 'react-native';

import type { MapPoint, MapRegion } from '@/types/map';
import type { Coordinate } from '@/utils/geo';

export type ExploreMapViewHandle = {
  animateToRegion(region: MapRegion, duration?: number): void;
  pointForCoordinate(coordinate: Coordinate): Promise<MapPoint>;
};

type ExploreMapViewProps = ViewProps & {
  followsUserLocation?: boolean;
  initialRegion: MapRegion;
  onMapReady?: () => void;
  onPanDrag?: () => void;
  onPress?: () => void;
  onRegionChange?: (region: MapRegion) => void;
  onRegionChangeComplete?: (region: MapRegion) => void;
  pitchEnabled?: boolean;
  rotateEnabled?: boolean;
  showsCompass?: boolean;
  showsUserLocation?: boolean;
  tintColor?: string;
  toolbarEnabled?: boolean;
  userInterfaceStyle?: 'dark' | 'light';
  userLocationAnnotationTitle?: string;
  zoomEnabled?: boolean;
};

export const ExploreMapView = forwardRef<ExploreMapViewHandle, ExploreMapViewProps>(
  function ExploreMapView(
    {
      initialRegion,
      onLayout,
      onMapReady,
      onPress,
      onRegionChange,
      onRegionChangeComplete,
      style,
      ...props
    },
    ref,
  ) {
    const regionRef = useRef(initialRegion);
    const [layout, setLayout] = useState({ height: 1, width: 1 });

    useEffect(() => {
      onMapReady?.();
    }, [onMapReady]);

    useImperativeHandle(
      ref,
      () => ({
        animateToRegion(region) {
          regionRef.current = region;
          onRegionChange?.(region);
          onRegionChangeComplete?.(region);
        },
        async pointForCoordinate(coordinate) {
          const region = regionRef.current;
          return {
            x:
              layout.width / 2 +
              ((coordinate.longitude - region.longitude) / region.longitudeDelta) * layout.width,
            y:
              layout.height / 2 -
              ((coordinate.latitude - region.latitude) / region.latitudeDelta) * layout.height,
          };
        },
      }),
      [layout.height, layout.width, onRegionChange, onRegionChangeComplete],
    );

    const handleLayout = (event: LayoutChangeEvent) => {
      setLayout({
        height: Math.max(1, event.nativeEvent.layout.height),
        width: Math.max(1, event.nativeEvent.layout.width),
      });
      onLayout?.(event);
    };

    return (
      <Pressable
        {...props}
        accessibilityRole="image"
        onLayout={handleLayout}
        onPress={onPress}
        style={style}
      />
    );
  },
);
