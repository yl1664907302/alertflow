import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const apiSource = readFileSync(resolve(__dirname, '../src/api.ts'), 'utf8');
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');
const css = readFileSync(resolve(__dirname, '../src/styles.css'), 'utf8');

assert.match(apiSource, /event_build_rule_id\?:\s*string;/, 'Namespace message API should expose matched rule id');
assert.match(apiSource, /event_build_rule_name\?:\s*string;/, 'Namespace message API should expose matched rule name');
assert.match(apiSource, /export type EventDedupStatus = 'first' \| 'duplicate' \| 'resolved';/, 'API should define event mark status values');
assert.match(apiSource, /dedup_status\?:\s*EventDedupStatus;/, 'Namespace message API should expose event mark status');
assert.match(apiSource, /duplicate_count\?:\s*number;/, 'Namespace message API should expose duplicate count');

assert.match(appSource, /eventBuildRuleId\?:\s*string;/, 'Namespace message rows should retain matched rule id');
assert.match(appSource, /eventBuildRuleName\?:\s*string;/, 'Namespace message rows should retain matched rule name');
assert.match(appSource, /dedupStatus\?:\s*EventDedupStatus;/, 'Namespace message rows should retain event mark status');
assert.match(appSource, /duplicateCount:\s*number;/, 'Namespace message rows should retain duplicate count');
assert.match(appSource, /eventBuildRuleId:\s*item\.event_build_rule_id/, 'API message mapping should copy matched rule id');
assert.match(appSource, /eventBuildRuleName:\s*item\.event_build_rule_name/, 'API message mapping should copy matched rule name');
assert.match(appSource, /dedupStatus:\s*item\.dedup_status/, 'API message mapping should copy event mark status');
assert.match(appSource, /duplicateCount:\s*item\.duplicate_count \?\? 0/, 'API message mapping should copy duplicate count');

assert.match(appSource, /title:\s*'命中规则'[\s\S]*dataIndex:\s*'eventBuildRuleName'/, 'Recent messages should show the matched event rule column');
assert.match(appSource, /renderMessageRule\(row\)/, 'Matched rule column should use a dedicated renderer');
assert.match(appSource, /title:\s*'标记'[\s\S]*dataIndex:\s*'dedupStatus'/, 'Recent messages should show the event mark column');
assert.match(appSource, /renderEventMark\(row\.dedupStatus,\s*row\.duplicateCount\)/, 'Event mark column should use a dedicated renderer');
assert.match(appSource, /function renderEventMark\(status\?:\s*EventDedupStatus,\s*duplicateCount = 0\)/, 'Event mark renderer should exist');
assert.match(appSource, /首次/, 'Event mark renderer should display first events');
assert.match(appSource, /重复/, 'Event mark renderer should display duplicate events');
assert.match(appSource, /恢复/, 'Event mark renderer should display resolved events');
assert.match(appSource, /function renderMessageRule\(row:\s*NamespaceMessageRow\)/, 'Matched rule renderer should exist');
assert.match(appSource, /className="message-rule-cell"/, 'Matched rule renderer should use a stable class');
assert.match(appSource, /renderParseStatus\(row\)/, 'Parse status column should render status with diagnostics');
assert.match(appSource, /function renderParseStatus\(row:\s*NamespaceMessageRow\)/, 'Parse status renderer should exist');
assert.match(appSource, /className="message-parse-cell"/, 'Parse diagnostics should have a stable container class');
assert.match(appSource, /row\.parseStatus === 'failed' && row\.errorMessage/, 'Failed messages should show their diagnostic error');
assert.match(appSource, /ellipsis=\{\{ showTooltip:\s*true \}\}/, 'Diagnostic text should be truncated with a tooltip');

assert.match(css, /\.message-rule-cell\s*\{[\s\S]*min-width:\s*0;/, 'Matched rule cell should allow ellipsis');
assert.match(css, /\.message-parse-cell\s*\{[\s\S]*flex-direction:\s*column;/, 'Parse diagnostics should stack status and error text');
assert.match(css, /\.message-parse-error\s*\{[\s\S]*max-width:\s*160px;/, 'Parse error text should not expand the table');
