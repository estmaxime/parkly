import { Feather } from '@expo/vector-icons';
import { Stack, useFocusEffect, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useMemo, useState } from 'react';
import {
  ActivityIndicator,
  KeyboardAvoidingView,
  Platform,
  Pressable,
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
} from '@/components/parking/manage-spot-controls';
import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { useDevice } from '@/hooks/use-device';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { getOwnerParkingSpotDetails, updateOwnerParkingPricing } from '@/services/parking';
import { normalizeError } from '@/utils/error';
import { sanitizeMoneyInput } from '@/utils/money';

type ManageRouteParams = {
  id?: string | string[];
};

type PricingMode = 'per_hour' | 'per_day';

const DURATION_OPTIONS = [1, 2, 4, 8, 24];

function readParkingId(value: string | string[] | undefined): string | null {
  if (Array.isArray(value)) {
    return value[0] ?? null;
  }

  return value ?? null;
}

function parseMoney(value: string): number | null {
  const parsed = Number(value.trim().replace(',', '.'));
  if (!Number.isFinite(parsed) || parsed <= 0) {
    return null;
  }

  return Number(parsed.toFixed(2));
}

function formatEditableMoney(value: number): string {
  return value.toFixed(2);
}

function buildRates(
  mode: PricingMode,
  value: string,
): { dailyRate: number; hourlyRate: number } | null {
  const amount = parseMoney(value);
  if (!amount) {
    return null;
  }

  if (mode === 'per_hour') {
    return {
      dailyRate: Number((amount * 24).toFixed(2)),
      hourlyRate: amount,
    };
  }

  return {
    dailyRate: amount,
    hourlyRate: Number((amount / 24).toFixed(2)),
  };
}

export default function EditPricingScreen() {
  const router = useRouter();
  const params = useLocalSearchParams<ManageRouteParams>();
  const parkingId = readParkingId(params.id);
  const insets = useSafeAreaInsets();
  const { isTablet } = useDevice();
  const { theme } = useParklyTheme();

  const [pricingMode, setPricingMode] = useState<PricingMode>('per_hour');
  const [rateValue, setRateValue] = useState('5.00');
  const [minimumDuration, setMinimumDuration] = useState(1);
  const [isLoading, setIsLoading] = useState(true);
  const [isSaving, setIsSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const contentMaxWidth = isTablet ? 430 : undefined;
  const bottomPadding = Math.max(insets.bottom, 16) + 128;
  const rates = useMemo(() => buildRates(pricingMode, rateValue), [pricingMode, rateValue]);
  const activeAmount = parseMoney(rateValue) ?? 0;
  const estimatedEarnings = Number((activeAmount * 0.85).toFixed(2));

  const loadPricing = useCallback(async () => {
    if (!parkingId) {
      setError('Parking spot ID is missing.');
      setIsLoading(false);
      return;
    }

    setIsLoading(true);
    setError(null);

    try {
      const detail = await getOwnerParkingSpotDetails(parkingId);
      setPricingMode('per_hour');
      setRateValue(formatEditableMoney(detail.hourlyRate));
      setMinimumDuration(detail.minimumBookingDurationHours);
    } catch (loadError) {
      setError(normalizeError(loadError).message);
    } finally {
      setIsLoading(false);
    }
  }, [parkingId]);

  useFocusEffect(
    useCallback(() => {
      void loadPricing();
    }, [loadPricing]),
  );

  const handleSelectMode = (mode: PricingMode) => {
    if (pricingMode === mode) {
      return;
    }

    const currentRates = buildRates(pricingMode, rateValue);
    setPricingMode(mode);
    setRateValue(
      formatEditableMoney(
        mode === 'per_hour' ? (currentRates?.hourlyRate ?? 5) : (currentRates?.dailyRate ?? 40),
      ),
    );
  };

  const handleCycleMinimumDuration = () => {
    const currentIndex = DURATION_OPTIONS.indexOf(minimumDuration);
    const nextIndex = currentIndex === -1 ? 0 : (currentIndex + 1) % DURATION_OPTIONS.length;
    setMinimumDuration(DURATION_OPTIONS[nextIndex]);
  };

  const handleRateValueChange = (value: string) => {
    setRateValue(sanitizeMoneyInput(value));
  };

  const handleSavePricing = async () => {
    if (!parkingId || isSaving) {
      return;
    }

    if (!rates) {
      setError('Enter a valid parking price.');
      return;
    }

    setIsSaving(true);
    setError(null);

    try {
      await updateOwnerParkingPricing(parkingId, {
        dailyRate: rates.dailyRate,
        hourlyRate: rates.hourlyRate,
        minimumBookingDurationHours: minimumDuration,
      });
      router.back();
    } catch (saveError) {
      setError(normalizeError(saveError).message);
    } finally {
      setIsSaving(false);
    }
  };

  const renderModeButton = (mode: PricingMode, label: string) => {
    const isSelected = pricingMode === mode;

    return (
      <View className="flex-1">
        <Pressable
          accessibilityRole="tab"
          accessibilityState={{ selected: isSelected }}
          accessibilityLabel={label}
          style={({ pressed }) => ({ opacity: pressed ? 0.72 : 1 })}
          onPress={() => handleSelectMode(mode)}
        >
          <View
            className="items-center justify-center rounded-full"
            style={{
              backgroundColor: isSelected ? theme.accent : theme.surface,
              borderColor: isSelected ? theme.accent : theme.surfaceBorder,
              borderWidth: 1,
              height: 40,
            }}
          >
            <Text
              className="font-semibold"
              style={{
                color: isSelected ? theme.accentText : theme.textSecondary,
                fontSize: 14,
                lineHeight: 20,
              }}
            >
              {label}
            </Text>
          </View>
        </Pressable>
      </View>
    );
  };

  return (
    <SafeAreaView className="flex-1" style={{ backgroundColor: theme.background }} edges={['top']}>
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style={theme.statusBarStyle} />
      <ManageSpotHeader title="Edit Pricing" onBack={() => router.back()} />

      <KeyboardAvoidingView
        className="flex-1"
        behavior={Platform.OS === 'ios' ? 'padding' : undefined}
      >
        {isLoading ? (
          <View className="flex-1 items-center justify-center px-6">
            <ActivityIndicator size="large" color={theme.accent} />
            <Text className="mt-4 text-center" style={{ color: theme.textSecondary }}>
              Loading pricing...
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
                paddingHorizontal: 24,
                paddingTop: 58,
              }}
            >
              <View style={{ maxWidth: contentMaxWidth, width: '100%' }}>
                <View
                  className="flex-row rounded-full border p-1"
                  style={{
                    backgroundColor: theme.surface,
                    borderColor: theme.surfaceBorder,
                  }}
                >
                  {renderModeButton('per_hour', 'Per hour')}
                  {renderModeButton('per_day', 'Per day')}
                </View>

                <View className="items-center" style={{ marginTop: 44 }}>
                  <Text
                    className="font-medium uppercase"
                    style={{
                      color: theme.textPrimary,
                      fontSize: 14,
                      letterSpacing: 0.7,
                      lineHeight: 20,
                    }}
                  >
                    Set your {pricingMode === 'per_hour' ? 'hourly' : 'daily'} rate
                  </Text>

                  <View className="mt-5 flex-row items-center justify-center">
                    <Text
                      className="font-medium"
                      style={{ color: theme.accent, fontSize: 60, lineHeight: 72 }}
                    >
                      $
                    </Text>
                    <TextInput
                      testID="edit-pricing-rate-input"
                      value={rateValue}
                      keyboardType="decimal-pad"
                      selectTextOnFocus
                      className="font-bold"
                      style={{
                        color: theme.textPrimary,
                        fontSize: 72,
                        lineHeight: 82,
                        minWidth: 190,
                        padding: 0,
                        textAlign: 'center',
                      }}
                      onChangeText={handleRateValueChange}
                    />
                  </View>

                  <View
                    className="mt-5 flex-row items-center rounded-full border px-3 py-2"
                    style={{
                      backgroundColor: theme.surfaceBorder,
                      borderColor: theme.surfaceBorder,
                      gap: 8,
                    }}
                  >
                    <Feather name="credit-card" size={13} color={theme.accent} />
                    <Text
                      className="font-medium"
                      style={{ color: theme.accent, fontSize: 14, lineHeight: 20 }}
                    >
                      Est. earnings:{' '}
                      <Text className="font-bold">${estimatedEarnings.toFixed(2)}</Text>{' '}
                      {pricingMode === 'per_hour' ? '/hr' : '/day'}
                    </Text>
                  </View>
                  <Text
                    className="mt-2"
                    style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16 }}
                  >
                    Includes 15% platform fee
                  </Text>
                </View>

                <View style={{ marginTop: 48 }}>
                  <Text
                    className="pl-2 font-medium"
                    style={{ color: theme.textSecondary, fontSize: 14, lineHeight: 20 }}
                  >
                    Minimum booking duration
                  </Text>
                  <Pressable
                    testID="edit-pricing-duration-button"
                    accessibilityRole="button"
                    accessibilityLabel="Change minimum booking duration"
                    className="mt-2"
                    style={({ pressed }) => ({ opacity: pressed ? 0.72 : 1 })}
                    onPress={handleCycleMinimumDuration}
                  >
                    <View
                      className="flex-row items-center justify-between rounded-[16px] border px-5"
                      style={{
                        backgroundColor: theme.floatingSurfaceStrong,
                        borderColor: theme.surfaceBorder,
                        height: 58,
                      }}
                    >
                      <Text
                        className="font-medium"
                        style={{ color: theme.textPrimary, fontSize: 16, lineHeight: 24 }}
                      >
                        {minimumDuration} {minimumDuration === 1 ? 'hour' : 'hours'}
                      </Text>
                      <Feather name="chevron-down" size={20} color={theme.textSecondary} />
                    </View>
                  </Pressable>
                </View>

                {error ? (
                  <View className="mt-5">
                    <InlineErrorBanner
                      testID="edit-pricing-error"
                      title="Pricing unavailable"
                      message={error}
                      actionLabel={isLoading ? undefined : 'Try again'}
                      isTablet={isTablet}
                      onAction={isLoading ? undefined : () => void loadPricing()}
                    />
                  </View>
                ) : null}
              </View>
            </ScrollView>

            <ManageBottomBar>
              <ManagePrimaryButton
                testID="edit-pricing-save-button"
                label="Save Pricing"
                icon="check"
                isLoading={isSaving}
                onPress={() => void handleSavePricing()}
              />
            </ManageBottomBar>
          </>
        )}
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}
