import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import type { Options } from '@wdio/types';

export const APP_ID = process.env.APPIUM_APP_ID || 'com.dimondev.parkly';
export const COMMAND_TIMEOUT_SECONDS = Number(process.env.APPIUM_COMMAND_TIMEOUT_SECONDS || 120);
const MAX_INSTANCES = Number(process.env.APPIUM_MAX_INSTANCES || 1);
const MAX_INSTANCES_PER_CAPABILITY = Number(process.env.APPIUM_MAX_INSTANCES_PER_CAPABILITY || 1);
export const WAIT_TIMEOUT_MS = Number(process.env.APPIUM_WAIT_TIMEOUT_MS || 20000);
const APPIUM_CONFIG_DIR = path.dirname(fileURLToPath(import.meta.url));
const PROJECT_ROOT = path.resolve(APPIUM_CONFIG_DIR, '../..');
export const WDA_DERIVED_DATA_PATH = resolveProjectPath(
  process.env.APPIUM_WDA_DERIVED_DATA_PATH || path.join(os.tmpdir(), 'parkly-appium-wda'),
);
const IOS_APP_NAME = process.env.APPIUM_IOS_APP_NAME || 'frontend.app';
const IOS_BUILD_CONFIGURATION = process.env.APPIUM_IOS_CONFIGURATION || 'Release';

type AppiumCapabilityValue = boolean | number | string;
type AppiumCapabilities = Record<string, AppiumCapabilityValue>;
type WdioLogLevel = 'debug' | 'error' | 'info' | 'silent' | 'trace' | 'warn';

export const baseConfig = {
  runner: 'local',
  specs: [path.join(APPIUM_CONFIG_DIR, 'specs/**/*.spec.ts')],
  exclude: [],
  maxInstances: MAX_INSTANCES,
  maxInstancesPerCapability: MAX_INSTANCES_PER_CAPABILITY,
  logLevel: (process.env.WDIO_LOG_LEVEL || 'warn') as WdioLogLevel,
  bail: 0,
  waitforTimeout: WAIT_TIMEOUT_MS,
  connectionRetryTimeout: 120000,
  connectionRetryCount: 1,
  tsConfigPath: path.join(APPIUM_CONFIG_DIR, 'tsconfig.json'),
  services: [
    [
      'appium',
      {
        args: {
          relaxedSecurity: true,
        },
        logPath: path.join(APPIUM_CONFIG_DIR, 'logs'),
      },
    ],
  ],
  framework: 'mocha',
  reporters: ['spec'],
  mochaOpts: {
    ui: 'bdd',
    timeout: Number(process.env.APPIUM_MOCHA_TIMEOUT_MS || 300000),
  },
} satisfies Options.Testrunner;

function addOptionalCapability(
  capabilities: AppiumCapabilities,
  key: string,
  value: string | undefined,
) {
  if (value) {
    capabilities[key] = value;
  }

  return capabilities;
}

function envFlag(value: string | undefined) {
  value = value?.toLowerCase();
  return value === '1' || value === 'true' || value === 'yes';
}

function resolveProjectPath(value: string) {
  if (value.startsWith('~/')) {
    return path.join(os.homedir(), value.slice(2));
  }

  return path.isAbsolute(value) ? value : path.resolve(PROJECT_ROOT, value);
}

function findExistingPath(candidates: string[]) {
  return candidates.find((candidate) => fs.existsSync(candidate));
}

function resolveExistingIosAppPath() {
  const value = process.env.APPIUM_IOS_APP;
  if (!value) {
    return undefined;
  }

  const resolved = resolveProjectPath(value);

  if (!fs.existsSync(resolved)) {
    throw new Error(`APPIUM_IOS_APP points to a missing path: ${resolved}`);
  }

  return resolved;
}

function resolveIosAppPath() {
  const explicitAppPath = resolveExistingIosAppPath();
  if (explicitAppPath) {
    return explicitAppPath;
  }

  const derivedDataPath = resolveProjectPath(
    process.env.APPIUM_IOS_DERIVED_DATA_PATH || 'ios/build/appium',
  );

  return findExistingPath([
    path.join(
      derivedDataPath,
      'Build',
      'Products',
      `${IOS_BUILD_CONFIGURATION}-iphonesimulator`,
      IOS_APP_NAME,
    ),
    path.join(
      PROJECT_ROOT,
      'ios',
      'build',
      'Build',
      'Products',
      'Release-iphonesimulator',
      IOS_APP_NAME,
    ),
    path.join(
      PROJECT_ROOT,
      'ios',
      'build',
      'Build',
      'Products',
      'Debug-iphonesimulator',
      IOS_APP_NAME,
    ),
  ]);
}

function resolveAndroidSdkRoot() {
  const sdkRoot =
    process.env.ANDROID_HOME ||
    process.env.ANDROID_SDK_ROOT ||
    findExistingPath([
      path.join(os.homedir(), 'Library', 'Android', 'sdk'),
      path.join(os.homedir(), 'Android', 'Sdk'),
      '/opt/android-sdk',
      '/usr/local/share/android-sdk',
    ]);

  if (sdkRoot) {
    process.env.ANDROID_HOME = process.env.ANDROID_HOME || sdkRoot;
    process.env.ANDROID_SDK_ROOT = process.env.ANDROID_SDK_ROOT || sdkRoot;
  }

  return sdkRoot;
}

export function buildAndroidCapabilities(): AppiumCapabilities {
  if (!resolveAndroidSdkRoot()) {
    throw new Error(
      'Android UI tests require ANDROID_HOME or ANDROID_SDK_ROOT. Install Android Studio/SDK or export one of those variables before running npm run test:ui:android.',
    );
  }

  const capabilities: AppiumCapabilities = {
    platformName: 'Android',
    'appium:automationName': 'UiAutomator2',
    'wdio:maxInstances': MAX_INSTANCES_PER_CAPABILITY,
    'appium:deviceName': process.env.APPIUM_DEVICE_NAME || 'Android Emulator',
    'appium:appPackage': APP_ID,
    'appium:appActivity': process.env.APPIUM_ANDROID_ACTIVITY || '.MainActivity',
    'appium:autoGrantPermissions': true,
    'appium:noReset': false,
    'appium:newCommandTimeout': COMMAND_TIMEOUT_SECONDS,
  };

  addOptionalCapability(capabilities, 'appium:app', process.env.APPIUM_ANDROID_APP);
  addOptionalCapability(
    capabilities,
    'appium:platformVersion',
    process.env.APPIUM_PLATFORM_VERSION,
  );
  addOptionalCapability(
    capabilities,
    'appium:udid',
    process.env.APPIUM_ANDROID_UDID || process.env.APPIUM_UDID,
  );

  return capabilities;
}

export function buildIosCapabilities(): AppiumCapabilities {
  const iosAppPath = resolveIosAppPath();
  const iosUdid = process.env.APPIUM_IOS_UDID || process.env.APPIUM_UDID;

  if (!iosAppPath && !iosUdid) {
    throw new Error(
      [
        'iOS UI tests need either a simulator .app artifact or a target simulator UDID.',
        'Run npm run test:ui:ios to build and pass ios/build/appium automatically,',
        'or set APPIUM_IOS_APP=/path/to/Parkly.app,',
        'or install the app on a simulator and run APPIUM_IOS_UDID=<udid> APPIUM_IOS_SKIP_BUILD=1 npm run test:ui:ios.',
      ].join(' '),
    );
  }

  const capabilities: AppiumCapabilities = {
    platformName: 'iOS',
    'appium:automationName': 'XCUITest',
    'wdio:maxInstances': MAX_INSTANCES_PER_CAPABILITY,
    'appium:deviceName': process.env.APPIUM_DEVICE_NAME || 'iPhone 15',
    'appium:bundleId': APP_ID,
    'appium:autoAcceptAlerts': true,
    'appium:noReset': false,
    'appium:newCommandTimeout': COMMAND_TIMEOUT_SECONDS,
    'appium:derivedDataPath': WDA_DERIVED_DATA_PATH,
    'appium:wdaLaunchTimeout': Number(process.env.APPIUM_WDA_LAUNCH_TIMEOUT_MS || 120000),
    'appium:wdaConnectionTimeout': Number(process.env.APPIUM_WDA_CONNECTION_TIMEOUT_MS || 240000),
    'appium:wdaStartupRetries': Number(process.env.APPIUM_WDA_STARTUP_RETRIES || 3),
    'appium:wdaStartupRetryInterval': Number(
      process.env.APPIUM_WDA_STARTUP_RETRY_INTERVAL_MS || 10000,
    ),
    'appium:showXcodeLog': envFlag(process.env.APPIUM_SHOW_XCODE_LOG),
  };

  addOptionalCapability(capabilities, 'appium:app', iosAppPath);
  addOptionalCapability(capabilities, 'appium:udid', iosUdid);
  addOptionalCapability(
    capabilities,
    'appium:platformVersion',
    process.env.APPIUM_PLATFORM_VERSION,
  );

  return capabilities;
}
