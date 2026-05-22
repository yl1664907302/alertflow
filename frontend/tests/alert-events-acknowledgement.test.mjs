import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const appSource = readFileSync(new URL('../src/App.tsx', import.meta.url), 'utf8');
const apiSource = readFileSync(new URL('../src/api.ts', import.meta.url), 'utf8');

assert.match(apiSource, /acknowledgeAlertEvent/, 'API should expose acknowledgeAlertEvent');
assert.match(apiSource, /unacknowledgeAlertEvent/, 'API should expose unacknowledgeAlertEvent');
assert.match(apiSource, /acknowledged_by_name/, 'alert event response should include acknowledged_by_name');

assert.match(appSource, /title:\s*'认领'/, 'Alert events table should show acknowledgement state');
assert.match(appSource, /认领事件/, 'Detail drawer should include an acknowledge action');
assert.match(appSource, /取消认领/, 'Detail drawer should include an unacknowledge action');
assert.match(appSource, /acknowledgedByName/, 'Alert event row should keep acknowledged person');
