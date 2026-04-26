import { mkdtempSync, existsSync, rmSync } from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { spawnSync } from 'node:child_process';

const PROJECT_ROOT = process.cwd();
const IOS_DIR = path.join(PROJECT_ROOT, 'ios');
const IOS_WORKSPACE = path.join(IOS_DIR, 'frontend.xcworkspace');
const IOS_PROJECT = path.join(IOS_DIR, 'frontend.xcodeproj');

function run(command, args, options = {}) {
  const result = spawnSync(command, args, {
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

function verifyNativeIosBuild() {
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
    path.join('ios', 'build'),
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

if (hasNativeIosProject()) {
  verifyNativeIosBuild();
} else {
  verifyExpoManagedIosBundle();
}
