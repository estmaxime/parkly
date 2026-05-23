import { act, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { View } from 'react-native';

import { ParkingDetailFeatureChip } from '@/components/parking-detail/parking-detail-feature-chip';
import { ParkingDetailMap } from '@/components/parking-detail/parking-detail-map.native';
import { ParkingDetailOwnerAvatar } from '@/components/parking-detail/parking-detail-owner-avatar';
import { getParklyTheme } from '@/constants/theme';
import type { ParkingFeature, ParkingFeatureKind } from '@/services/parking';

const mockDispatch = jest.fn();
const mockInitiate = jest.fn((photoId: string) => ({ photoId, type: 'photo/downloadUrl' }));
const mockUseParklyTheme = jest.fn();

jest.mock('expo-image', () => ({
  Image: 'Image',
}));

jest.mock('react-native-maps', () => {
  const ReactActual = jest.requireActual<typeof import('react')>('react');
  const { View: MockView } = jest.requireActual<typeof import('react-native')>('react-native');

  return {
    __esModule: true,
    default: ({ children, ...props }: { children?: React.ReactNode }) =>
      ReactActual.createElement(MockView, { ...props, testID: 'detail-map-view' }, children),
    Marker: ({ children, ...props }: { children?: React.ReactNode }) =>
      ReactActual.createElement(MockView, { ...props, testID: 'detail-map-marker' }, children),
  };
});

jest.mock('@/hooks/use-parkly-theme', () => ({
  useParklyTheme: () => mockUseParklyTheme(),
}));

jest.mock('@/store/hooks', () => ({
  useAppDispatch: () => mockDispatch,
}));

jest.mock('@/store/api/parking-api', () => ({
  parkingApi: {
    endpoints: {
      getParkingPhotoDownloadUrl: {
        initiate: (photoId: string) => mockInitiate(photoId),
      },
    },
  },
}));

function setTheme(appearancePreference: 'dark' | 'highContrastDark' = 'dark') {
  mockUseParklyTheme.mockReturnValue({
    appearancePreference,
    theme: getParklyTheme(appearancePreference),
  });
}

const feature = (kind: ParkingFeatureKind): ParkingFeature => ({
  id: kind,
  kind,
  label: `${kind} feature`,
});

describe('parking detail component coverage', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    setTheme();
  });

  it('renders every parking feature icon branch and high contrast styles', () => {
    const kinds: ParkingFeatureKind[] = [
      'camera',
      'sun',
      'shield',
      'key',
      'phone',
      'moon',
      'home',
      'car',
    ];
    const featureList = render(
      <View>
        {kinds.map((kind) => (
          <ParkingDetailFeatureChip key={kind} feature={feature(kind)} />
        ))}
      </View>,
    );

    for (const kind of kinds) {
      expect(featureList.getByTestId(`parking-detail-feature-${kind}`)).toBeTruthy();
    }
    featureList.unmount();

    setTheme('highContrastDark');
    const highContrastChip = render(<ParkingDetailFeatureChip feature={feature('camera')} />);
    expect(highContrastChip.getByTestId('parking-detail-feature-camera').props.style).toEqual(
      expect.objectContaining({
        backgroundColor: '#000000',
        borderColor: '#FFFFFF',
      }),
    );
  });

  it('renders the native map marker in standard and high contrast modes', () => {
    const { rerender } = render(<ParkingDetailMap latitude={48.1486} longitude={17.1077} />);

    expect(screen.getByTestId('detail-map-view').props.initialRegion).toEqual(
      expect.objectContaining({ latitude: 48.1486, longitude: 17.1077 }),
    );
    expect(screen.getByTestId('detail-map-marker').props.coordinate).toEqual({
      latitude: 48.1486,
      longitude: 17.1077,
    });

    setTheme('highContrastDark');
    rerender(<ParkingDetailMap latitude={1} longitude={2} />);
    expect(screen.getByTestId('detail-map-marker')).toBeTruthy();
  });

  it('renders direct, fallback, and http-photo owner avatars', () => {
    const { rerender } = render(
      <ParkingDetailOwnerAvatar
        avatarUrl="https://cdn.test/avatar.jpg"
        photoId={null}
        initials="AR"
      />,
    );

    expect(screen.getByLabelText('AR avatar')).toBeTruthy();

    setTheme('highContrastDark');
    rerender(<ParkingDetailOwnerAvatar avatarUrl={null} photoId={null} initials="AR" />);
    expect(screen.getByText('AR')).toBeTruthy();

    rerender(
      <ParkingDetailOwnerAvatar
        avatarUrl={null}
        photoId="https://cdn.test/photo.jpg"
        initials="HP"
      />,
    );
    expect(screen.getByLabelText('HP avatar')).toBeTruthy();
  });

  it('resolves photo-id avatars and ignores stale responses', async () => {
    let resolveFirst: ((value: { data: string }) => void) | null = null;
    mockDispatch
      .mockReturnValueOnce(
        new Promise((resolve) => {
          resolveFirst = resolve;
        }),
      )
      .mockResolvedValueOnce({ data: 'https://cdn.test/photo-2.jpg' });

    const { rerender } = render(
      <ParkingDetailOwnerAvatar avatarUrl={null} photoId="photo-1" initials="P1" />,
    );

    rerender(<ParkingDetailOwnerAvatar avatarUrl={null} photoId="photo-2" initials="P2" />);

    await act(async () => {
      resolveFirst?.({ data: 'https://cdn.test/stale.jpg' });
      await Promise.resolve();
    });

    await waitFor(() => {
      expect(screen.getByLabelText('P2 avatar')).toBeTruthy();
    });
    expect(mockInitiate).toHaveBeenCalledWith('photo-1');
    expect(mockInitiate).toHaveBeenCalledWith('photo-2');
  });

  it('keeps owner avatar fallback when photo resolution fails or has no data', async () => {
    mockDispatch.mockResolvedValueOnce({}).mockRejectedValueOnce(new Error('offline'));

    const { rerender } = render(
      <ParkingDetailOwnerAvatar avatarUrl={null} photoId="photo-empty" initials="PE" />,
    );

    await waitFor(() => {
      expect(screen.getByText('PE')).toBeTruthy();
    });

    rerender(<ParkingDetailOwnerAvatar avatarUrl={null} photoId="photo-error" initials="PX" />);

    await waitFor(() => {
      expect(screen.getByText('PX')).toBeTruthy();
    });
  });
});
