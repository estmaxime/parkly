import { URLSearchParams } from 'node:url';

import { APP_ID } from '../wdio.shared.conf';
import { appiumBrowser as browser } from './appium-browser';
import { optionalTapText, waitForTestId } from './selectors';

const APP_SCHEME = process.env.APPIUM_APP_SCHEME || 'com.dimondev.parkly';

export function toDeepLink(path: string) {
  if (path.startsWith(`${APP_SCHEME}://`)) {
    return path;
  }

  const normalizedPath = path.startsWith('/') ? path.slice(1) : path;

  return `${APP_SCHEME}:///${normalizedPath}`;
}

export async function dismissSystemAlerts() {
  const commonActions = [
    'Allow',
    'Allow While Using App',
    'While Using the App',
    'Only This Time',
    'OK',
    'Open',
  ];

  for (const label of commonActions) {
    await optionalTapText(label);
  }
}

export async function restartAppExpectingLogin() {
  await browser.reloadSession();
  await dismissSystemAlerts();
  await waitForTestId('auth-login-screen', { timeout: 60000 });
}

export async function openDeepLink(path: string) {
  const url = toDeepLink(path);

  if (browser.isAndroid) {
    await browser.execute('mobile: deepLink', {
      package: APP_ID,
      url,
    });
  } else if (browser.isIOS) {
    try {
      await browser.execute('mobile: deepLink', {
        bundleId: APP_ID,
        url,
      });
    } catch {
      await browser.url(url);
    }
  } else {
    await browser.url(url);
  }

  await dismissSystemAlerts();
  await browser.pause(500);
}

export function routeWithParams(path: string, params: Record<string, string>) {
  const query = new URLSearchParams(params).toString();

  return query ? `${path}?${query}` : path;
}

export async function openAndExpect(path: string, testId: string) {
  await openDeepLink(path);
  await waitForTestId(testId, { timeout: 30000 });
}
