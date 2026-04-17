import { spawnSync } from 'node:child_process';

const DEFAULT_APP_ID = 'com.dimondev.parkly';
const FLOW_PATH = '.maestro/flows/';

function run(command, args, options = {}) {
  return spawnSync(command, args, {
    stdio: options.stdio ?? 'pipe',
    encoding: 'utf8',
    env: process.env,
  });
}

function runMaestro() {
  const result = spawnSync('maestro', ['test', FLOW_PATH], {
    stdio: 'inherit',
    env: process.env,
  });

  if (result.error) {
    console.error(`Failed to run Maestro: ${result.error.message}`);
    process.exit(1);
  }

  process.exit(result.status ?? 1);
}

function shouldRunStrictly() {
  if (process.env.MAESTRO_APP_ID) {
    return true;
  }

  if (process.platform !== 'darwin') {
    return true;
  }

  const installedApp = run('xcrun', ['simctl', 'get_app_container', 'booted', DEFAULT_APP_ID, 'app']);
  return installedApp.status === 0;
}

if (shouldRunStrictly()) {
  runMaestro();
}

console.log(`Skipping Maestro in pre-commit: ${DEFAULT_APP_ID} is not installed on the booted simulator.`);
console.log('Run `npm run maestro` after installing the app build, or set `MAESTRO_APP_ID` explicitly for another target.');
