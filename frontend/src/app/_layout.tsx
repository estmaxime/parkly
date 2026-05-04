import 'react-native-reanimated';
import 'expo-dev-client';
import '../global.css';

import { ThemeProvider } from '@react-navigation/native';
import { Stack, usePathname } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { vars } from 'nativewind';
import { useEffect } from 'react';
import { View } from 'react-native';

import { AuthGate } from '@/components/auth-gate';
import { CallProvider } from '@/components/call/call-provider';
import { CarPlayBootstrap } from '@/components/carplay-bootstrap';
import { ErrorBoundary } from '@/components/error-boundary';
import { NotificationProvider } from '@/components/notification/notification-provider';
import { PaymentProvider } from '@/components/payment-provider';
import { StoreProvider } from '@/components/store-provider';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { setCurrentScreenName } from '@/services/firebase/analytics';
import { enableCrashlyticsCollection, setCrashlyticsUserId } from '@/services/firebase/crashlytics';
import { useAppSelector } from '@/store/hooks';

export const unstable_settings = {
  anchor: '(auth)',
};

function buildParklyThemeVars(theme: ReturnType<typeof useParklyTheme>['theme']) {
  return vars({
    '--parkly-accent': theme.accent,
    '--parkly-accent-text': theme.accentText,
    '--parkly-bg': theme.background,
    '--parkly-surface': theme.surface,
    '--parkly-surface-border': theme.surfaceBorder,
    '--parkly-text-primary': theme.textPrimary,
    '--parkly-text-secondary': theme.textSecondary,
    '--parkly-text-muted': theme.textMuted,
    '--parkly-input-bg': theme.inputBackground,
    '--parkly-input-border': theme.inputBorder,
    '--parkly-error': theme.error,
  });
}

export default function RootLayout() {
  return (
    <ErrorBoundary>
      <StoreProvider>
        <CarPlayBootstrap />
        <RootLayoutNav />
      </StoreProvider>
    </ErrorBoundary>
  );
}

function RootLayoutNav() {
  const { navigationTheme, theme } = useParklyTheme();

  return (
    <ThemeProvider value={navigationTheme}>
      <View style={[{ flex: 1, backgroundColor: theme.background }, buildParklyThemeVars(theme)]}>
        <NotificationProvider>
          <PaymentProvider>
            <CallProvider>
              <AuthGate />
              <CrashlyticsTracker />
              <AnalyticsRouteTracker />
              <Stack>
                <Stack.Screen name="(auth)" options={{ headerShown: false }} />
                <Stack.Screen name="(tabs)" options={{ headerShown: false }} />
                <Stack.Screen name="notification-settings" options={{ headerShown: false }} />
                <Stack.Screen name="personal-information" options={{ headerShown: false }} />
                <Stack.Screen name="admin/manage-parkings" options={{ headerShown: false }} />
                <Stack.Screen name="admin/manage-users" options={{ headerShown: false }} />
                <Stack.Screen name="parking/[id]" options={{ headerShown: false }} />
                <Stack.Screen name="parking/create-listing" options={{ headerShown: false }} />
                <Stack.Screen name="parking/reviews/[id]" options={{ headerShown: false }} />
                <Stack.Screen name="parking/reviews/leave/[id]" options={{ headerShown: false }} />
                <Stack.Screen name="booking/book-now" options={{ headerShown: false }} />
                <Stack.Screen name="booking/[id]" options={{ headerShown: false }} />
                <Stack.Screen name="booking/finish" options={{ headerShown: false }} />
                <Stack.Screen name="modal" options={{ presentation: 'modal', title: 'Modal' }} />
              </Stack>
              <StatusBar style={theme.statusBarStyle} />
            </CallProvider>
          </PaymentProvider>
        </NotificationProvider>
      </View>
    </ThemeProvider>
  );
}

function AnalyticsRouteTracker() {
  const pathname = usePathname();

  useEffect(() => {
    if (!pathname) {
      return;
    }

    setCurrentScreenName(pathname);
  }, [pathname]);

  return null;
}

function CrashlyticsTracker() {
  const userId = useAppSelector((state) => state.auth.user?.id ?? null);

  useEffect(() => {
    enableCrashlyticsCollection();
  }, []);

  useEffect(() => {
    setCrashlyticsUserId(userId);
  }, [userId]);

  return null;
}
