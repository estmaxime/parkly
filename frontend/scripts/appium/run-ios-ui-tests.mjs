#!/usr/bin/env node

import { spawnSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const projectRoot = path.resolve(scriptDir, '../..');
const wdioArgs = process.argv.slice(2);

function resolveProjectPath(value) {
  if (value.startsWith('~/')) {
    return path.join(os.homedir(), value.slice(2));
  }

  return path.isAbsolute(value) ? value : path.resolve(projectRoot, value);
}

function run(command, args, options = {}) {
  const result = spawnSync(command, args, {
    cwd: projectRoot,
    env: process.env,
    stdio: 'inherit',
    ...options,
  });

  if (result.error) {
    console.error(result.error.message);
    process.exit(1);
  }

  if (result.status !== 0) {
    process.exit(result.status ?? 1);
  }
}

function existingAppPath() {
  if (!process.env.APPIUM_IOS_APP) {
    return null;
  }

  const appPath = resolveProjectPath(process.env.APPIUM_IOS_APP);

  if (!fs.existsSync(appPath)) {
    console.error(`APPIUM_IOS_APP points to a missing path: ${appPath}`);
    process.exit(1);
  }

  return appPath;
}

const configuration = process.env.APPIUM_IOS_CONFIGURATION || 'Release';
const scheme = process.env.APPIUM_IOS_SCHEME || 'frontend';
const appName = process.env.APPIUM_IOS_APP_NAME || `${scheme}.app`;
const codeSigningAllowed = process.env.APPIUM_IOS_CODE_SIGNING_ALLOWED || 'NO';
const workspace = resolveProjectPath(
  process.env.APPIUM_IOS_WORKSPACE || 'ios/frontend.xcworkspace',
);
const derivedDataPath = resolveProjectPath(
  process.env.APPIUM_IOS_DERIVED_DATA_PATH || 'ios/build/appium',
);
const appPath =
  existingAppPath() ||
  path.join(derivedDataPath, 'Build', 'Products', `${configuration}-iphonesimulator`, appName);
const shouldBuild = !process.env.APPIUM_IOS_APP && process.env.APPIUM_IOS_SKIP_BUILD !== '1';

if (shouldBuild && (!fs.existsSync(appPath) || process.env.APPIUM_IOS_REBUILD === '1')) {
  console.log(`Building iOS simulator app for Appium: ${appPath}`);
  run('xcodebuild', [
    '-workspace',
    workspace,
    '-scheme',
    scheme,
    '-configuration',
    configuration,
    '-sdk',
    'iphonesimulator',
    '-derivedDataPath',
    derivedDataPath,
    '-destination',
    process.env.APPIUM_IOS_DESTINATION || 'generic/platform=iOS Simulator',
    `CODE_SIGNING_ALLOWED=${codeSigningAllowed}`,
    'build',
  ]);
}

if (!fs.existsSync(appPath) && !process.env.APPIUM_IOS_UDID && !process.env.APPIUM_UDID) {
  console.error(
    [
      `No iOS app artifact found at ${appPath}.`,
      'Run npm run test:ui:ios to build it automatically,',
      'set APPIUM_IOS_APP=/path/to/frontend.app,',
      'or set APPIUM_IOS_UDID with APPIUM_IOS_SKIP_BUILD=1 to target an already installed app.',
    ].join(' '),
  );
  process.exit(1);
}

run('npx', ['wdio', 'e2e/appium/wdio.ios.conf.ts', ...wdioArgs], {
  env: {
    ...process.env,
    APPIUM_IOS_APP: fs.existsSync(appPath) ? appPath : process.env.APPIUM_IOS_APP,
  },
});
