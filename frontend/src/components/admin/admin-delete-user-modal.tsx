import { Feather } from '@expo/vector-icons';
import { Modal, Pressable, Text, View } from 'react-native';

import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { DANGER_RED, type DeleteMode } from '@/constants/admin-users';
import { ParklyTheme } from '@/constants/theme';
import type { AdminUser } from '@/services/admin';
import { getDisplayName, getRoleLabel } from '@/utils/admin-users';

import { AdminUserAvatar } from './admin-user-avatar';

type DeleteModeOptionProps = {
  description: string;
  isSelected: boolean;
  onPress: () => void;
  testID: string;
  title: string;
};

type DeleteUserModalProps = {
  deleteMode: DeleteMode;
  errorMessage: string | null;
  isDeleting: boolean;
  onCancel: () => void;
  onConfirm: () => void;
  onModeChange: (mode: DeleteMode) => void;
  user: AdminUser | null;
};

function DeleteModeOption({
  description,
  isSelected,
  onPress,
  testID,
  title,
}: DeleteModeOptionProps) {
  return (
    <Pressable
      testID={testID}
      accessibilityRole="radio"
      accessibilityState={{ checked: isSelected }}
      className="w-full flex-row items-start rounded-[12px] border p-[13px]"
      onPress={onPress}
      style={{
        backgroundColor: ParklyTheme.inputBackground,
        borderColor: isSelected ? '#A8B4AD' : '#6D7D73',
      }}
    >
      <View className="h-[22px] justify-center">
        <View
          className="size-[16px] items-center justify-center rounded-full border"
          style={{ borderColor: isSelected ? ParklyTheme.accent : '#A8B4AD' }}
        >
          {isSelected ? <View className="size-[8px] rounded-full bg-parkly-accent" /> : null}
        </View>
      </View>

      <View className="ml-3 min-w-0 flex-1">
        <Text className="text-[14px] font-semibold leading-5 text-parkly-text-primary">
          {title}
        </Text>
        <Text className="mt-[3px] text-[11px] leading-[14px] text-parkly-text-secondary">
          {description}
        </Text>
      </View>
    </Pressable>
  );
}

export function DeleteUserModal({
  deleteMode,
  errorMessage,
  isDeleting,
  onCancel,
  onConfirm,
  onModeChange,
  user,
}: DeleteUserModalProps) {
  return (
    <Modal animationType="fade" onRequestClose={onCancel} transparent visible={user != null}>
      <View
        testID="admin-delete-user-modal"
        className="flex-1 items-center justify-center px-4"
        style={{ backgroundColor: 'rgba(6, 40, 13, 0.94)' }}
      >
        {user ? (
          <View
            className="w-full max-w-[384px] rounded-[16px] border bg-[#06280D] p-px"
            style={{
              borderColor: '#A8B4AD',
              shadowColor: '#000000',
              shadowOffset: { width: 0, height: 25 },
              shadowOpacity: 0.25,
              shadowRadius: 50,
              elevation: 10,
            }}
          >
            <Pressable
              testID="admin-delete-modal-close"
              accessibilityLabel="Close delete user confirmation"
              accessibilityRole="button"
              className="absolute right-4 top-4 z-10 size-8 items-center justify-center"
              disabled={isDeleting}
              onPress={onCancel}
            >
              <Feather name="x" size={18} color="#A8B4AD" />
            </Pressable>

            <View className="h-6 items-center justify-center pt-3">
              <View className="h-1 w-10 rounded-full bg-[#A8B4AD]" />
            </View>

            <View className="gap-5 px-6 pb-6 pt-2">
              <View className="items-center">
                <View className="size-14 items-center justify-center rounded-full border-2 border-parkly-accent">
                  <Feather name="alert-triangle" size={28} color={ParklyTheme.accent} />
                </View>
              </View>

              <View className="items-center gap-2">
                <Text className="text-center text-[20px] font-bold leading-7 tracking-[-0.5px] text-parkly-text-primary">
                  Delete user?
                </Text>
                <Text className="max-w-[296px] text-center text-[12px] font-medium leading-[19.5px] text-parkly-text-secondary">
                  This action cannot be undone. This will permanently remove the user account and
                  associated data.
                </Text>
              </View>

              <View className="w-full flex-row items-center rounded-[12px] border border-white/10 bg-[#08240F] px-[13px] py-[13px]">
                <AdminUserAvatar size={40} user={user} />

                <View className="ml-3 min-w-0 flex-1">
                  <Text
                    className="text-[14px] font-semibold leading-5 text-parkly-text-primary"
                    numberOfLines={1}
                  >
                    {getDisplayName(user)}
                  </Text>
                  <Text
                    className="text-[12px] leading-4 text-parkly-text-secondary"
                    numberOfLines={1}
                  >
                    {user.email}
                  </Text>
                </View>

                <View className="ml-3 rounded border border-[#A8B4AD] px-[9px] py-[2px]">
                  <Text className="text-[10px] font-bold uppercase tracking-[0.5px] text-parkly-text-secondary">
                    {getRoleLabel(user.role)}
                  </Text>
                </View>
              </View>

              <View className="gap-3">
                <DeleteModeOption
                  testID="admin-delete-user-only-option"
                  description="Keep listings active but remove user access. Listings will need to be reassigned."
                  isSelected={deleteMode === 'userOnly'}
                  onPress={() => onModeChange('userOnly')}
                  title="Delete user only"
                />
                <DeleteModeOption
                  testID="admin-delete-user-listings-option"
                  description="Remove user and all associated parking spots from the platform permanently."
                  isSelected={deleteMode === 'userWithListings'}
                  onPress={() => onModeChange('userWithListings')}
                  title="Delete user + listings"
                />
              </View>

              {errorMessage ? (
                <InlineErrorBanner
                  testID="admin-delete-user-error"
                  title="Delete failed"
                  message={errorMessage}
                />
              ) : null}

              <View className="flex-row gap-3 pt-1">
                <Pressable
                  testID="admin-delete-cancel"
                  accessibilityRole="button"
                  className="h-16 flex-1 items-center justify-center rounded-[12px] border"
                  disabled={isDeleting}
                  onPress={onCancel}
                  style={{ borderColor: '#A8B4AD', opacity: isDeleting ? 0.55 : 1 }}
                >
                  <Text className="text-[14px] font-semibold text-parkly-accent">Cancel</Text>
                </Pressable>

                <Pressable
                  testID="admin-delete-confirm"
                  accessibilityRole="button"
                  className="h-16 flex-1 flex-row items-center justify-center rounded-[12px] px-4"
                  disabled={isDeleting}
                  onPress={onConfirm}
                  style={{
                    backgroundColor: DANGER_RED,
                    opacity: isDeleting ? 0.7 : 1,
                    shadowColor: DANGER_RED,
                    shadowOffset: { width: 0, height: 0 },
                    shadowOpacity: 0.4,
                    shadowRadius: 20,
                    elevation: 6,
                  }}
                >
                  <Feather name="trash-2" size={14} color="#FFFFFF" />
                  <Text className="ml-4 text-center text-[14px] font-bold leading-5 text-white">
                    {isDeleting ? 'Deleting...' : 'Delete\nAccount'}
                  </Text>
                </Pressable>
              </View>
            </View>
          </View>
        ) : null}
      </View>
    </Modal>
  );
}
