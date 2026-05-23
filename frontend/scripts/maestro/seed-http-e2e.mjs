#!/usr/bin/env node
import { spawnSync } from 'node:child_process';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __filename = fileURLToPath(import.meta.url);
const frontendRoot = path.resolve(path.dirname(__filename), '..', '..');
const repoRoot = path.resolve(frontendRoot, '..');
const backendRoot = path.join(repoRoot, 'backend');
const seedSqlPath = path.join(backendRoot, 'db', 'seeds', 'seed_maestro_e2e.sql');

const seededEnv = {
  MAESTRO_HTTP_USER_EMAIL: 'maestro.driver@parkly.test',
  MAESTRO_HTTP_USER_PASSWORD: 'password123',
  MAESTRO_HTTP_OWNER_EMAIL: 'maestro.owner@parkly.test',
  MAESTRO_HTTP_OWNER_PASSWORD: 'password123',
  MAESTRO_HTTP_ADMIN_EMAIL: 'maestro.admin@parkly.test',
  MAESTRO_HTTP_ADMIN_PASSWORD: 'password123',
  MAESTRO_HTTP_PARKING_ID: '00000000-0000-4000-8000-000000000301',
  MAESTRO_HTTP_OWNER_PARKING_ID: '00000000-0000-4000-8000-000000000301',
  MAESTRO_HTTP_ADMIN_PARKING_ID: '00000000-0000-4000-8000-000000000301',
  MAESTRO_HTTP_ADMIN_USER_ID: '00000000-0000-4000-8000-000000000201',
  MAESTRO_HTTP_BOOKING_ID: '00000000-0000-4000-8000-000000000401',
  MAESTRO_HTTP_ACTIVE_BOOKING_ID: '00000000-0000-4000-8000-000000000401',
  MAESTRO_HTTP_UPCOMING_BOOKING_ID: '00000000-0000-4000-8000-000000000402',
  MAESTRO_HTTP_APPROVAL_BOOKING_ID: '00000000-0000-4000-8000-000000000404',
  MAESTRO_HTTP_OWNER_BOOKING_ID: '00000000-0000-4000-8000-000000000402',
  MAESTRO_HTTP_PAST_BOOKING_ID: '00000000-0000-4000-8000-000000000403',
  MAESTRO_HTTP_CONVERSATION_ID: '00000000-0000-4000-8000-000000000501',
  MAESTRO_HTTP_REVIEW_ID: '00000000-0000-4000-8000-000000000701',
};

const rawArgs = process.argv.slice(2);
const runSuite = rawArgs.includes('--run');
const skipSeed = rawArgs.includes('--skip-seed');
const showHelp = rawArgs.includes('--help') || rawArgs.includes('-h');
const passthroughArgs = rawArgs.filter(
  (arg) => !['--run', '--skip-seed', '--help', '-h'].includes(arg),
);

function printUsage() {
  console.log(`Usage:
  npm run maestro:http:seed
  npm run maestro:http:seeded -- [extra maestro args]

Environment:
  MAESTRO_E2E_DB_URL, DB_URL, or DATABASE_URL  Use host psql against this URL.
  If no DB URL is set, the script runs backend/docker-compose.yaml service maestro-e2e-seed.

Flags:
  --run        Run .maestro/http-comprehensive/ after seeding.
  --skip-seed Do not seed; only print/run with the deterministic env values.
`);
}

function runCommand(command, args, options = {}) {
  const result = spawnSync(command, args, {
    cwd: options.cwd ?? process.cwd(),
    env: process.env,
    stdio: 'inherit',
  });

  if (result.error) {
    return { code: 127, error: result.error };
  }

  return { code: result.status ?? 1, error: null };
}

function seedWithPsql(dbUrl) {
  console.log(`Seeding Maestro HTTP E2E data via psql: ${seedSqlPath}`);
  return runCommand('psql', [dbUrl, '-v', 'ON_ERROR_STOP=1', '-f', seedSqlPath], {
    cwd: repoRoot,
  });
}

function seedWithDockerCompose() {
  console.log('Seeding Maestro HTTP E2E data via docker compose service: maestro-e2e-seed');
  const args = ['compose', '--profile', 'seed', 'run', '--rm', 'maestro-e2e-seed'];
  const dockerResult = runCommand('docker', args, { cwd: backendRoot });

  if (dockerResult.code !== 127) {
    return dockerResult;
  }

  return runCommand('docker-compose', ['--profile', 'seed', 'run', '--rm', 'maestro-e2e-seed'], {
    cwd: backendRoot,
  });
}

function seedDatabase() {
  const dbUrl = process.env.MAESTRO_E2E_DB_URL ?? process.env.DB_URL ?? process.env.DATABASE_URL;
  return dbUrl ? seedWithPsql(dbUrl) : seedWithDockerCompose();
}

function resolvedSeededEnv() {
  return Object.fromEntries(
    Object.entries(seededEnv).map(([key, fallback]) => [key, process.env[key] || fallback]),
  );
}

function printSeededEnv() {
  const env = resolvedSeededEnv();
  console.log('\nSeeded Maestro env values:');
  for (const [key, value] of Object.entries(env)) {
    console.log(`export ${key}=${value}`);
  }

  const maestroEnvArgs = Object.entries(env)
    .map(([key, value]) => `--env ${key}=${value}`)
    .join(' ');

  console.log('\nRun the seeded HTTP comprehensive suite with:');
  console.log(`npm run maestro:http:comprehensive -- ${maestroEnvArgs}`);
}

function runMaestroSuite() {
  const envArgs = Object.entries(resolvedSeededEnv()).flatMap(([key, value]) => [
    '--env',
    `${key}=${value}`,
  ]);

  return runCommand(
    'maestro',
    ['test', '.maestro/http-comprehensive/', ...envArgs, ...passthroughArgs],
    {
      cwd: frontendRoot,
    },
  );
}

if (showHelp) {
  printUsage();
  process.exit(0);
}

if (!skipSeed) {
  const seedResult = seedDatabase();
  if (seedResult.code !== 0) {
    if (seedResult.error) {
      console.error(seedResult.error.message);
    }
    process.exit(seedResult.code);
  }
}

printSeededEnv();

if (runSuite) {
  const maestroResult = runMaestroSuite();
  if (maestroResult.error) {
    console.error(maestroResult.error.message);
  }
  process.exit(maestroResult.code);
}
