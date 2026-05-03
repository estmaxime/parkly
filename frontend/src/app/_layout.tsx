import 'react-native-reanimated';
import 'expo-dev-client';
import '../global.css';

import { ThemeProvider } from '@react-navigation/native';
import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';

import { AuthGate } from '@/components/auth-gate';
import { CallProvider } from '@/components/call/call-provider';
import { ErrorBoundary } from '@/components/error-boundary';
import { NotificationProvider } from '@/components/notification/notification-provider';
import { StoreProvider } from '@/components/store-provider';
import { useParklyTheme } from '@/hooks/use-parkly-theme';

export const unstable_settings = {
  anchor: '(auth)',
};

export default function RootLayout() {
  return (
    <ErrorBoundary>
      <StoreProvider>
        <RootLayoutNav />
      </StoreProvider>
    </ErrorBoundary>
  );
}

function RootLayoutNav() {
  const { navigationTheme, theme } = useParklyTheme();

  return (
    <ThemeProvider value={navigationTheme}>
      <NotificationProvider>
        <CallProvider>
          <AuthGate />
          <Stack>
            <Stack.Screen name="(auth)" options={{ headerShown: false }} />
            <Stack.Screen name="(tabs)" options={{ headerShown: false }} />
            <Stack.Screen name="notification-settings" options={{ headerShown: false }} />
            <Stack.Screen name="personal-information" options={{ headerShown: false }} />
            <Stack.Screen name="admin/manage-parkings" options={{ headerShown: false }} />
            <Stack.Screen name="admin/manage-users" options={{ headerShown: false }} />
            <Stack.Screen name="parking/create-listing" options={{ headerShown: false }} />
            <Stack.Screen name="booking/book-now" options={{ headerShown: false }} />
            <Stack.Screen name="booking/[id]" options={{ headerShown: false }} />
            <Stack.Screen name="booking/finish" options={{ headerShown: false }} />
            <Stack.Screen name="modal" options={{ presentation: 'modal', title: 'Modal' }} />
          </Stack>
          <StatusBar style={theme.statusBarStyle} />
        </CallProvider>
      </NotificationProvider>
    </ThemeProvider>
  );
}
