import { render, screen } from '@testing-library/react-native';
import React from 'react';
import { Platform } from 'react-native';

import { RtcVideoView } from '@/components/call/rtc-video-view';

const originalPlatformOS = Platform.OS;

function setPlatformOS(os: typeof Platform.OS) {
  Object.defineProperty(Platform, 'OS', {
    configurable: true,
    get: () => os,
  });
}

function mockReactForDirectRender() {
  jest.doMock('react', () => ({
    ...jest.requireActual<typeof import('react')>('react'),
    useMemo: (factory: () => unknown) => factory(),
  }));
}

function mockReactNativeIOS() {
  jest.doMock('react-native', () => {
    const actual = jest.requireActual<typeof import('react-native')>('react-native');

    return new Proxy(actual, {
      get(target, property, receiver) {
        if (property === 'Platform') {
          return {
            ...Reflect.get(target, property, receiver),
            OS: 'ios',
          };
        }

        return Reflect.get(target, property, receiver);
      },
    });
  });
}

describe('RtcVideoView', () => {
  afterEach(() => {
    jest.dontMock('react');
    jest.dontMock('react-native');
    jest.dontMock('react-native-webrtc');
    setPlatformOS(originalPlatformOS);
  });

  it('does not render without a stream url', () => {
    render(<RtcVideoView testID="rtc-video" />);

    expect(screen.queryByTestId('rtc-video')).toBeNull();
  });

  it('renders a plain view fallback on web', () => {
    setPlatformOS('web');

    render(<RtcVideoView streamUrl="stream-1" style={{ height: 100 }} testID="rtc-video" />);

    expect(screen.getByTestId('rtc-video')).toBeTruthy();
  });

  it('renders the native RTC view when available', () => {
    setPlatformOS('ios');

    render(
      <RtcVideoView
        mirror
        objectFit="contain"
        streamUrl="stream-1"
        testID="rtc-video"
        zOrder={2}
      />,
    );

    expect(screen.getByTestId('rtc-video')).toBeTruthy();
  });

  it('returns the native RTC element with video props when the native export is present', () => {
    jest.resetModules();
    mockReactForDirectRender();
    mockReactNativeIOS();
    jest.doMock('react-native-webrtc', () => ({
      __esModule: true,
      RTCView: 'RTCView',
    }));

    jest.isolateModules(() => {
      const { RtcVideoView: IsolatedRtcVideoView } = jest.requireActual<
        typeof import('@/components/call/rtc-video-view')
      >('@/components/call/rtc-video-view');

      const element = IsolatedRtcVideoView({
        mirror: true,
        objectFit: 'contain',
        streamUrl: 'stream-4',
        testID: 'rtc-native',
        zOrder: 2,
      });

      expect(element).toEqual(
        expect.objectContaining({
          props: expect.objectContaining({
            mirror: true,
            objectFit: 'contain',
            streamURL: 'stream-4',
            testID: 'rtc-native',
            zOrder: 2,
          }),
          type: 'RTCView',
        }),
      );
    });
  });

  it('falls back when the native module has no RTC view export', () => {
    jest.resetModules();
    mockReactForDirectRender();
    mockReactNativeIOS();
    jest.doMock('react-native-webrtc', () => ({
      __esModule: true,
      RTCView: undefined,
    }));

    jest.isolateModules(() => {
      const { RtcVideoView: IsolatedRtcVideoView } = jest.requireActual<
        typeof import('@/components/call/rtc-video-view')
      >('@/components/call/rtc-video-view');

      const element = IsolatedRtcVideoView({
        streamUrl: 'stream-2',
        testID: 'rtc-fallback',
      });

      expect(element).toEqual(
        expect.objectContaining({
          props: expect.objectContaining({ testID: 'rtc-fallback' }),
        }),
      );
    });
  });

  it('falls back when loading the native module throws', () => {
    jest.resetModules();
    mockReactForDirectRender();
    mockReactNativeIOS();
    jest.doMock('react-native-webrtc', () => {
      throw new Error('Native WebRTC unavailable');
    });

    jest.isolateModules(() => {
      const { RtcVideoView: IsolatedRtcVideoView } = jest.requireActual<
        typeof import('@/components/call/rtc-video-view')
      >('@/components/call/rtc-video-view');

      const element = IsolatedRtcVideoView({
        streamUrl: 'stream-3',
        testID: 'rtc-throwing-fallback',
      });

      expect(element).toEqual(
        expect.objectContaining({
          props: expect.objectContaining({ testID: 'rtc-throwing-fallback' }),
        }),
      );
    });
  });
});
