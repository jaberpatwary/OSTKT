import { existsSync } from 'node:fs';
import { spawnSync } from 'node:child_process';

try {
  process.loadEnvFile();
} catch (error) {
  if (error.code !== 'ENOENT') {
    console.error(`Could not read .env: ${error.message}`);
    process.exit(1);
  }
}

const requiredSettings = [
  'POSTGRES_PASSWORD', 'POSTGRES_ADMIN_PASSWORD', 'APP_DOMAIN', 'ACME_EMAIL',
  'MFA_ENCRYPTION_KEY', 'SMTP_HOST', 'SMTP_USER', 'SMTP_PASS', 'SMTP_FROM',
  'RESTIC_REPOSITORY', 'RESTIC_PASSWORD',
];
const missingSettings = requiredSettings.filter((name) => !process.env[name]?.trim());
if (missingSettings.length) {
  console.error(`Production settings are missing: ${missingSettings.join(', ')}`);
  process.exit(1);
}

const bootstrapUser = process.env.APP_USER?.trim() ?? '';
const bootstrapPassword = process.env.APP_PASS ?? '';
if (Boolean(bootstrapUser) !== Boolean(bootstrapPassword)) {
  console.error('APP_USER and APP_PASS must both be set for first bootstrap or both be omitted after accounts exist.');
  process.exit(1);
}
if (bootstrapUser) {
  const commonPasswords = ['admin', 'password', 'changeme', 'admin123', 'password123'];
  if (Buffer.byteLength(bootstrapPassword) < 16 || bootstrapPassword.toLowerCase() === bootstrapUser.toLowerCase() || commonPasswords.includes(bootstrapPassword.toLowerCase())) {
    console.error('APP_PASS must be a unique password of at least 16 bytes for the first administrator.');
    process.exit(1);
  }
}

const mfaKey = process.env.MFA_ENCRYPTION_KEY.trim();
if (!/^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$/.test(mfaKey) || Buffer.from(mfaKey, 'base64').length !== 32) {
  console.error('MFA_ENCRYPTION_KEY must be a base64-encoded 32-byte key.');
  process.exit(1);
}

if (!existsSync('employees.xlsx')) {
  console.error('employees.xlsx is missing. Place the private employee workbook in the Compose project directory.');
  process.exit(1);
}

const result = spawnSync('docker', [
  'compose', '-f', 'compose.yaml', '-f', 'compose.production.yaml',
  '--profile', 'production', 'config', '--quiet',
], { stdio: 'inherit' });

if (result.error) {
  console.error(`Could not run Docker Compose: ${result.error.message}`);
  process.exit(1);
}
if (result.status !== 0) process.exit(result.status ?? 1);

console.log('Production Compose configuration and employee workbook are present. No services were started or changed.');
