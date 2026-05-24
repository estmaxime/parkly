import { openDeepLink } from './app';
import { appiumBrowser as browser } from './appium-browser';
import { hideKeyboardIfOpen, tapTestId, typeIntoTestId, waitForTestId } from './selectors';

type LoginCredentials = {
  email: string;
  password: string;
};

export const NORMAL_USER: LoginCredentials = {
  email: process.env.MOCK_EMAIL || 'test@parkly.app',
  password: process.env.MOCK_PASSWORD || 'password123',
};

export const ADMIN_USER: LoginCredentials = {
  email: process.env.MOCK_ADMIN_EMAIL || 'admin@parkly.app',
  password: process.env.MOCK_ADMIN_PASSWORD || 'admin12345',
};

export const OWNER_USER: LoginCredentials = {
  email: process.env.MOCK_OWNER_EMAIL || 'owner@parkly.app',
  password: process.env.MOCK_OWNER_PASSWORD || 'owner12345',
};

async function loginWithCredentials(
  credentials: LoginCredentials,
  landingTestId: string,
  landingPath: string,
) {
  await waitForTestId('auth-login-screen', { timeout: 60000 });
  await typeIntoTestId('auth-email-input', credentials.email);
  await typeIntoTestId('auth-password-input', credentials.password);
  await hideKeyboardIfOpen({ useNativeDismiss: true });
  await tapTestId('auth-submit-button');
  await browser.pause(1500);
  await openDeepLink(landingPath);
  await waitForTestId(landingTestId, { timeout: 30000 });
}

export async function loginAsNormalUser() {
  await loginWithCredentials(NORMAL_USER, 'explore-screen', '/explore');
}

export async function loginAsAdmin() {
  await loginWithCredentials(ADMIN_USER, 'admin-screen', '/admin');
}

export async function loginAsOwner() {
  await loginWithCredentials(OWNER_USER, 'owner-parking-spots-screen', '/owner-parking-spots');
}
