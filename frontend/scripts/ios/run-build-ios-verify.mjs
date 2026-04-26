#!/usr/bin/env node

import { spawnSync } from 'node:child_process';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const projectRoot = path.resolve(__dirname, '..', '..');

function run(command, args, options = {}) {
  return spawnSync(command, args, {
    cwd: projectRoot,
    stdio: options.stdio ?? 'inherit',
    encoding: 'utf8',
    env: process.env,
  });
}

if (process.platform !== 'darwin') {
  console.log('iOS build verification is only supported on macOS — skipping.');
  process.exit(0);
}

// TypeScript check first — fast and catches most errors before hitting xcodebuild.
console.log('Running TypeScript check...');
const tscResult = run('npx', ['tsc', '--noEmit']);
if (tscResult.status !== 0) {
  console.error('TypeScript check failed.');
  process.exit(tscResult.status ?? 1);
}
console.log('TypeScript check passed.');

// iOS build via xcodebuild against the simulator SDK.
// CODE_SIGNING_ALLOWED=NO avoids certificate requirements in pre-push context.
console.log('Running iOS build verification...');
const xcodebuildResult = run('xcodebuild', [
  '-workspace', 'ios/frontend.xcworkspace',
  '-scheme', 'frontend',
  '-configuration', 'Debug',
  '-sdk', 'iphonesimulator',
  '-destination', 'generic/platform=iOS Simulator',
  'CODE_SIGNING_ALLOWED=NO',
  'build',
]);

if (xcodebuildResult.status !== 0) {
  console.error('iOS build verification failed.');
  process.exit(xcodebuildResult.status ?? 1);
}

console.log('iOS build verification passed.');
