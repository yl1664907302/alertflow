import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const apiSource = readFileSync(resolve(__dirname, '../src/api.ts'), 'utf8');
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');
const mockDataSource = readFileSync(resolve(__dirname, '../src/mockData.ts'), 'utf8');

assert.match(apiSource, /received_today\?:\s*number;/, 'Namespace API response should expose today receive count');
assert.match(apiSource, /failed_today\?:\s*number;/, 'Namespace API response should expose today failed count');
assert.match(mockDataSource, /failed:\s*number;/, 'Namespace row model should keep a failed count for status cards');

const namespaceToRowStart = appSource.indexOf('function namespaceToRow');
const namespaceToRowEnd = appSource.indexOf('function buildNamespacePayload', namespaceToRowStart);
assert.notEqual(namespaceToRowStart, -1, 'namespaceToRow should exist');
assert.notEqual(namespaceToRowEnd, -1, 'namespaceToRow should be bounded');
const namespaceToRow = appSource.slice(namespaceToRowStart, namespaceToRowEnd);

assert.match(namespaceToRow, /received:\s*item\.received_today\s*\?\?\s*0,/, 'Namespace rows should use backend today receive count');
assert.match(namespaceToRow, /failed:\s*item\.failed_today\s*\?\?\s*0,/, 'Namespace rows should use backend today failed count');

const detailStart = appSource.indexOf('function NamespaceDetail');
const detailEnd = appSource.indexOf('function NamespaceMappingPage', detailStart);
assert.notEqual(detailStart, -1, 'NamespaceDetail should exist');
assert.notEqual(detailEnd, -1, 'NamespaceDetail should be bounded');
const detailSource = appSource.slice(detailStart, detailEnd);

assert.match(detailSource, /const failedMessages = props\.namespace\.failed;/, 'Detail failed count should come from namespace stats');
assert.match(detailSource, /const receivedCount = props\.namespace\.received;/, 'Detail received count should come from namespace stats');
assert.doesNotMatch(detailSource, /messages\.filter\(\(message\) => message\.parseStatus === 'failed'\)\.length/, 'Detail failed count should not come from recent message page');
assert.doesNotMatch(detailSource, /props\.namespace\.received\s*>\s*0\s*\?\s*props\.namespace\.received\s*:\s*messages\.length/, 'Detail received count should not fall back to recent message page length');
