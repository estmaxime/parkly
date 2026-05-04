import { Feather, MaterialCommunityIcons } from '@expo/vector-icons';
import { type Href, Redirect, useFocusEffect, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useState } from 'react';
import { ScrollView, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { AdminManagementRow } from '@/components/admin/admin-management-row';
import { AdminStatCard } from '@/components/admin/admin-stat-card';
import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { type AdminDashboardSummary, getAdminDashboardSummary } from '@/services/admin';
import { useAppSelector } from '@/store/hooks';

const MANAGE_USERS_ROUTE = '/admin/manage-users' as Href;
const MANAGE_PARKINGS_ROUTE = '/admin/manage-parkings' as Href;

function formatMetricValue(value: number | undefined, isLoading: boolean): string {
  if (typeof value === 'number' && Number.isFinite(value)) {
    return value.toLocaleString('en-US');
  }

  return isLoading ? '...' : '--';
}

export default function AdminScreen() {
  const router = useRouter();
  const { theme } = useParklyTheme();
  const isAdmin = useAppSelector((state) => state.auth.user?.role === 'admin');
  const [summary, setSummary] = useState<AdminDashboardSummary | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [hasMetricError, setHasMetricError] = useState(false);

  const loadSummary = useCallback(() => {
    if (!isAdmin) {
      return () => undefined;
    }

    let isCancelled = false;

    setIsLoading(true);
    setHasMetricError(false);

    void getAdminDashboardSummary()
      .then((nextSummary) => {
        if (!isCancelled) {
          setSummary(nextSummary);
        }
      })
      .catch(() => {
        if (!isCancelled) {
          setHasMetricError(true);
        }
      })
      .finally(() => {
        if (!isCancelled) {
          setIsLoading(false);
        }
      });

    return () => {
      isCancelled = true;
    };
  }, [isAdmin]);

  useFocusEffect(loadSummary);

  if (!isAdmin) {
    return <Redirect href="/profile" />;
  }

  const usersValue = formatMetricValue(summary?.users, isLoading);
  const parkingValue = formatMetricValue(summary?.parkings, isLoading);

  return (
    <SafeAreaView
      testID="admin-screen"
      className="flex-1"
      style={{ backgroundColor: theme.background }}
      edges={['top']}
    >
      <StatusBar style={theme.statusBarStyle} />

      <View
        className="px-6 pb-5 pt-3"
        style={{
          backgroundColor: theme.background,
          borderBottomColor: theme.surfaceBorder,
          borderBottomWidth: 1,
        }}
      >
        <Text
          className="text-center font-semibold"
          style={{
            color: theme.textPrimary,
            fontSize: 30,
            lineHeight: 38,
          }}
        >
          Admin Dashboard
        </Text>
      </View>

      <ScrollView
        testID="admin-scroll-view"
        showsVerticalScrollIndicator={false}
        contentContainerStyle={{
          paddingHorizontal: 24,
          paddingTop: 24,
          paddingBottom: 144,
        }}
      >
        <View className="flex-row gap-4">
          <AdminStatCard
            testID="admin-stat-users"
            label="Total Users"
            value={usersValue}
            icon={<Feather name="users" size={18} color={theme.accent} />}
          />
          <AdminStatCard
            testID="admin-stat-spots"
            label="Total Spots"
            value={parkingValue}
            icon={
              <Text
                className="font-extrabold"
                style={{ color: theme.accent, fontSize: 28, lineHeight: 34 }}
              >
                P
              </Text>
            }
          />
        </View>

        <View className="mt-10">
          <Text
            className="mb-5 font-bold uppercase"
            style={{
              color: theme.textSecondary,
              fontSize: 13,
              letterSpacing: 1.4,
              lineHeight: 18,
            }}
          >
            Management
          </Text>

          <View className="gap-4">
            <AdminManagementRow
              testID="admin-manage-parkings"
              title="Manage Parkings"
              subtitle="View and delete listings"
              icon={<MaterialCommunityIcons name="map-outline" size={20} color={theme.accent} />}
              onPress={() => router.push(MANAGE_PARKINGS_ROUTE)}
            />
            <AdminManagementRow
              testID="admin-manage-users"
              title="Manage Users"
              subtitle="View and delete accounts"
              icon={
                <MaterialCommunityIcons
                  name="account-search-outline"
                  size={20}
                  color={theme.accent}
                />
              }
              onPress={() => router.push(MANAGE_USERS_ROUTE)}
            />
          </View>

          {hasMetricError ? (
            <View className="mt-5">
              <InlineErrorBanner
                testID="admin-metrics-error"
                title="Metrics unavailable"
                message="Metrics could not be refreshed from the admin endpoints."
              />
            </View>
          ) : null}
        </View>
      </ScrollView>
    </SafeAreaView>
  );
}
