#!/usr/bin/env node

import { spawnSync } from 'node:child_process';
import { existsSync, mkdtempSync, readdirSync, readFileSync, rmSync } from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const PROJECT_ROOT = path.resolve(__dirname, '..', '..');
const IOS_DIR = path.join(PROJECT_ROOT, 'ios');
const IOS_WORKSPACE = path.join(IOS_DIR, 'frontend.xcworkspace');
const IOS_PROJECT = path.join(IOS_DIR, 'frontend.xcodeproj');
const PODFILE = path.join(IOS_DIR, 'Podfile');
const PODFILE_LOCK = path.join(IOS_DIR, 'Podfile.lock');
const PODS_DIR = path.join(IOS_DIR, 'Pods');
const PODS_MANIFEST_LOCK = path.join(PODS_DIR, 'Manifest.lock');
const PODS_RELEASE_XCCONFIG = path.join(
  PODS_DIR,
  'Target Support Files',
  'Pods-frontend',
  'Pods-frontend.release.xcconfig',
);
const PODS_DEBUG_XCCONFIG = path.join(
  PODS_DIR,
  'Target Support Files',
  'Pods-frontend',
  'Pods-frontend.debug.xcconfig',
);
const LOCAL_PODSPECS_DIR = path.join(PODS_DIR, 'Local Podspecs');
const IOS_DEPLOYMENT_TARGET = process.env.IOS_DEPLOYMENT_TARGET ?? '15.1';

function run(command, args, options = {}) {
  const result = spawnSync(command, args, {
    cwd: options.cwd ?? PROJECT_ROOT,
    stdio: options.stdio ?? 'inherit',
    encoding: 'utf8',
    env: {
      ...process.env,
      EXPO_NO_TELEMETRY: '1',
      CI: process.env.CI ?? '1',
    },
  });

  if (result.error) {
    console.error(`Failed to run ${command}: ${result.error.message}`);
    process.exit(1);
  }

  if ((result.status ?? 1) !== 0) {
    process.exit(result.status ?? 1);
  }
}

function hasNativeIosProject() {
  return existsSync(IOS_WORKSPACE) || existsSync(IOS_PROJECT);
}

function canRun(command) {
  const result = spawnSync(command, ['--version'], {
    stdio: 'ignore',
  });

  return !result.error && (result.status ?? 1) === 0;
}

function readTextIfExists(filePath) {
  if (!existsSync(filePath)) {
    return null;
  }

  return readFileSync(filePath, 'utf8');
}

function readJsonIfExists(filePath) {
  const text = readTextIfExists(filePath);

  if (text === null) {
    return null;
  }

  return JSON.parse(text);
}

function escapeRegExp(value) {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function localPodsRequireLockUpdate() {
  if (!existsSync(LOCAL_PODSPECS_DIR)) {
    return false;
  }

  const podfileLock = readTextIfExists(PODFILE_LOCK);

  if (podfileLock === null) {
    return true;
  }

  return readdirSync(LOCAL_PODSPECS_DIR)
    .filter((fileName) => fileName.endsWith('.podspec.json'))
    .some((fileName) => {
      const podspec = readJsonIfExists(path.join(LOCAL_PODSPECS_DIR, fileName));

      if (!podspec?.name || !podspec?.version) {
        return false;
      }

      const lockEntry = new RegExp(
        `^  - ${escapeRegExp(podspec.name)} \\(${escapeRegExp(podspec.version)}\\)(?::)?$`,
        'm',
      );

      return !lockEntry.test(podfileLock);
    });
}

function podsInstallRequired() {
  if (!existsSync(PODFILE)) {
    return false;
  }

  if (!existsSync(PODS_RELEASE_XCCONFIG) || !existsSync(PODS_DEBUG_XCCONFIG)) {
    return true;
  }

  const podfileLock = readTextIfExists(PODFILE_LOCK);
  const podsManifestLock = readTextIfExists(PODS_MANIFEST_LOCK);

  if (podfileLock === null || podsManifestLock === null) {
    return true;
  }

  return podfileLock !== podsManifestLock;
}

function ensureCocoaPodsDependencies() {
  const lockUpdateRequired = localPodsRequireLockUpdate();

  if (!lockUpdateRequired && !podsInstallRequired()) {
    return;
  }

  if (!canRun('pod')) {
    console.error(
      'CocoaPods is required for iOS build verification, but the `pod` command is unavailable. Install CocoaPods and retry.',
    );
    process.exit(1);
  }

  const installArgs = lockUpdateRequired ? ['install'] : ['install', '--deployment'];
  console.log(`CocoaPods support files are missing or out of sync. Running \`pod ${installArgs.join(' ')}\`...`);
  run('pod', installArgs, { cwd: IOS_DIR });
}

function verifyTypescript() {
  console.log('Running TypeScript check...');
  run('npx', ['tsc', '--noEmit']);
  console.log('TypeScript check passed.');
}

function verifyNativeIosBuild() {
  if (process.platform !== 'darwin') {
    console.log('Native iOS build verification is only supported on macOS - skipping.');
    return;
  }

  ensureCocoaPodsDependencies();

  const derivedDataPath = process.env.XCODE_DERIVED_DATA_PATH ?? path.join('ios', 'build');
  const commonArgs = [
    '-scheme',
    'frontend',
    '-configuration',
    'Release',
    '-sdk',
    'iphonesimulator',
    '-destination',
    'generic/platform=iOS Simulator',
    '-derivedDataPath',
    derivedDataPath,
    'CODE_SIGNING_ALLOWED=NO',
    'CODE_SIGNING_REQUIRED=NO',
    `IPHONEOS_DEPLOYMENT_TARGET=${IOS_DEPLOYMENT_TARGET}`,
    'build',
  ];

  if (existsSync(IOS_WORKSPACE)) {
    console.log('Verifying native iOS workspace build with xcodebuild...');
    run('xcodebuild', ['-workspace', IOS_WORKSPACE, ...commonArgs]);
    return;
  }

  console.log('Verifying native iOS project build with xcodebuild...');
  run('xcodebuild', ['-project', IOS_PROJECT, ...commonArgs]);
}

function verifyExpoManagedIosBundle() {
  const tempDir = mkdtempSync(path.join(os.tmpdir(), 'parkly-ios-verify-'));

  try {
    console.log('No native ios/ workspace found. Verifying Expo-managed iOS bundle export...');
    run('npx', ['--no-install', 'expo', 'export', '--platform', 'ios', '--output-dir', tempDir]);
  } finally {
    rmSync(tempDir, { force: true, recursive: true });
  }
}

verifyTypescript();

if (hasNativeIosProject()) {
  verifyNativeIosBuild();
} else {
  verifyExpoManagedIosBundle();
}
