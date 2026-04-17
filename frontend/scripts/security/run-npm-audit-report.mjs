#!/usr/bin/env node

import { mkdirSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { spawnSync } from 'node:child_process';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const projectRoot = path.resolve(__dirname, '..', '..');
const reportsDir = path.join(projectRoot, '.security-reports');
const jsonReportPath = path.join(reportsDir, 'npm-audit.json');
const summaryReportPath = path.join(reportsDir, 'npm-audit-summary.md');
const npmCommand = process.platform === 'win32' ? 'npm.cmd' : 'npm';

mkdirSync(reportsDir, { recursive: true });

const auditRun = spawnSync(npmCommand, ['audit', '--json', '--audit-level=moderate'], {
  cwd: projectRoot,
  encoding: 'utf8',
});

const stdout = auditRun.stdout ?? '';
const stderr = auditRun.stderr ?? '';
const rawOutput = stdout.trim().length > 0 ? stdout : stderr;

writeFileSync(jsonReportPath, rawOutput || '{}\n', 'utf8');

let parsed = null;
try {
  parsed = rawOutput ? JSON.parse(rawOutput) : null;
} catch {
  parsed = null;
}

const now = new Date().toISOString();

if (!parsed || typeof parsed !== 'object') {
  const summary = [
    '# npm audit summary',
    '',
    `Generated at: ${now}`,
    '',
    'Result: unable to parse npm audit JSON output.',
    '',
    'Raw output was written to `.security-reports/npm-audit.json`.',
    '',
    '---',
    '',
    'stderr:',
    '',
    '```text',
    stderr.trim() || '(empty)',
    '```',
  ].join('\n');

  writeFileSync(summaryReportPath, `${summary}\n`, 'utf8');
  console.error('npm audit report generation failed: could not parse JSON output.');
  process.exit(auditRun.status ?? 1);
}

const metadata = parsed.metadata && typeof parsed.metadata === 'object' ? parsed.metadata : {};
const vulnTotals =
  metadata.vulnerabilities && typeof metadata.vulnerabilities === 'object'
    ? metadata.vulnerabilities
    : {};

const hasStructuredVulnerabilitySummary =
  typeof vulnTotals === 'object' && Object.keys(vulnTotals).length > 0;
const hasAuditTransportError =
  typeof parsed.message === 'string' &&
  parsed.message.toLowerCase().includes('failed') &&
  !hasStructuredVulnerabilitySummary;

if (hasAuditTransportError) {
  const summary = [
    '# npm audit summary',
    '',
    `Generated at: ${now}`,
    '',
    'Result: npm audit request failed before vulnerability data could be retrieved.',
    '',
    `Message: ${parsed.message}`,
    '',
    'Raw output was written to `.security-reports/npm-audit.json`.',
  ].join('\n');

  writeFileSync(summaryReportPath, `${summary}\n`, 'utf8');
  console.error('npm audit request failed. See .security-reports/npm-audit-summary.md');
  process.exit(auditRun.status ?? 1);
}

const vulnerabilitiesByName =
  parsed.vulnerabilities && typeof parsed.vulnerabilities === 'object'
    ? Object.entries(parsed.vulnerabilities)
    : [];

const topFindings = vulnerabilitiesByName
  .map(([name, details]) => {
    const detailRecord = details && typeof details === 'object' ? details : {};
    const severity = String(detailRecord.severity ?? 'unknown');
    const via = Array.isArray(detailRecord.via) ? detailRecord.via.length : 0;
    const fixAvailable = detailRecord.fixAvailable ? 'yes' : 'no';
    return `- ${name}: severity=${severity}, via=${via}, fixAvailable=${fixAvailable}`;
  })
  .slice(0, 30);

const total =
  typeof vulnTotals.total === 'number'
    ? vulnTotals.total
    : ['critical', 'high', 'moderate', 'low', 'info']
        .map((key) => Number(vulnTotals[key] ?? 0))
        .reduce((acc, value) => acc + value, 0);

const summary = [
  '# npm audit summary',
  '',
  `Generated at: ${now}`,
  '',
  `- total: ${total}`,
  `- critical: ${Number(vulnTotals.critical ?? 0)}`,
  `- high: ${Number(vulnTotals.high ?? 0)}`,
  `- moderate: ${Number(vulnTotals.moderate ?? 0)}`,
  `- low: ${Number(vulnTotals.low ?? 0)}`,
  `- info: ${Number(vulnTotals.info ?? 0)}`,
  '',
  '## Top findings',
  '',
  ...(topFindings.length > 0 ? topFindings : ['- No named findings reported.']),
].join('\n');

writeFileSync(summaryReportPath, `${summary}\n`, 'utf8');

console.log(`Wrote ${jsonReportPath}`);
console.log(`Wrote ${summaryReportPath}`);

process.exit(auditRun.status ?? 0);
