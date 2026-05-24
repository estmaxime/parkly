import { act, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';

import { ParkingCoverPhotoImage } from '@/components/parking/parking-cover-photo-image';

const mockDispatch = jest.fn();
const mockInitiate = jest.fn((photoId: string) => ({ photoId, type: 'parking/photo' }));

jest.mock('expo-image', () => ({
  Image: ({ source, ...props }: { source: unknown }) => {
    const ReactActual = jest.requireActual<typeof import('react')>('react');
    const { View: MockView } = jest.requireActual<typeof import('react-native')>('react-native');

    return ReactActual.createElement(MockView, {
      ...props,
      source,
      testID: 'parking-cover-image',
    });
  },
}));

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_URL: 'https://api.parkly.test/api',
  },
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

describe('ParkingCoverPhotoImage', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockDispatch.mockResolvedValue({ data: 'https://cdn.test/photo.jpg' });
  });

  it('uses placeholder and direct http urls', async () => {
    const { rerender } = render(<ParkingCoverPhotoImage photoId={null} />);

    expect(screen.getByTestId('parking-cover-image').props.source).toBeTruthy();

    rerender(<ParkingCoverPhotoImage contentFit="contain" photoId="https://cdn.test/direct.jpg" />);

    await waitFor(() => {
      expect(screen.getByTestId('parking-cover-image').props.source).toEqual({
        uri: 'https://cdn.test/direct.jpg',
      });
    });
    expect(screen.getByTestId('parking-cover-image').props.contentFit).toBe('contain');
  });

  it('resolves relative urls against the backend url', async () => {
    const { rerender } = render(<ParkingCoverPhotoImage photoId="/images/a.jpg" />);

    await waitFor(() => {
      expect(screen.getByTestId('parking-cover-image').props.source).toEqual({
        uri: 'https://api.parkly.test/api/images/a.jpg',
      });
    });

    rerender(<ParkingCoverPhotoImage photoId="./images/b.jpg" />);
    await waitFor(() => {
      expect(screen.getByTestId('parking-cover-image').props.source).toEqual({
        uri: 'https://api.parkly.test/api/images/b.jpg',
      });
    });

    rerender(<ParkingCoverPhotoImage photoId="../images/c.jpg" />);
    await waitFor(() => {
      expect(screen.getByTestId('parking-cover-image').props.source).toEqual({
        uri: 'https://api.parkly.test/images/c.jpg',
      });
    });

    rerender(<ParkingCoverPhotoImage photoId="nested/images/d.jpg" />);
    await waitFor(() => {
      expect(screen.getByTestId('parking-cover-image').props.source).toEqual({
        uri: 'https://api.parkly.test/api/nested/images/d.jpg',
      });
    });
  });

  it('fetches download urls for opaque photo ids and ignores stale responses', async () => {
    let resolveFirst: ((value: { data: string }) => void) | null = null;
    mockDispatch
      .mockReturnValueOnce(
        new Promise((resolve) => {
          resolveFirst = resolve;
        }),
      )
      .mockResolvedValueOnce({ data: 'https://cdn.test/second.jpg' });

    const { rerender } = render(<ParkingCoverPhotoImage photoId="photo-1" />);
    rerender(<ParkingCoverPhotoImage photoId="photo-2" />);

    await act(async () => {
      resolveFirst?.({ data: 'https://cdn.test/stale.jpg' });
      await Promise.resolve();
    });

    await waitFor(() => {
      expect(screen.getByTestId('parking-cover-image').props.source).toEqual({
        uri: 'https://cdn.test/second.jpg',
      });
    });
    expect(mockInitiate).toHaveBeenCalledWith('photo-1');
    expect(mockInitiate).toHaveBeenCalledWith('photo-2');
  });

  it('keeps placeholder when download url lookup fails or returns no data', async () => {
    mockDispatch.mockResolvedValueOnce({}).mockRejectedValueOnce(new Error('offline'));

    const { rerender } = render(<ParkingCoverPhotoImage photoId="empty-photo" />);

    await waitFor(() => {
      expect(screen.getByTestId('parking-cover-image').props.source).toBeTruthy();
    });

    rerender(<ParkingCoverPhotoImage photoId="error-photo" />);

    await waitFor(() => {
      expect(mockInitiate).toHaveBeenCalledWith('error-photo');
    });
    expect(screen.getByTestId('parking-cover-image').props.source).toBeTruthy();
  });
});
