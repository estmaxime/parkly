#!/usr/bin/env node

import { spawnSync } from 'node:child_process';
import { existsSync, mkdtempSync, rmSync } from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const PROJECT_ROOT = path.resolve(__dirname, '..', '..');
const IOS_DIR = path.join(PROJECT_ROOT, 'ios');
const IOS_WORKSPACE = path.join(IOS_DIR, 'frontend.xcworkspace');
const IOS_PROJECT = path.join(IOS_DIR, 'frontend.xcodeproj');

function run(command, args, options = {}) {
  const result = spawnSync(command, args, {
    cwd: PROJECT_ROOT,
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
