import { Feather } from '@expo/vector-icons';
import { fireEvent, render, screen } from '@testing-library/react-native';
import React from 'react';

import { ProfileAdminHero } from '@/components/profile/profile-admin-hero';
import { ProfileAppearanceModal } from '@/components/profile/profile-appearance-modal';
import { ProfileAppearanceOptionCard } from '@/components/profile/profile-appearance-option-card';
import { ProfileErrorBanner } from '@/components/profile/profile-error-banner';
import { ProfileHero } from '@/components/profile/profile-hero';
import { ProfileOwnerModeCard } from '@/components/profile/profile-owner-mode-card';
import { ProfileOwnerModeModal } from '@/components/profile/profile-owner-mode-modal';
import { ProfileSettingRow } from '@/components/profile/profile-setting-row';
import { type AppearancePreference, getParklyTheme } from '@/constants/theme';
import { useDevice } from '@/hooks/use-device';
import type { ProfileUser } from '@/services/profile';

const mockUseParklyTheme = jest.fn();

jest.mock('expo-image', () => ({
  Image: 'Image',
}));

jest.mock('@/hooks/use-device', () => ({
  useDevice: jest.fn(),
}));

jest.mock('@/hooks/use-parkly-theme', () => ({
  useParklyTheme: () => mockUseParklyTheme(),
}));

const mockUseDevice = useDevice as jest.MockedFunction<typeof useDevice>;

const profile = (overrides: Partial<ProfileUser> = {}): ProfileUser => ({
  id: 'user-1',
  email: 'driver@parkly.app',
  firstname: 'Alex',
  lastname: 'Rivera',
  role: 'parking_owner',
  photoId: null,
  avatarUrl: null,
  createdAt: '2024-01-02T00:00:00.000Z',
  ...overrides,
});

function setDevice(isTablet: boolean) {
  mockUseDevice.mockReturnValue({
    isLandscape: isTablet,
    isLargeTablet: isTablet,
    isTablet,
    longestSide: isTablet ? 1194 : 844,
    screenHeight: isTablet ? 834 : 844,
    screenWidth: isTablet ? 1194 : 390,
    shortestSide: isTablet ? 834 : 390,
  });
}

describe('profile component coverage', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockUseParklyTheme.mockReturnValue({
      appearancePreference: 'dark',
      theme: getParklyTheme('dark'),
    });
    setDevice(false);
  });

  it('renders profile heroes with fallback and image avatars', () => {
    const fallbackHero = render(
      <ProfileHero
        displayName="Fallback Driver"
        memberSinceLabel="Member since 2024"
        profile={profile({ firstname: '', lastname: '' })}
        roleChipLabel="Driver"
      />,
    );

    expect(fallbackHero.getByText('F')).toBeTruthy();
    fallbackHero.unmount();

    const tabletFallbackHero = render(
      <ProfileHero
        displayName="Tablet Driver"
        isTablet
        memberSinceLabel="Member since 2024"
        profile={profile({ firstname: 'Tablet', lastname: 'Driver' })}
        roleChipLabel="Driver"
      />,
    );
    expect(tabletFallbackHero.getByText('TD')).toBeTruthy();
    tabletFallbackHero.unmount();

    const imageHero = render(
      <ProfileHero
        displayName="Alex Rivera"
        isTablet
        memberSinceLabel="Member since 2024"
        profile={profile({ avatarUrl: 'https://cdn.test/avatar.jpg' })}
        roleChipLabel="Owner"
      />,
    );

    expect(imageHero.getByTestId('profile-name').props.children).toBe('Alex Rivera');
    imageHero.unmount();

    const defaultAdminHero = render(
      <ProfileAdminHero
        displayName="Admin User"
        memberSinceLabel="Member since 2024"
        profile={profile({ role: 'admin' })}
      />,
    );

    expect(defaultAdminHero.getByTestId('profile-admin-hero')).toBeTruthy();
    defaultAdminHero.unmount();

    const imageAdminHero = render(
      <ProfileAdminHero
        displayName="Admin User"
        isTablet
        memberSinceLabel="Member since 2024"
        profile={profile({ role: 'admin', avatarUrl: 'https://cdn.test/admin.jpg' })}
      />,
    );

    expect(imageAdminHero.getByText('Admin')).toBeTruthy();
  });

  it('renders owner mode card branches', () => {
    const onValueChange = jest.fn();
    const { rerender } = render(
      <ProfileOwnerModeCard
        canUseOwnerMode={false}
        isOwnerModeEnabled={true}
        onValueChange={onValueChange}
      />,
    );

    expect(screen.getByText('Driver Mode')).toBeTruthy();
    expect(screen.getByText('List a spot first to unlock owner tools')).toBeTruthy();
    expect(screen.getByTestId('profile-owner-mode-switch').props.disabled).toBe(true);
    expect(screen.getByTestId('profile-owner-mode-switch').props.value).toBe(false);

    rerender(
      <ProfileOwnerModeCard
        canUseOwnerMode
        isOwnerModeEnabled={false}
        isTablet
        isUpdating
        onValueChange={onValueChange}
      />,
    );

    expect(screen.getByText('Owner Mode')).toBeTruthy();
    expect(screen.getByText('Manage your listed spots')).toBeTruthy();
    expect(screen.getByTestId('profile-owner-mode-switch').props.disabled).toBe(true);

    rerender(
      <ProfileOwnerModeCard canUseOwnerMode isOwnerModeEnabled onValueChange={onValueChange} />,
    );

    expect(screen.getByText('Driver Mode')).toBeTruthy();
    expect(screen.getByText('Browse and book parking spots')).toBeTruthy();
  });

  it('runs owner mode modal actions on mobile and tablet layouts', () => {
    const onClose = jest.fn();
    const onConfirm = jest.fn();
    const { rerender } = render(<ProfileOwnerModeModal onClose={onClose} onConfirm={onConfirm} />);

    expect(screen.getByText('Earn with your space')).toBeTruthy();
    expect(screen.getByText('List for free')).toBeTruthy();
    fireEvent.press(screen.getByTestId('profile-owner-mode-modal-confirm-button'));
    fireEvent.press(screen.getByTestId('profile-owner-mode-modal-dismiss-button'));
    fireEvent.press(screen.getByTestId('profile-owner-mode-modal-backdrop'));

    setDevice(true);
    rerender(<ProfileOwnerModeModal onClose={onClose} onConfirm={onConfirm} />);
    fireEvent.press(screen.getByTestId('profile-owner-mode-modal-close-button'));

    expect(onConfirm).toHaveBeenCalledTimes(1);
    expect(onClose).toHaveBeenCalledTimes(3);
  });

  it('applies appearance modal selections across mobile and tablet layouts', () => {
    const onApply = jest.fn();
    const onClose = jest.fn();
    const { rerender } = render(
      <ProfileAppearanceModal initialPreference="dark" onApply={onApply} onClose={onClose} />,
    );

    expect(screen.getByText('Appearance')).toBeTruthy();
    fireEvent.press(screen.getByTestId('profile-appearance-option-highContrastLight'));
    fireEvent.press(screen.getByTestId('profile-appearance-apply-button'));
    fireEvent.press(screen.getByTestId('profile-appearance-modal-backdrop'));

    setDevice(true);
    rerender(
      <ProfileAppearanceModal initialPreference="light" onApply={onApply} onClose={onClose} />,
    );
    fireEvent.press(screen.getByTestId('profile-appearance-option-highContrastDark'));
    fireEvent.press(screen.getByTestId('profile-appearance-apply-button'));

    expect(onApply).toHaveBeenNthCalledWith(1, 'highContrastLight');
    expect(onApply).toHaveBeenNthCalledWith(2, 'highContrastDark');
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('renders appearance option card contrast and selected states', () => {
    const onPress = jest.fn();
    const theme = getParklyTheme('dark');
    const { rerender } = render(
      <ProfileAppearanceOptionCard
        description="Standard dark theme"
        label="Dark"
        onPress={onPress}
        selected={false}
        theme={theme}
        value="dark"
      />,
    );

    fireEvent.press(screen.getByTestId('profile-appearance-option-dark'));
    expect(onPress).toHaveBeenCalledTimes(1);

    rerender(
      <ProfileAppearanceOptionCard
        description="Enhanced visibility"
        isTablet
        label="High Contrast Dark"
        onPress={onPress}
        selected
        theme={theme}
        value="highContrastDark"
      />,
    );
    expect(screen.getByText('Dark')).toBeTruthy();

    rerender(
      <ProfileAppearanceOptionCard
        description="Enhanced visibility"
        isTablet
        label="High Contrast Light"
        onPress={onPress}
        selected={false}
        theme={theme}
        value={'highContrastLight' as AppearancePreference}
      />,
    );
    expect(screen.getByText('Light')).toBeTruthy();
  });

  it('renders setting and error rows with default sizing', () => {
    const onPress = jest.fn();
    const onRetry = jest.fn();
    const settingRow = render(
      <ProfileSettingRow
        icon={<Feather name="user" size={16} />}
        onPress={onPress}
        testID="setting-row"
        title="Personal Information"
      />,
    );

    fireEvent.press(settingRow.getByTestId('setting-row'));
    expect(onPress).toHaveBeenCalledTimes(1);
    settingRow.unmount();

    const errorBanner = render(<ProfileErrorBanner message="Refresh failed" />);
    expect(errorBanner.getByText('Profile refresh failed')).toBeTruthy();
    errorBanner.unmount();

    const retryBanner = render(
      <ProfileErrorBanner
        isTablet
        message="Refresh failed"
        onRetry={onRetry}
        title="Retry profile"
      />,
    );
    fireEvent.press(retryBanner.getByText('Retry'));
    expect(onRetry).toHaveBeenCalledTimes(1);

    retryBanner.unmount();

    const tabletSettingRow = render(
      <ProfileSettingRow
        icon={<Feather name="bell" size={18} />}
        isTablet
        onPress={onPress}
        showTopBorder
        testID="tablet-setting-row"
        title="Notifications"
      />,
    );

    fireEvent.press(tabletSettingRow.getByTestId('tablet-setting-row'));
    expect(onPress).toHaveBeenCalledTimes(2);
  });
});
