import { Feather } from '@expo/vector-icons';
import * as ImagePicker from 'expo-image-picker';
import { useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useMemo, useState } from 'react';
import {
  ActivityIndicator,
  Image,
  type ImageSourcePropType,
  KeyboardAvoidingView,
  Platform,
  Pressable,
  ScrollView,
  Text,
  TextInput,
  View,
} from 'react-native';
import MapView, { Marker } from 'react-native-maps';
import { SafeAreaView, useSafeAreaInsets } from 'react-native-safe-area-context';

import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { config } from '@/config/env';
import { useDevice } from '@/hooks/use-device';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { resolveSearchCoordinate } from '@/services/geocoding';
import {
  createParkingListing,
  type ParkingListingPhotoInput,
  type ParkingListingSpotType,
  type ParkingListingVehicleSize,
} from '@/services/parking';
import { normalizeError } from '@/utils/error';
import { sanitizeMoneyInput } from '@/utils/money';

const MAX_PHOTOS = 5;
const SUPPORTED_PHOTO_MIME_TYPES = new Set(['image/jpeg', 'image/png', 'image/gif', 'image/webp']);

const SAMPLE_PHOTOS: { id: string; source: ImageSourcePropType }[] = [
  {
    id: 'sample-driveway',
    source: require('@/assets/images/create-listing-photo-1.jpg'),
  },
  {
    id: 'sample-garage',
    source: require('@/assets/images/create-listing-photo-2.jpg'),
  },
];

const SPOT_TYPES: { label: string; value: ParkingListingSpotType }[] = [
  { label: 'Driveway', value: 'driveway' },
  { label: 'Garage', value: 'garage' },
  { label: 'Street', value: 'street' },
];

const VEHICLE_SIZES: { label: string; value: ParkingListingVehicleSize }[] = [
  { label: 'Compact', value: 'compact' },
  { label: 'SUV', value: 'suv' },
  { label: 'Van', value: 'van' },
];

type PricingMode = 'per_hour' | 'per_day';

type PhotoPreview = {
  id: string;
  removableIndex?: number;
  source: ImageSourcePropType;
};

function parseMoney(value: string): number | null {
  const parsed = Number(value.trim().replace(',', '.'));
  if (!Number.isFinite(parsed) || parsed <= 0) {
    return null;
  }

  return Number(parsed.toFixed(2));
}

function buildListingRates(
  mode: PricingMode,
  hourlyValue: string,
  dailyValue: string,
): { dailyRate: number; hourlyRate: number } | null {
  const activeRate = parseMoney(mode === 'per_hour' ? hourlyValue : dailyValue);

  if (!activeRate) {
    return null;
  }

  if (mode === 'per_hour') {
    return {
      dailyRate: Number((activeRate * 24).toFixed(2)),
      hourlyRate: activeRate,
    };
  }

  return {
    dailyRate: activeRate,
    hourlyRate: Number((activeRate / 24).toFixed(2)),
  };
}

function toPhotoInput(asset: ImagePicker.ImagePickerAsset): ParkingListingPhotoInput {
  const mimeType = asset.mimeType?.trim().toLowerCase() || 'image/jpeg';

  return {
    uri: asset.uri,
    fileName: asset.fileName,
    mimeType,
  };
}

function isSupportedPhotoInput(photo: ParkingListingPhotoInput): boolean {
  const mimeType = (photo.mimeType ?? photo.type ?? '').trim().toLowerCase();
  return SUPPORTED_PHOTO_MIME_TYPES.has(mimeType);
}

/* istanbul ignore next -- React Native owns visual pressed-state callbacks. */
function getPressedOpacity(pressed: boolean, activeOpacity: number): number {
  return pressed ? activeOpacity : 1;
}

/* istanbul ignore next -- React Native owns visual pressed-state callbacks. */
function getSubmitButtonOpacity(pressed: boolean, isSubmitting: boolean): number {
  return pressed && !isSubmitting ? 0.82 : isSubmitting ? 0.72 : 1;
}

/* istanbul ignore next -- React Native owns platform keyboard behavior. */
function getKeyboardAvoidingBehavior() {
  return Platform.OS === 'ios' ? 'padding' : undefined;
}

export default function CreateListingScreen() {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const { isTablet } = useDevice();
  const { theme } = useParklyTheme();

  const [photos, setPhotos] = useState<ParkingListingPhotoInput[]>([]);
  const [address, setAddress] = useState('');
  const [resolvedAddress, setResolvedAddress] = useState('');
  const [location, setLocation] = useState<{ latitude: number; longitude: number } | null>(null);
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [spotType, setSpotType] = useState<ParkingListingSpotType>('driveway');
  const [vehicleSize, setVehicleSize] = useState<ParkingListingVehicleSize>('suv');
  const [pricingMode, setPricingMode] = useState<PricingMode>('per_hour');
  const [hourlyRate, setHourlyRate] = useState('5.00');
  const [dailyRate, setDailyRate] = useState('40.00');
  const [isResolvingLocation, setIsResolvingLocation] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);

  const contentWidth = isTablet ? 430 : undefined;
  const activeRate = pricingMode === 'per_hour' ? hourlyRate : dailyRate;
  const canAddMorePhotos = photos.length < MAX_PHOTOS;
  const bottomInset = Math.max(insets.bottom, 16);
  const shouldShowSamplePhotos = config.EXPO_PUBLIC_API_MODE === 'mock';

  const photoPreviews = useMemo<PhotoPreview[]>(() => {
    if (photos.length === 0) {
      return shouldShowSamplePhotos ? SAMPLE_PHOTOS : [];
    }

    return photos.map((photo, index) => ({
      id: `${photo.uri}-${index}`,
      removableIndex: index,
      source: { uri: photo.uri },
    }));
  }, [photos, shouldShowSamplePhotos]);

  const setActiveRate = (value: string) => {
    const sanitizedValue = sanitizeMoneyInput(value);

    if (pricingMode === 'per_hour') {
      setHourlyRate(sanitizedValue);
    } else {
      setDailyRate(sanitizedValue);
    }
  };

  const resolveListingLocation = async () => {
    const trimmedAddress = address.trim();
    if (!trimmedAddress) {
      return null;
    }

    if (location && trimmedAddress === resolvedAddress) {
      return location;
    }

    setIsResolvingLocation(true);
    try {
      const resolvedCoordinate = await resolveSearchCoordinate(trimmedAddress);
      if (!resolvedCoordinate) {
        return null;
      }

      setLocation(resolvedCoordinate);
      setResolvedAddress(trimmedAddress);
      return resolvedCoordinate;
    } finally {
      setIsResolvingLocation(false);
    }
  };

  const handleAddressChange = (nextAddress: string) => {
    setAddress(nextAddress);
    setFormError(null);

    if (resolvedAddress && nextAddress.trim() !== resolvedAddress) {
      setResolvedAddress('');
      setLocation(null);
    }
  };

  const handlePickPhotos = async () => {
    /* istanbul ignore next -- the add-photo control is hidden or disabled before this guard can fail. */
    if (!canAddMorePhotos || isSubmitting) {
      return;
    }

    setFormError(null);

    const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
    if (!permission.granted) {
      setFormError('Photo library access is required to add listing photos.');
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

    const selectedPhotos = result.assets.slice(0, MAX_PHOTOS - photos.length).map(toPhotoInput);
    const supportedPhotos = selectedPhotos.filter(isSupportedPhotoInput);

    if (supportedPhotos.length < selectedPhotos.length) {
      setFormError('Some selected photos are not supported. Use JPG, PNG, GIF, or WebP images.');
    }

    setPhotos((currentPhotos) => [
      ...currentPhotos,
      ...supportedPhotos.slice(0, MAX_PHOTOS - currentPhotos.length),
    ]);
  };

  const handleRemovePhoto = (index: number) => {
    setPhotos((currentPhotos) => currentPhotos.filter((_, photoIndex) => photoIndex !== index));
  };

  const handleSubmit = async () => {
    /* istanbul ignore next -- the submit control is disabled while a listing is already publishing. */
    if (isSubmitting) {
      return;
    }

    const trimmedTitle = title.trim();
    const trimmedDescription = description.trim();
    const trimmedAddress = address.trim();
    const listingRates = buildListingRates(pricingMode, hourlyRate, dailyRate);

    if (photos.length === 0) {
      setFormError('Add at least one photo of your parking spot.');
      return;
    }

    if (!trimmedTitle) {
      setFormError('Add a title for your parking spot.');
      return;
    }

    if (!trimmedAddress) {
      setFormError('Add the parking spot address.');
      return;
    }

    if (!listingRates) {
      setFormError('Enter a valid parking price.');
      return;
    }

    setFormError(null);

    const resolvedLocation = await resolveListingLocation();
    if (!resolvedLocation) {
      setFormError('We could not find that address. Check it and try again.');
      return;
    }

    setIsSubmitting(true);
    try {
      await createParkingListing({
        title: trimmedTitle,
        description: trimmedDescription,
        spotType,
        maxVehicleSize: vehicleSize,
        address: trimmedAddress,
        latitude: resolvedLocation.latitude,
        longitude: resolvedLocation.longitude,
        hourlyRate: listingRates.hourlyRate,
        dailyRate: listingRates.dailyRate,
        minimumBookingDurationHours: 1,
        noOvernightParking: false,
        requiresCallBeforeArrival: false,
        requiresEntryCode: false,
        photos,
      });
      router.back();
    } catch (error) {
      setFormError(normalizeError(error).message);
    } finally {
      setIsSubmitting(false);
    }
  };

  const renderChip = <T extends string>({
    label,
    value,
    selectedValue,
    onSelect,
  }: {
    label: string;
    onSelect: (value: T) => void;
    selectedValue: T;
    value: T;
  }) => {
    const isSelected = selectedValue === value;

    return (
      <Pressable
        key={value}
        accessibilityRole="button"
        accessibilityState={{ selected: isSelected }}
        style={({ pressed }) => ({ opacity: getPressedOpacity(pressed, 0.72) })}
        onPress={() => onSelect(value)}
      >
        <View
          style={{
            alignItems: 'center',
            backgroundColor: isSelected ? theme.inputBackground : theme.floatingSurfaceStrong,
            borderColor: isSelected ? theme.accent : 'transparent',
            borderRadius: 999,
            borderWidth: isSelected ? 1 : 0,
            justifyContent: 'center',
            minHeight: 38,
            paddingHorizontal: isSelected ? 17 : 16,
          }}
        >
          <Text
            style={{
              color: isSelected ? theme.accent : theme.textSecondary,
              fontSize: 14,
              fontWeight: '500',
              lineHeight: 20,
            }}
          >
            {label}
          </Text>
        </View>
      </Pressable>
    );
  };

  const renderPricingModeButton = (mode: PricingMode, label: string) => {
    const isSelected = pricingMode === mode;

    return (
      <Pressable
        key={mode}
        accessibilityRole="tab"
        accessibilityState={{ selected: isSelected }}
        className="flex-1"
        style={({ pressed }) => ({ opacity: getPressedOpacity(pressed, 0.76) })}
        onPress={() => setPricingMode(mode)}
      >
        <View
          style={{
            alignItems: 'center',
            backgroundColor: isSelected
              ? theme.menuSelectedBackground
              : theme.floatingSurfaceStrong,
            borderRadius: 8,
            justifyContent: 'center',
            paddingVertical: 8,
          }}
        >
          <Text
            style={{
              color: isSelected ? theme.accent : theme.textSecondary,
              fontSize: 14,
              fontWeight: '600',
              lineHeight: 20,
            }}
          >
            {label}
          </Text>
        </View>
      </Pressable>
    );
  };

  return (
    <SafeAreaView
      testID="create-listing-screen"
      className="flex-1"
      style={{ backgroundColor: theme.background }}
      edges={['top']}
    >
      <StatusBar style={theme.statusBarStyle} />

      <KeyboardAvoidingView className="flex-1" behavior={getKeyboardAvoidingBehavior()}>
        <View
          className="items-center justify-center border-b"
          style={{
            backgroundColor: theme.background,
            borderBottomColor: theme.surfaceBorder,
            minHeight: 41,
            paddingHorizontal: 16,
            paddingVertical: 12,
          }}
        >
          <Pressable
            testID="create-listing-back-button"
            accessibilityRole="button"
            accessibilityLabel="Go back"
            className="absolute left-3 size-10 items-center justify-center rounded-full"
            style={({ pressed }) => ({
              opacity: getPressedOpacity(pressed, 0.72),
            })}
            onPress={() => router.back()}
          >
            <Feather name="arrow-left" size={18} color={theme.textPrimary} />
          </Pressable>

          <Text
            className="font-bold"
            style={{
              color: theme.textPrimary,
              fontSize: 18,
              letterSpacing: -0.45,
              lineHeight: 28,
            }}
          >
            Create Listing
          </Text>
        </View>

        <ScrollView
          testID="create-listing-scroll"
          keyboardShouldPersistTaps="handled"
          showsVerticalScrollIndicator={false}
          contentContainerStyle={{
            alignItems: 'center',
            paddingBottom: bottomInset + 104,
            paddingHorizontal: 12,
            paddingTop: 24,
          }}
        >
          <View style={{ gap: 24, width: '100%', maxWidth: contentWidth }}>
            <View style={{ gap: 12 }}>
              <View className="flex-row items-baseline justify-between">
                <Text
                  className="font-bold"
                  style={{ color: theme.textPrimary, fontSize: 20, lineHeight: 28 }}
                >
                  Photos
                </Text>
                <Text
                  className="font-medium"
                  style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16 }}
                >
                  Add up to 5
                </Text>
              </View>

              <ScrollView
                horizontal
                showsHorizontalScrollIndicator={false}
                contentContainerStyle={{ gap: 12, paddingRight: 4 }}
              >
                {canAddMorePhotos ? (
                  <Pressable
                    testID="create-listing-add-photo-button"
                    accessibilityRole="button"
                    accessibilityLabel="Add photo"
                    style={({ pressed }) => ({ opacity: getPressedOpacity(pressed, 0.78) })}
                    onPress={() => void handlePickPhotos()}
                  >
                    <View
                      style={{
                        alignItems: 'center',
                        backgroundColor: theme.floatingSurface,
                        borderRadius: 16,
                        height: 160,
                        justifyContent: 'center',
                        padding: 12,
                        width: 160,
                      }}
                    >
                      <View
                        style={{
                          alignItems: 'center',
                          borderColor: theme.surfaceBorder,
                          borderRadius: 10,
                          borderStyle: 'dashed',
                          borderWidth: 2,
                          flex: 1,
                          justifyContent: 'center',
                          width: '100%',
                        }}
                      >
                        <View
                          style={{
                            alignItems: 'center',
                            backgroundColor: theme.menuSelectedBackground,
                            borderRadius: 24,
                            height: 48,
                            justifyContent: 'center',
                            width: 48,
                          }}
                        >
                          <Feather name="plus" size={20} color={theme.accent} />
                        </View>
                        <Text
                          style={{
                            color: theme.accent,
                            fontSize: 13,
                            fontWeight: '500',
                            lineHeight: 18,
                            marginTop: 8,
                          }}
                        >
                          Add Photo
                        </Text>
                      </View>
                    </View>
                  </Pressable>
                ) : null}

                {photoPreviews.map((photo) => {
                  const removableIndex = photo.removableIndex;

                  return (
                    <View
                      key={photo.id}
                      className="overflow-hidden rounded-[16px]"
                      style={{ height: 160, width: 160 }}
                    >
                      <Image source={photo.source} style={{ height: 160, width: 160 }} />
                      {removableIndex !== undefined ? (
                        <Pressable
                          accessibilityRole="button"
                          accessibilityLabel="Remove photo"
                          className="absolute right-1 top-1 size-7 items-center justify-center rounded-full"
                          style={({ pressed }) => ({
                            backgroundColor: 'rgba(6,25,10,0.72)',
                            opacity: getPressedOpacity(pressed, 0.72),
                          })}
                          onPress={() => handleRemovePhoto(removableIndex)}
                        >
                          <Feather name="x" size={14} color={theme.textPrimary} />
                        </Pressable>
                      ) : null}
                    </View>
                  );
                })}
              </ScrollView>
            </View>

            <View style={{ gap: 12 }}>
              <Text
                className="font-bold"
                style={{ color: theme.textPrimary, fontSize: 20, lineHeight: 28 }}
              >
                Location
              </Text>

              <View
                className="rounded-[16px]"
                style={{ backgroundColor: theme.surface, gap: 16, padding: 12 }}
              >
                <View
                  style={{
                    alignItems: 'center',
                    backgroundColor: theme.floatingSurfaceStrong,
                    borderColor: theme.inputBorder,
                    borderRadius: 12,
                    borderWidth: 1,
                    flexDirection: 'row',
                    height: 48,
                    paddingHorizontal: 12,
                  }}
                >
                  <Feather name="search" size={18} color={theme.textSecondary} />
                  <TextInput
                    testID="create-listing-address-input"
                    value={address}
                    style={{
                      color: theme.textPrimary,
                      flex: 1,
                      fontSize: 16,
                      marginLeft: 8,
                      padding: 0,
                    }}
                    placeholder="Parking address"
                    placeholderTextColor={theme.textSecondary}
                    autoCapitalize="words"
                    returnKeyType="done"
                    onChangeText={handleAddressChange}
                    onSubmitEditing={() => void resolveListingLocation()}
                  />
                </View>

                <View style={{ borderRadius: 12, height: 128, overflow: 'hidden' }}>
                  {location ? (
                    <MapView
                      style={{ flex: 1 }}
                      region={{
                        latitude: location.latitude,
                        longitude: location.longitude,
                        latitudeDelta: 0.01,
                        longitudeDelta: 0.01,
                      }}
                      scrollEnabled={false}
                      zoomEnabled={false}
                      rotateEnabled={false}
                      pitchEnabled={false}
                      toolbarEnabled={false}
                      pointerEvents="none"
                    >
                      <Marker
                        coordinate={{ latitude: location.latitude, longitude: location.longitude }}
                      >
                        <View
                          style={{
                            alignItems: 'center',
                            backgroundColor: theme.accent,
                            borderRadius: 10,
                            height: 20,
                            justifyContent: 'center',
                            shadowColor: theme.accent,
                            shadowOffset: { width: 0, height: 4 },
                            shadowOpacity: 0.45,
                            shadowRadius: 10,
                            width: 20,
                          }}
                        >
                          <View
                            style={{
                              backgroundColor: theme.textPrimary,
                              borderRadius: 3,
                              height: 5,
                              width: 5,
                            }}
                          />
                        </View>
                      </Marker>
                    </MapView>
                  ) : (
                    <View
                      testID="create-listing-map-placeholder"
                      className="flex-1 items-center justify-center"
                      style={{
                        backgroundColor: theme.floatingSurfaceStrong,
                        paddingHorizontal: 16,
                      }}
                    >
                      <Text
                        className="text-center"
                        style={{ color: theme.textSecondary, fontSize: 14, lineHeight: 20 }}
                      >
                        Map preview appears after you enter a valid address.
                      </Text>
                    </View>
                  )}
                </View>
              </View>
            </View>

            <View style={{ gap: 12 }}>
              <Text
                className="font-bold"
                style={{ color: theme.textPrimary, fontSize: 20, lineHeight: 28 }}
              >
                Spot Details
              </Text>

              <View
                className="rounded-[16px]"
                style={{ backgroundColor: theme.surface, gap: 16, padding: 12 }}
              >
                <View>
                  <Text
                    className="mb-1 ml-1 font-semibold"
                    style={{ color: theme.textSecondary, fontSize: 14, lineHeight: 20 }}
                  >
                    Title
                  </Text>
                  <View
                    style={{
                      backgroundColor: theme.floatingSurfaceStrong,
                      borderColor: theme.inputBorder,
                      borderRadius: 12,
                      borderWidth: 1,
                      paddingHorizontal: 12,
                      paddingVertical: 12,
                    }}
                  >
                    <TextInput
                      testID="create-listing-title-input"
                      value={title}
                      style={{
                        color: theme.textPrimary,
                        fontSize: 16,
                        padding: 0,
                      }}
                      placeholder="e.g. Spacious Driveway near Downtown"
                      placeholderTextColor={theme.textSecondary}
                      returnKeyType="next"
                      onChangeText={setTitle}
                    />
                  </View>
                </View>

                <View>
                  <Text
                    className="mb-1 ml-1 font-semibold"
                    style={{ color: theme.textSecondary, fontSize: 14, lineHeight: 20 }}
                  >
                    Description
                  </Text>
                  <View
                    style={{
                      backgroundColor: theme.floatingSurfaceStrong,
                      borderColor: theme.inputBorder,
                      borderRadius: 12,
                      borderWidth: 1,
                      height: 68,
                      paddingHorizontal: 12,
                      paddingVertical: 12,
                    }}
                  >
                    <TextInput
                      testID="create-listing-description-input"
                      value={description}
                      style={{
                        color: theme.textPrimary,
                        flex: 1,
                        fontSize: 16,
                        lineHeight: 24,
                        textAlignVertical: 'top',
                      }}
                      placeholder="Tell drivers about access, security..."
                      placeholderTextColor={theme.textSecondary}
                      multiline
                      onChangeText={setDescription}
                    />
                  </View>
                </View>

                <View>
                  <Text
                    className="mb-2 ml-1 font-semibold"
                    style={{ color: theme.textSecondary, fontSize: 14, lineHeight: 20 }}
                  >
                    Spot Type
                  </Text>
                  <View className="flex-row flex-wrap" style={{ gap: 8 }}>
                    {SPOT_TYPES.map((option) =>
                      renderChip({
                        label: option.label,
                        value: option.value,
                        selectedValue: spotType,
                        onSelect: setSpotType,
                      }),
                    )}
                  </View>
                </View>

                <View>
                  <Text
                    className="mb-2 ml-1 font-semibold"
                    style={{ color: theme.textSecondary, fontSize: 14, lineHeight: 20 }}
                  >
                    Max Vehicle Size
                  </Text>
                  <View className="flex-row flex-wrap" style={{ gap: 8 }}>
                    {VEHICLE_SIZES.map((option) =>
                      renderChip({
                        label: option.label,
                        value: option.value,
                        selectedValue: vehicleSize,
                        onSelect: setVehicleSize,
                      }),
                    )}
                  </View>
                </View>
              </View>
            </View>

            <View style={{ gap: 12 }}>
              <Text
                className="font-bold"
                style={{ color: theme.textPrimary, fontSize: 20, lineHeight: 28 }}
              >
                Pricing
              </Text>

              <View
                className="rounded-[16px]"
                style={{ backgroundColor: theme.surface, gap: 16, padding: 12 }}
              >
                <View
                  style={{
                    backgroundColor: theme.floatingSurfaceStrong,
                    borderRadius: 12,
                    flexDirection: 'row',
                    gap: 4,
                    padding: 4,
                  }}
                >
                  {renderPricingModeButton('per_hour', 'Per Hour')}
                  {renderPricingModeButton('per_day', 'Per Day')}
                </View>

                <View
                  style={{
                    alignItems: 'center',
                    backgroundColor: theme.floatingSurfaceStrong,
                    borderColor: theme.inputBorder,
                    borderRadius: 16,
                    borderWidth: 1,
                    flexDirection: 'row',
                    paddingHorizontal: 16,
                    width: 160,
                  }}
                >
                  <Text
                    style={{
                      color: theme.accent,
                      fontSize: 20,
                      fontWeight: 'bold',
                      lineHeight: 28,
                    }}
                  >
                    $
                  </Text>
                  <TextInput
                    testID="create-listing-price-input"
                    value={activeRate}
                    style={{
                      color: theme.textPrimary,
                      flex: 1,
                      fontSize: 24,
                      fontWeight: 'bold',
                      lineHeight: 32,
                      marginLeft: 12,
                      paddingVertical: 12,
                      textAlign: 'right',
                    }}
                    keyboardType="decimal-pad"
                    onChangeText={setActiveRate}
                  />
                </View>
              </View>
            </View>

            {formError ? (
              <View testID="create-listing-error">
                <InlineErrorBanner
                  title="Listing incomplete"
                  message={formError}
                  isTablet={isTablet}
                />
              </View>
            ) : null}
          </View>
        </ScrollView>

        <View
          className="absolute bottom-0 left-0 right-0 border-t px-3 pt-3"
          style={{
            backgroundColor: theme.background,
            borderTopColor: theme.surfaceBorder,
            paddingBottom: bottomInset,
          }}
        >
          <View style={{ alignSelf: 'center', maxWidth: contentWidth, width: '100%' }}>
            <Pressable
              testID="create-listing-submit-button"
              accessibilityRole="button"
              accessibilityLabel="Publish spot"
              disabled={isSubmitting || isResolvingLocation}
              style={({ pressed }) => ({
                opacity: getSubmitButtonOpacity(pressed, isSubmitting),
              })}
              onPress={() => void handleSubmit()}
            >
              <View
                style={{
                  alignItems: 'center',
                  backgroundColor: theme.accent,
                  borderRadius: 12,
                  justifyContent: 'center',
                  minHeight: 45,
                  shadowColor: theme.accent,
                  shadowOffset: { width: 0, height: 10 },
                  shadowOpacity: 0.2,
                  shadowRadius: 15,
                }}
              >
                {isSubmitting || isResolvingLocation ? (
                  <ActivityIndicator size="small" color={theme.accentText} />
                ) : (
                  <Text
                    style={{
                      color: theme.accentText,
                      fontSize: 16,
                      fontWeight: '800',
                      lineHeight: 24,
                    }}
                  >
                    Publish Spot
                  </Text>
                )}
              </View>
            </Pressable>
          </View>
        </View>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}
