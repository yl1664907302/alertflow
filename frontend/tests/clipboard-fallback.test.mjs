import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');

assert.match(appSource, /async function copyTextToClipboard\(text: string\): Promise<boolean>/, 'Clipboard writes should be wrapped in a reusable helper');
assert.match(appSource, /navigator\.clipboard\?\.writeText/, 'The helper should use the Clipboard API when it is available');
assert.match(appSource, /document\.createElement\('textarea'\)/, 'The helper should fall back to a temporary textarea');
assert.match(appSource, /document\.execCommand\('copy'\)/, 'The fallback should copy through document.execCommand');
assert.match(appSource, /finally\s*\{[\s\S]*textarea\.remove\(\)/, 'The fallback textarea should always be removed');
assert.match(appSource, /if \(url\.port === '5173'\) \{[\s\S]*url\.port = '8080';/, 'Webhook URLs copied from the dev frontend should point at the backend port for both localhost and LAN IP access');
assert.doesNotMatch(appSource, /url\.hostname === 'localhost' && url\.port === '5173'/, 'Webhook URL port rewrite should not be limited to localhost');
assert.match(appSource, /const copied = await copyTextToClipboard\(fullURL\);/, 'Webhook copy should use the fallback-aware helper');
assert.match(appSource, /if \(copied\) \{[\s\S]*Webhook 地址已复制/, 'Webhook copy should show success when either copy path works');
assert.match(appSource, /复制失败，请手动复制路由/, 'Webhook copy should only ask for manual copy after all copy paths fail');
