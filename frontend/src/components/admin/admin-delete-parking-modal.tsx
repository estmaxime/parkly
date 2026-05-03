import { Feather, MaterialCommunityIcons } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { Modal, Pressable, Text, useWindowDimensions, View } from 'react-native';

import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { ParklyTheme } from '@/constants/theme';
import type { AdminParkingListing } from '@/services/admin';

type AdminDeleteParkingModalProps = {
  errorMessage?: string | null;
  isDeleting: boolean;
  onCancel: () => void;
  onConfirm: () => void;
  onToggleRemoveRelated: () => void;
  parking: AdminParkingListing | null;
  removeRelatedReservations: boolean;
};

function getImageSource(parking: AdminParkingListing) {
  if (parking.coverPhotoId?.startsWith('http://') || parking.coverPhotoId?.startsWith('https://')) {
    return { uri: parking.coverPhotoId };
  }

  return require('@/assets/images/explore-preview-card.png');
}

export function AdminDeleteParkingModal({
  errorMessage,
  isDeleting,
  onCancel,
  onConfirm,
  onToggleRemoveRelated,
  parking,
  removeRelatedReservations,
}: AdminDeleteParkingModalProps) {
  const { width } = useWindowDimensions();

  return (
    <Modal
      animationType="fade"
      transparent
      visible={parking != null}
      onRequestClose={isDeleting ? undefined : onCancel}
    >
      <View
        testID="admin-delete-parking-modal"
        className="flex-1 items-center justify-center px-4"
        style={{ backgroundColor: 'rgba(2, 23, 8, 0.96)' }}
      >
        {parking ? (
          <View
            className="items-center rounded-[24px] border px-5 pb-5 pt-8"
            style={{
              width: Math.min(width - 32, 340),
              backgroundColor: ParklyTheme.exploreBackground,
              borderColor: ParklyTheme.surfaceBorder,
              shadowColor: '#000000',
              shadowOffset: { width: 0, height: 25 },
              shadowOpacity: 0.5,
              shadowRadius: 50,
              elevation: 12,
            }}
          >
            <View
              className="size-16 items-center justify-center rounded-full border"
              style={{
                borderColor: ParklyTheme.surfaceBorder,
                backgroundColor: 'rgba(255, 16, 16, 0.04)',
              }}
            >
              <Feather name="alert-triangle" size={27} color="#FF1010" />
            </View>

            <Text className="mt-8 text-center text-[20px] font-bold text-parkly-text-primary">
              Delete Listing?
            </Text>
            <Text
              className="mt-3 text-center text-[14px] font-medium text-parkly-text-secondary"
              style={{ lineHeight: 22.75 }}
            >
              This action cannot be undone. Are you sure you want to remove this spot?
            </Text>

            <View
              className="mt-7 w-full flex-row items-center rounded-2xl border p-[13px]"
              style={{
                backgroundColor: ParklyTheme.exploreBackground,
                borderColor: ParklyTheme.surfaceBorder,
              }}
            >
              <Image
                source={getImageSource(parking)}
                contentFit="cover"
                style={{ width: 48, height: 48, borderRadius: 12, backgroundColor: '#122417' }}
              />
              <View className="ml-3 flex-1">
                <View className="flex-row items-center">
                  <MaterialCommunityIcons name="parking" size={11} color={ParklyTheme.accent} />
                  <Text
                    className="ml-2 text-[10px] font-bold uppercase"
                    style={{ color: ParklyTheme.accent, letterSpacing: 0.5 }}
                  >
                    Listing
                  </Text>
                </View>
                <Text
                  className="mt-1 text-[14px] font-bold text-parkly-text-primary"
                  numberOfLines={1}
                >
                  {parking.title}
                </Text>
              </View>
            </View>

            <Pressable
              testID="admin-delete-remove-related"
              accessibilityRole="checkbox"
              accessibilityState={{ checked: removeRelatedReservations }}
              className="mt-4 w-full flex-row items-start"
              disabled={isDeleting}
              onPress={onToggleRemoveRelated}
            >
              <View
                className="mt-0.5 size-5 items-center justify-center rounded border"
                style={{
                  borderColor: removeRelatedReservations ? ParklyTheme.accent : '#8FA890',
                  backgroundColor: removeRelatedReservations ? ParklyTheme.accent : 'transparent',
                }}
              >
                {removeRelatedReservations ? (
                  <Feather name="check" size={14} color={ParklyTheme.accentText} />
                ) : null}
              </View>
              <Text className="ml-3 flex-1 text-[12px] font-medium text-parkly-text-secondary">
                Also remove related reservations associated with this listing
              </Text>
            </Pressable>

            {errorMessage ? (
              <View className="mt-4 w-full">
                <InlineErrorBanner
                  testID="admin-delete-error"
                  title="Delete failed"
                  message={errorMessage}
                />
              </View>
            ) : null}

            <View className="mt-6 w-full flex-row gap-3">
              <Pressable
                testID="admin-delete-cancel"
                accessibilityRole="button"
                className="h-12 flex-1 items-center justify-center rounded-xl"
                disabled={isDeleting}
                onPress={onCancel}
                style={{ backgroundColor: '#10480F', opacity: isDeleting ? 0.65 : 1 }}
              >
                <Text className="text-[14px] font-bold" style={{ color: ParklyTheme.accent }}>
                  Cancel
                </Text>
              </Pressable>

              <Pressable
                testID="admin-delete-confirm"
                accessibilityRole="button"
                className="h-12 flex-1 items-center justify-center rounded-xl"
                disabled={isDeleting}
                onPress={onConfirm}
                style={{
                  backgroundColor: '#FF1010',
                  opacity: isDeleting ? 0.65 : 1,
                  shadowColor: '#FF1010',
                  shadowOffset: { width: 0, height: 10 },
                  shadowOpacity: 0.22,
                  shadowRadius: 15,
                  elevation: 7,
                }}
              >
                <Text className="text-[14px] font-bold text-parkly-text-primary">
                  {isDeleting ? 'Deleting' : 'Delete'}
                </Text>
              </Pressable>
            </View>
          </View>
        ) : null}
      </View>
    </Modal>
  );
}
