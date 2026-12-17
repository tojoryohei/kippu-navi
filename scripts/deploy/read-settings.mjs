import { appendFileSync } from 'node:fs';
import settings from './settings.json' with { type: 'json' };

const environment = process.env.DEPLOY_ENVIRONMENT;
if (!['staging', 'production'].includes(environment)) throw new Error('公開環境が不正です');

const values = { ...settings.common, ...settings[environment] };
for (const key of process.argv.slice(2)) {
  const value = values[key];
  if (typeof value !== 'string' || !value.trim() || /[\r\n]/.test(value)) {
    throw new Error(`公開設定が不正です: ${environment} / ${key}`);
  }
  appendFileSync(process.env.GITHUB_OUTPUT, `${key}=${value}\n`);
}
