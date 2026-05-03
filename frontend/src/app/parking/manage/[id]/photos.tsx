import { Feather, MaterialCommunityIcons } from '@expo/vector-icons';
import { Image } from 'expo-image';
import * as ImagePicker from 'expo-image-picker';
import { Stack, useFocusEffect, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useState } from 'react';
import {
  ActivityIndicator,
  type ImageSourcePropType,
  Pressable,
  ScrollView,
  Text,
  View,
} from 'react-native';
import { SafeAreaView, useSafeAreaInsets } from 'react-native-safe-area-context';

import {
  ManageBottomBar,
  ManagePrimaryButton,
  ManageSpotHeader,
} from '@/components/parking/manage-spot-controls';
import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { useDevice } from '@/hooks/use-device';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import {
  deleteParkingPhoto,
  getOwnerParkingSpotDetails,
  type ParkingListingPhotoInput,
  type ParkingPhotoMetadata,
  reorderParkingPhotos,
  uploadParkingPhoto,
} from '@/services/parking';
import { parkingApi } from '@/store/api/parking-api';
import { useAppDispatch } from '@/store/hooks';
import { normalizeError } from '@/utils/error';

type ManageRouteParams = {
  id?: string | string[];
};

type EditablePhoto = ParkingPhotoMetadata & {
  fileName?: string | null;
  isNew?: boolean;
  localUri?: string;
  mimeType?: string | null;
};

const MAX_PHOTOS = 5;
const SUPPORTED_PHOTO_MIME_TYPES = new Set(['image/jpeg', 'image/png', 'image/gif', 'image/webp']);

function readParkingId(value: string | string[] | undefined): string | null {
  if (Array.isArray(value)) {
    return value[0] ?? null;
  }

  return value ?? null;
}

function toPhotoInput(asset: ImagePicker.ImagePickerAsset): ParkingListingPhotoInput {
  return {
    uri: asset.uri,
    fileName: asset.fileName,
    mimeType: asset.mimeType?.trim().toLowerCase() || 'image/jpeg',
  };
}

function isRemoteUrl(value: string): boolean {
  return value.startsWith('http://') || value.startsWith('https://');
}

function getExistingPhotoId(photo: EditablePhoto): string | null {
  const photoId = photo.photoId?.trim();

  if (photoId) {
    return photoId;
  }

  const url = photo.url?.trim();

  if (url && !isRemoteUrl(url)) {
    return url;
  }

  return null;
}

function getExistingPhotoUrl(photo: EditablePhoto): string | null {
  const url = photo.url?.trim();

  if (url && isRemoteUrl(url)) {
    return url;
  }

  return null;
}

function getPhotoSource(photo: EditablePhoto): ImageSourcePropType | null {
  if (photo.localUri) {
    return { uri: photo.localUri };
  }

  if (photo.localImage) {
    return photo.localImage;
  }

  if (photo.url?.trim()) {
    return { uri: photo.url };
  }

  return null;
}

function normalizePhotoOrder(photos: EditablePhoto[]): EditablePhoto[] {
  return photos.map((photo, index) => ({
    ...photo,
    isCover: index === 0,
    sortOrder: index + 1,
  }));
}

export default function EditPhotosScreen() {
  const router = useRouter();
  const params = useLocalSearchParams<ManageRouteParams>();
  const parkingId = readParkingId(params.id);
  const insets = useSafeAreaInsets();
  const { isTablet } = useDevice();
  const { theme } = useParklyTheme();

  const dispatch = useAppDispatch();

  const [photos, setPhotos] = useState<EditablePhoto[]>([]);
  const [deletedPhotoIds, setDeletedPhotoIds] = useState<string[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [isSaving, setIsSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const contentMaxWidth = isTablet ? 430 : undefined;
  const bottomPadding = Math.max(insets.bottom, 16) + 128;

  const loadPhotos = useCallback(async () => {
    if (!parkingId) {
      setError('Parking spot ID is missing.');
      setIsLoading(false);
      return;
    }

    setIsLoading(true);
    setError(null);
    setDeletedPhotoIds([]);

    try {
      const detail = await getOwnerParkingSpotDetails(parkingId);
      const sourcePhotos: EditablePhoto[] =
        detail.photos.length > 0
          ? detail.photos
          : detail.photoUrls.map((photoUrl, index) => ({
              id: `photo-${index}`,
              isCover: index === 0,
              photoId: null,
              sortOrder: index + 1,
              url: photoUrl,
            }));

      const loaded = normalizePhotoOrder(sourcePhotos);

      const resolved = await Promise.all(
        loaded.map(async (photo) => {
          const existingUrl = getExistingPhotoUrl(photo);

          if (existingUrl) {
            return { ...photo, url: existingUrl };
          }

          const photoId = getExistingPhotoId(photo);

          if (!photoId) {
            return photo;
          }

          if (isRemoteUrl(photoId)) {
            return { ...photo, photoId, url: photoId };
          }

          try {
            const result = await dispatch(
              parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate(photoId, {
                subscribe: false,
                forceRefetch: true,
              }),
            );

            if ('data' in result && typeof result.data === 'string' && result.data.trim()) {
              return { ...photo, photoId, url: result.data };
            }
          } catch {}

          return photo;
        }),
      );

      setPhotos(resolved);
    } catch (loadError) {
      setError(normalizeError(loadError).message);
    } finally {
      setIsLoading(false);
    }
  }, [parkingId, dispatch]);

  useFocusEffect(
    useCallback(() => {
      void loadPhotos();
    }, [loadPhotos]),
  );

  const handlePickPhoto = async () => {
    if (photos.length >= MAX_PHOTOS || isSaving) {
      return;
    }

    setError(null);
    const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
    if (!permission.granted) {
      setError('Photo library access is required to add listing photos.');
      return;
    }

    const result = await ImagePicker.launchImageLibraryAsync({
      allowsMultipleSelection: true,
      mediaTypes: ['images'],
      preferredAssetRepresentationMode:
        ImagePicker.UIImagePickerPreferredAssetRepresentationMode.Compatible,
      quality: 0.86,
      selectionLimit: MAX_PHOTOS - photos.length,
    });

    if (result.canceled) {
      return;
    }

    const selected = result.assets.slice(0, MAX_PHOTOS - photos.length).map(toPhotoInput);
    const supported = selected.filter((photo) =>
      SUPPORTED_PHOTO_MIME_TYPES.has(photo.mimeType?.trim().toLowerCase() ?? 'image/jpeg'),
    );

    if (supported.length < selected.length) {
      setError('Some selected photos are not supported. Use JPG, PNG, GIF, or WebP images.');
    }

    setPhotos((current) =>
      normalizePhotoOrder([
        ...current,
        ...supported.map((photo, index) => ({
          id: `local-${photo.uri}-${index}`,
          isCover: false,
          isNew: true,
          localUri: photo.uri,
          fileName: photo.fileName,
          mimeType: photo.mimeType,
          photoId: null,
          sortOrder: current.length + index + 1,
          url: null,
        })),
      ]),
    );
  };

  const handleRemovePhoto = (photo: EditablePhoto) => {
    if (isSaving) {
      return;
    }

    const photoId = getExistingPhotoId(photo);

    if (photoId && !photo.isNew) {
      setDeletedPhotoIds((current) => [...current, photoId]);
    }

    setPhotos((current) => normalizePhotoOrder(current.filter((item) => item.id !== photo.id)));
  };

  const handleMovePhotoEarlier = (index: number) => {
    setPhotos((current) => {
      if (current.length < 2) {
        return current;
      }

      const next = [...current];
      const targetIndex = index === 0 ? next.length - 1 : index - 1;
      const [photo] = next.splice(index, 1);
      next.splice(targetIndex, 0, photo);
      return normalizePhotoOrder(next);
    });
  };

  const handleSavePhotos = async () => {
    if (!parkingId || isSaving) {
      return;
    }

    setIsSaving(true);
    setError(null);

    try {
      for (const photoId of deletedPhotoIds) {
        await deleteParkingPhoto(parkingId, photoId);
      }

      const uploadedPhotos: EditablePhoto[] = [];

      for (const photo of photos) {
        if (photo.isNew && photo.localUri) {
          const uploaded = await uploadParkingPhoto(parkingId, {
            uri: photo.localUri,
            fileName: photo.fileName,
            mimeType: photo.mimeType,
          });
          uploadedPhotos.push({
            ...uploaded,
            localUri: photo.localUri,
          });
        } else {
          uploadedPhotos.push(photo);
        }
      }

      const orderedPhotos = normalizePhotoOrder(uploadedPhotos);
      const orderedPhotoIds = orderedPhotos
        .map(getExistingPhotoId)
        .filter((photoId): photoId is string => Boolean(photoId));

      if (orderedPhotoIds.length !== orderedPhotos.length) {
        throw new Error('Some parking photos are missing IDs. Reload and try again.');
      }

      if (orderedPhotoIds.length > 0) {
        await reorderParkingPhotos(parkingId, orderedPhotoIds);
      }

      setPhotos(orderedPhotos.map((photo) => ({ ...photo, isNew: false })));
      router.back();
    } catch (saveError) {
      setError(normalizeError(saveError).message);
    } finally {
      setIsSaving(false);
    }
  };

  const renderPhoto = (photo: EditablePhoto, index: number) => {
    const source = getPhotoSource(photo);

    return (
      <View key={photo.id} style={{ flexBasis: '47%', flexGrow: 1, maxWidth: '50%' }}>
        <View
          className="overflow-hidden rounded-[24px] border"
          style={{
            aspectRatio: 0.8,
            backgroundColor: theme.surface,
            borderColor: theme.surfaceBorder,
          }}
        >
          {source ? (
            <Image
              key={photo.localUri ?? photo.url ?? photo.photoId ?? photo.id}
              source={source}
              contentFit="cover"
              cachePolicy="none"
              style={{ height: '100%', width: '100%' }}
            />
          ) : (
            <View className="flex-1 items-center justify-center">
              <Feather name="image" size={28} color={theme.textSecondary} />
            </View>
          )}

          {index === 0 ? (
            <View
              className="absolute left-3 top-3 rounded-full px-3 py-1"
              style={{ backgroundColor: theme.accent }}
            >
              <Text
                className="font-bold uppercase"
                style={{ color: theme.accentText, fontSize: 12, lineHeight: 16 }}
              >
                Cover
              </Text>
            </View>
          ) : null}

          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Move photo earlier"
            className="absolute right-3 top-3"
            style={({ pressed }) => ({ opacity: pressed ? 0.72 : 1 })}
            onPress={() => handleMovePhotoEarlier(index)}
          >
            <View
              className="size-8 items-center justify-center rounded-full"
              style={{ backgroundColor: 'rgba(3,29,14,0.86)' }}
            >
              <MaterialCommunityIcons name="drag-vertical" size={20} color={theme.textPrimary} />
            </View>
          </Pressable>

          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Remove photo"
            className="absolute bottom-3 right-3"
            style={({ pressed }) => ({ opacity: pressed ? 0.72 : 1 })}
            onPress={() => handleRemovePhoto(photo)}
          >
            <View
              className="size-8 items-center justify-center rounded-full"
              style={{ backgroundColor: 'rgba(3,29,14,0.86)' }}
            >
              <Feather name="trash-2" size={16} color={theme.textPrimary} />
            </View>
          </Pressable>
        </View>
      </View>
    );
  };

  return (
    <SafeAreaView className="flex-1" style={{ backgroundColor: theme.background }} edges={['top']}>
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style={theme.statusBarStyle} />
      <ManageSpotHeader title="Edit Photos" onBack={() => router.back()} />

      {isLoading ? (
        <View className="flex-1 items-center justify-center px-6">
          <ActivityIndicator size="large" color={theme.accent} />
          <Text className="mt-4 text-center" style={{ color: theme.textSecondary }}>
            Loading photos...
          </Text>
        </View>
      ) : (
        <>
          <ScrollView
            showsVerticalScrollIndicator={false}
            contentContainerStyle={{
              alignItems: 'center',
              paddingBottom: bottomPadding,
              paddingHorizontal: 16,
              paddingTop: 24,
            }}
          >
            <View style={{ gap: 24, maxWidth: contentMaxWidth, width: '100%' }}>
              <Text style={{ color: theme.textSecondary, fontSize: 14, lineHeight: 23 }}>
                {"Drag photos to reorder. The first photo will be your listing's "}
                <Text className="font-medium" style={{ color: theme.accent }}>
                  Cover
                </Text>
                .
              </Text>

              <View className="flex-row flex-wrap" style={{ gap: 16 }}>
                {photos.map(renderPhoto)}
                {photos.length < MAX_PHOTOS ? (
                  <View style={{ flexBasis: '47%', flexGrow: 1, maxWidth: '50%' }}>
                    <Pressable
                      testID="edit-photos-add-button"
                      accessibilityRole="button"
                      accessibilityLabel="Add photo"
                      style={({ pressed }) => ({ opacity: pressed ? 0.72 : 1 })}
                      onPress={() => void handlePickPhoto()}
                    >
                      <View
                        className="items-center justify-center rounded-[24px] border"
                        style={{
                          aspectRatio: 0.8,
                          backgroundColor: theme.floatingSurfaceStrong,
                          borderColor: theme.accentSoft,
                          borderWidth: 1,
                        }}
                      >
                        <View
                          className="size-12 items-center justify-center rounded-full"
                          style={{ backgroundColor: theme.surface }}
                        >
                          <Feather name="plus" size={25} color={theme.accent} />
                        </View>
                        <Text
                          className="mt-5 font-medium"
                          style={{ color: theme.accent, fontSize: 14, lineHeight: 20 }}
                        >
                          Add Photo
                        </Text>
                      </View>
                    </Pressable>
                  </View>
                ) : null}
              </View>

              {error ? (
                <InlineErrorBanner
                  testID="edit-photos-error"
                  title="Photos unavailable"
                  message={error}
                  actionLabel={isLoading ? undefined : 'Try again'}
                  isTablet={isTablet}
                  onAction={isLoading ? undefined : () => void loadPhotos()}
                />
              ) : null}
            </View>
          </ScrollView>

          <ManageBottomBar>
            <ManagePrimaryButton
              testID="edit-photos-save-button"
              label="Save Photos"
              icon="save"
              isLoading={isSaving}
              onPress={() => void handleSavePhotos()}
            />
          </ManageBottomBar>
        </>
      )}
    </SafeAreaView>
  );
}
