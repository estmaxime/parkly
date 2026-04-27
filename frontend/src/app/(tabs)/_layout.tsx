import { MaterialCommunityIcons } from '@expo/vector-icons';
import { type Href, Tabs, useRouter } from 'expo-router';
import React, { useEffect, useRef } from 'react';
import { Platform } from 'react-native';

import { HapticTab } from '@/components/haptic-tab';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { useAppSelector } from '@/store/hooks';

export default function TabLayout() {
  const { theme } = useParklyTheme();
  const router = useRouter();
  const user = useAppSelector((state) => state.auth?.user ?? null);
  const isAdmin = user?.role === 'admin';
  const profileModePreferences = useAppSelector(
    (state) => state.auth?.profileModePreferences ?? {},
  );
  const isOwnerMode = user ? !isAdmin && profileModePreferences[user.id] === 'owner' : false;
  const prevIsOwnerMode = useRef(isOwnerMode);

  useEffect(() => {
    if (prevIsOwnerMode.current === isOwnerMode) return;
    prevIsOwnerMode.current = isOwnerMode;
    if (isOwnerMode) {
      router.replace('/owner-parking-spots' as Href);
    } else {
      router.replace('/explore');
    }
  }, [isOwnerMode, router]);

  return (
    <Tabs
      initialRouteName={isAdmin ? 'admin' : isOwnerMode ? 'owner-parking-spots' : 'explore'}
      screenOptions={{
        tabBarActiveTintColor: theme.accent,
        tabBarInactiveTintColor: theme.tabBarInactive,
        headerShown: false,
        tabBarButton: HapticTab,
        tabBarStyle: {
          backgroundColor: theme.tabBarBackground,
          borderTopWidth: 1,
          borderTopColor: theme.tabBarBorder,
          height: Platform.OS === 'ios' ? 88 : 78,
          paddingTop: 8,
          paddingBottom: Platform.OS === 'ios' ? 10 : 8,
        },
        tabBarLabelStyle: {
          fontSize: 12,
          fontWeight: '600',
          letterSpacing: 0.2,
        },
      }}
    >
      <Tabs.Screen
        name="admin"
        options={{
          href: isAdmin ? undefined : null,
          title: 'Admin',
          tabBarButtonTestID: 'tab-admin',
          tabBarIcon: ({ color }) => (
            <MaterialCommunityIcons name="view-dashboard-outline" size={24} color={color} />
          ),
        }}
      />
      <Tabs.Screen
        name="explore"
        options={{
          title: 'Explore',
          href: isAdmin || isOwnerMode ? null : undefined,
          tabBarButtonTestID: 'tab-explore',
          tabBarIcon: ({ color }) => (
            <MaterialCommunityIcons name="map-marker-radius-outline" size={24} color={color} />
          ),
        }}
      />
      <Tabs.Screen
        name="owner-parking-spots"
        options={{
          title: 'Parkings',
          href: isOwnerMode ? undefined : null,
          tabBarButtonTestID: 'tab-owner-parking-spots',
          tabBarIcon: ({ color }) => (
            <MaterialCommunityIcons name="parking" size={24} color={color} />
          ),
        }}
      />
      <Tabs.Screen
        name="bookings"
        options={{
          href: isAdmin ? null : undefined,
          title: 'Bookings',
          tabBarButtonTestID: 'tab-bookings',
          tabBarIcon: ({ color }) => (
            <MaterialCommunityIcons name="calendar-check-outline" size={24} color={color} />
          ),
        }}
      />
      <Tabs.Screen
        name="inbox"
        options={{
          href: isAdmin ? null : undefined,
          title: 'Inbox',
          tabBarButtonTestID: 'tab-inbox',
          tabBarIcon: ({ color }) => (
            <MaterialCommunityIcons name="email-outline" size={24} color={color} />
          ),
        }}
      />
      <Tabs.Screen
        name="profile"
        options={{
          title: 'Profile',
          tabBarButtonTestID: 'tab-profile',
          tabBarIcon: ({ color }) => (
            <MaterialCommunityIcons name="account-circle-outline" size={24} color={color} />
          ),
        }}
      />
      <Tabs.Screen
        name="index"
        options={{
          href: null,
        }}
      />
    </Tabs>
  );
}
