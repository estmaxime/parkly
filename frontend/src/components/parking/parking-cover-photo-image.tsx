import { Image } from 'expo-image';
import { useEffect, useRef, useState } from 'react';
import type { ImageStyle, StyleProp } from 'react-native';

import { config } from '@/config/env';
import { resolveBackendUrl } from '@/services/shared/http';
import { parkingApi } from '@/store/api/parking-api';
import { useAppDispatch } from '@/store/hooks';

const PLACEHOLDER = require('@/assets/images/garage-spot.png');

type ParkingCoverPhotoImageProps = {
  photoId: string | null | undefined;
  style?: StyleProp<ImageStyle>;
  contentFit?: 'cover' | 'contain' | 'fill';
};

function isHttpUrl(value: string): boolean {
  return value.startsWith('http://') || value.startsWith('https://');
}

function isRelativeUrl(value: string): boolean {
  return (
    value.startsWith('/') ||
    value.startsWith('./') ||
    value.startsWith('../') ||
    value.includes('/')
  );
}

export function ParkingCoverPhotoImage({
  photoId,
  style,
  contentFit = 'cover',
}: ParkingCoverPhotoImageProps) {
  const dispatch = useAppDispatch();
  const [imageUri, setImageUri] = useState<string | null>(null);
  const activePhotoId = useRef<string | null>(null);

  useEffect(() => {
    if (!photoId) {
      setImageUri(null);
      return;
    }

    if (isHttpUrl(photoId)) {
      setImageUri(photoId);
      return;
    }

    if (config.EXPO_PUBLIC_API_URL && isRelativeUrl(photoId)) {
      setImageUri(resolveBackendUrl(photoId, config.EXPO_PUBLIC_API_URL).toString());
      return;
    }

    activePhotoId.current = photoId;
    setImageUri(null);
    dispatch(parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate(photoId))
      .then((result) => {
        if (activePhotoId.current !== photoId) return;
        if ('data' in result && result.data) {
          setImageUri(result.data);
        }
      })
      .catch(() => {});

    return () => {
      activePhotoId.current = null;
    };
  }, [photoId, dispatch]);

  return (
    <Image
      source={imageUri ? { uri: imageUri } : PLACEHOLDER}
      contentFit={contentFit}
      style={style}
    />
  );
}
