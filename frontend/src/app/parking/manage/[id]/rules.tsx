import { Feather } from '@expo/vector-icons';
import { Stack, useFocusEffect, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useState } from 'react';
import {
  ActivityIndicator,
  KeyboardAvoidingView,
  Platform,
  ScrollView,
  Text,
  TextInput,
  View,
} from 'react-native';
import { SafeAreaView, useSafeAreaInsets } from 'react-native-safe-area-context';

import {
  ManageBottomBar,
  ManagePrimaryButton,
  ManageSpotHeader,
  ManageSwitch,
} from '@/components/parking/manage-spot-controls';
import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { useDevice } from '@/hooks/use-device';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { getOwnerParkingSpotDetails, updateOwnerParkingRules } from '@/services/parking';
import { normalizeError } from '@/utils/error';

type ManageRouteParams = {
  id?: string | string[];
};

const DEFAULT_OVERNIGHT_REMOVAL_TIME = '08:00';

function readParkingId(value: string | string[] | undefined): string | null {
  if (Array.isArray(value)) {
    return value[0] ?? null;
  }

  return value ?? null;
}

export default function EditSpotRulesScreen() {
  const router = useRouter();
  const params = useLocalSearchParams<ManageRouteParams>();
  const parkingId = readParkingId(params.id);
  const insets = useSafeAreaInsets();
  const { isTablet } = useDevice();
  const { theme } = useParklyTheme();

  const [noOvernightParking, setNoOvernightParking] = useState(false);
  const [requiresCallBeforeArrival, setRequiresCallBeforeArrival] = useState(false);
  const [requiresEntryCode, setRequiresEntryCode] = useState(true);
  const [entryInstructions, setEntryInstructions] = useState('');
  const [entryCode, setEntryCode] = useState('8391');
  const [callBeforeArrivalMinutes, setCallBeforeArrivalMinutes] = useState(15);
  const [isLoading, setIsLoading] = useState(true);
  const [isSaving, setIsSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const contentMaxWidth = isTablet ? 430 : undefined;
  const bottomPadding = Math.max(insets.bottom, 16) + 128;

  const loadRules = useCallback(async () => {
    if (!parkingId) {
      setError('Parking spot ID is missing.');
      setIsLoading(false);
      return;
    }

    setIsLoading(true);
    setError(null);

    try {
      const detail = await getOwnerParkingSpotDetails(parkingId);
      setNoOvernightParking(detail.noOvernightParking);
      setRequiresCallBeforeArrival(detail.requiresCallBeforeArrival);
      setRequiresEntryCode(detail.requiresEntryCode);
      setEntryInstructions(detail.entryInstructions);
      setEntryCode(detail.entryCode ?? '');
      setCallBeforeArrivalMinutes(detail.callBeforeArrivalMinutes ?? 15);
    } catch (loadError) {
      setError(normalizeError(loadError).message);
    } finally {
      setIsLoading(false);
    }
  }, [parkingId]);

  useFocusEffect(
    useCallback(() => {
      void loadRules();
    }, [loadRules]),
  );

  const handleSaveRules = async () => {
    if (!parkingId || isSaving) {
      return;
    }

    if (requiresEntryCode && !entryCode.trim()) {
      setError('Enter the access code guests need to use.');
      return;
    }

    setIsSaving(true);
    setError(null);

    try {
      await updateOwnerParkingRules(parkingId, {
        callBeforeArrivalMinutes: requiresCallBeforeArrival ? callBeforeArrivalMinutes : null,
        entryCode: requiresEntryCode ? entryCode.trim() : null,
        entryInstructions,
        noOvernightParking,
        overnightRemovalTime: noOvernightParking ? DEFAULT_OVERNIGHT_REMOVAL_TIME : null,
        requiresCallBeforeArrival,
        requiresEntryCode,
      });
      router.back();
    } catch (saveError) {
      setError(normalizeError(saveError).message);
    } finally {
      setIsSaving(false);
    }
  };

  return (
    <SafeAreaView className="flex-1" style={{ backgroundColor: theme.background }} edges={['top']}>
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style={theme.statusBarStyle} />
      <ManageSpotHeader title="Edit Spot Rules" onBack={() => router.back()} />

      <KeyboardAvoidingView
        className="flex-1"
        behavior={Platform.OS === 'ios' ? 'padding' : undefined}
      >
        {isLoading ? (
          <View className="flex-1 items-center justify-center px-6">
            <ActivityIndicator size="large" color={theme.accent} />
            <Text className="mt-4 text-center" style={{ color: theme.textSecondary }}>
              Loading rules...
            </Text>
          </View>
        ) : (
          <>
            <ScrollView
              keyboardShouldPersistTaps="handled"
              showsVerticalScrollIndicator={false}
              contentContainerStyle={{
                alignItems: 'center',
                paddingBottom: bottomPadding,
                paddingHorizontal: 16,
                paddingTop: 16,
              }}
            >
              <View style={{ gap: 24, maxWidth: contentMaxWidth, width: '100%' }}>
                <View style={{ gap: 12 }}>
                  <Text
                    className="pl-1 font-medium uppercase"
                    style={{
                      color: theme.accent,
                      fontSize: 14,
                      letterSpacing: 0.7,
                      lineHeight: 20,
                    }}
                  >
                    Behavioral Rules
                  </Text>
                  <View
                    className="overflow-hidden rounded-[40px] border"
                    style={{ backgroundColor: theme.surface, borderColor: theme.surfaceBorder }}
                  >
                    <View
                      className="border-b p-4"
                      style={{ borderBottomColor: theme.surfaceBorder }}
                    >
                      <ManageSwitch
                        label="No overnight parking"
                        subtitle="Guests must remove vehicle by 8 AM"
                        value={noOvernightParking}
                        onValueChange={setNoOvernightParking}
                      />
                    </View>
                    <View className="p-4">
                      <ManageSwitch
                        label="Call before arrival"
                        subtitle="Guest must contact you 15 mins prior"
                        value={requiresCallBeforeArrival}
                        onValueChange={setRequiresCallBeforeArrival}
                      />
                    </View>
                  </View>
                </View>

                <View style={{ gap: 12 }}>
                  <Text
                    className="pl-1 font-medium uppercase"
                    style={{
                      color: theme.accent,
                      fontSize: 14,
                      letterSpacing: 0.7,
                      lineHeight: 20,
                    }}
                  >
                    Entry Instructions
                  </Text>
                  <View
                    className="rounded-[40px] border p-4"
                    style={{
                      backgroundColor: theme.surface,
                      borderColor: theme.surfaceBorder,
                      minHeight: 144,
                    }}
                  >
                    <TextInput
                      testID="edit-rules-entry-instructions-input"
                      value={entryInstructions}
                      multiline
                      textAlignVertical="top"
                      maxLength={500}
                      placeholder="Add arrival and parking instructions"
                      placeholderTextColor={theme.textSecondary}
                      style={{
                        color: theme.textPrimary,
                        flex: 1,
                        fontSize: 16,
                        lineHeight: 24,
                        minHeight: 104,
                        padding: 0,
                      }}
                      onChangeText={setEntryInstructions}
                    />
                    <Feather
                      name="edit-3"
                      size={14}
                      color={theme.textSecondary}
                      style={{ alignSelf: 'flex-end' }}
                    />
                  </View>
                </View>

                <View style={{ gap: 12 }}>
                  <Text
                    className="pl-1 font-medium uppercase"
                    style={{
                      color: theme.accent,
                      fontSize: 14,
                      letterSpacing: 0.7,
                      lineHeight: 20,
                    }}
                  >
                    Security Access
                  </Text>
                  <View
                    className="rounded-[40px] border p-4"
                    style={{ backgroundColor: theme.surface, borderColor: theme.surfaceBorder }}
                  >
                    <ManageSwitch
                      label="Requires entry code"
                      value={requiresEntryCode}
                      onValueChange={setRequiresEntryCode}
                    />
                    {requiresEntryCode ? (
                      <View
                        className="mt-4 border-t pt-4"
                        style={{ borderTopColor: theme.surfaceBorder }}
                      >
                        <Text
                          className="font-medium"
                          style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16 }}
                        >
                          4-Digit Code
                        </Text>
                        <View
                          className="mt-2 rounded-full border px-4"
                          style={{
                            backgroundColor: theme.floatingSurfaceStrong,
                            borderColor: theme.surfaceBorder,
                          }}
                        >
                          <TextInput
                            testID="edit-rules-entry-code-input"
                            value={entryCode}
                            keyboardType="number-pad"
                            maxLength={4}
                            secureTextEntry={false}
                            style={{
                              color: theme.textPrimary,
                              fontSize: 24,
                              fontWeight: '700',
                              letterSpacing: 12,
                              lineHeight: 32,
                              paddingVertical: 12,
                              textAlign: 'center',
                            }}
                            onChangeText={(value) =>
                              setEntryCode(value.replace(/[^0-9]/g, '').slice(0, 4))
                            }
                          />
                        </View>
                      </View>
                    ) : null}
                  </View>
                </View>

                {requiresCallBeforeArrival ? (
                  <View
                    className="rounded-[24px] border p-4"
                    style={{ backgroundColor: theme.surface, borderColor: theme.surfaceBorder }}
                  >
                    <Text
                      className="font-medium"
                      style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16 }}
                    >
                      Call before arrival minutes
                    </Text>
                    <TextInput
                      value={String(callBeforeArrivalMinutes)}
                      keyboardType="number-pad"
                      style={{
                        color: theme.textPrimary,
                        fontSize: 18,
                        fontWeight: '600',
                        lineHeight: 26,
                        paddingVertical: 8,
                      }}
                      onChangeText={(value) =>
                        setCallBeforeArrivalMinutes(Number(value.replace(/[^0-9]/g, '')) || 0)
                      }
                    />
                  </View>
                ) : null}

                {error ? (
                  <InlineErrorBanner
                    testID="edit-rules-error"
                    title="Rules unavailable"
                    message={error}
                    actionLabel={isLoading ? undefined : 'Try again'}
                    isTablet={isTablet}
                    onAction={isLoading ? undefined : () => void loadRules()}
                  />
                ) : null}
              </View>
            </ScrollView>

            <ManageBottomBar>
              <ManagePrimaryButton
                testID="edit-rules-save-button"
                label="Save Rules"
                icon="check"
                isLoading={isSaving}
                onPress={() => void handleSaveRules()}
              />
            </ManageBottomBar>
          </>
        )}
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}
