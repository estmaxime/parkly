import { Image } from 'expo-image';
import { useEffect, useRef, useState } from 'react';
import { Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';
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
  if (avatarUrl) {
    return <OwnerAvatarImage uri={avatarUrl} initials={initials} />;
  }

  if (photoId) {
    return <ParkingDetailOwnerAvatarFromPhotoId photoId={photoId} initials={initials} />;
  }

  return <OwnerAvatarFallback initials={initials} />;
}

function ParkingDetailOwnerAvatarFromPhotoId({
  photoId,
  initials,
}: {
  photoId: string;
  initials: string;
}) {
  const dispatch = useAppDispatch();
  const [resolvedUrl, setResolvedUrl] = useState<string | null>(
    isHttpUrl(photoId) ? photoId : null,
  );
  const activePhotoId = useRef<string | null>(null);

  useEffect(() => {
    if (isHttpUrl(photoId)) {
      setResolvedUrl(photoId);
      return;
    }

    activePhotoId.current = photoId;
    setResolvedUrl(null);

    dispatch(
      parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate(photoId, {
        subscribe: false,
        forceRefetch: true,
      }),
    )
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
  }, [photoId, dispatch]);

  if (resolvedUrl) {
    return <OwnerAvatarImage uri={resolvedUrl} initials={initials} />;
  }

  return <OwnerAvatarFallback initials={initials} />;
}

function OwnerAvatarImage({ uri, initials }: { uri: string; initials: string }) {
  const { appearancePreference, theme } = useParklyTheme();
  const isHighContrastDark = appearancePreference === 'highContrastDark';

  return (
    <View
      className="size-12 items-center justify-center overflow-hidden rounded-full"
      style={{ backgroundColor: isHighContrastDark ? '#000000' : theme.accentSoft }}
    >
      <Image
        key={uri}
        source={{ uri }}
        contentFit="cover"
        cachePolicy="none"
        accessibilityLabel={`${initials} avatar`}
        style={{
          width: 48,
          height: 48,
          borderRadius: 999,
          borderWidth: 2,
          borderColor: isHighContrastDark ? '#FFFFFF' : theme.background,
        }}
      />
    </View>
  );
}

function OwnerAvatarFallback({ initials }: { initials: string }) {
  const { appearancePreference, theme } = useParklyTheme();
  const isHighContrastDark = appearancePreference === 'highContrastDark';

  return (
    <View
      className="size-12 items-center justify-center rounded-full"
      style={{
        backgroundColor: isHighContrastDark ? '#000000' : theme.accentSoft,
        borderColor: isHighContrastDark ? '#FFFFFF' : 'transparent',
        borderWidth: isHighContrastDark ? 1 : 0,
      }}
    >
      <Text className="text-[14px] font-bold tracking-[0.3px]" style={{ color: theme.accent }}>
        {initials}
      </Text>
    </View>
  );
}
