import { Image } from 'expo-image';
import { useEffect, useRef, useState } from 'react';
import { Text, View } from 'react-native';

import { parkingApi } from '@/store/api/parking-api';
import { useAppDispatch } from '@/store/hooks';

function isHttpUrl(value: string): boolean {
  return value.startsWith('http://') || value.startsWith('https://');
}

export function ParkingDetailOwnerAvatar({
  avatarUrl,
  photoId,
  initials,
}: {
  avatarUrl: string | null;
  photoId: string | null;
  initials: string;
}) {
  const dispatch = useAppDispatch();
  const [resolvedUrl, setResolvedUrl] = useState<string | null>(avatarUrl);
  const activePhotoId = useRef<string | null>(null);

  useEffect(() => {
    if (avatarUrl) {
      setResolvedUrl(avatarUrl);
      return;
    }

    if (!photoId) {
      setResolvedUrl(null);
      return;
    }

    if (isHttpUrl(photoId)) {
      setResolvedUrl(photoId);
      return;
    }

    activePhotoId.current = photoId;
    setResolvedUrl(null);

    dispatch(parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate(photoId))
      .then((result) => {
        if (activePhotoId.current !== photoId) return;
        if ('data' in result && result.data) {
          setResolvedUrl(result.data);
        }
      })
      .catch(() => {});

    return () => {
      activePhotoId.current = null;
    };
  }, [avatarUrl, photoId, dispatch]);

  if (resolvedUrl) {
    return (
      <Image
        source={{ uri: resolvedUrl }}
        contentFit="cover"
        style={{
          width: 48,
          height: 48,
          borderRadius: 999,
          borderWidth: 2,
          borderColor: '#112118',
        }}
      />
    );
  }

  return (
    <View
      className="size-12 items-center justify-center rounded-full"
      style={{ backgroundColor: '#284635' }}
    >
      <Text className="text-[14px] font-bold tracking-[0.3px] text-white">{initials}</Text>
    </View>
  );
}
