import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const apiSource = readFileSync(resolve(__dirname, '../src/api.ts'), 'utf8');
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');
const routeSource = readFileSync(resolve(__dirname, '../src/routeState.ts'), 'utf8');
const css = readFileSync(resolve(__dirname, '../src/styles.css'), 'utf8');

assert.match(apiSource, /export interface ApiAlertEvent/, 'API should expose Loki alert event rows');
assert.match(
  apiSource.match(/export interface ApiAlertEvent\s*\{[\s\S]*?\n\}/)?.[0] ?? '',
  /received_at\?:\s*string;/,
  'alert event API should expose Loki log line received_at when present',
);
assert.match(
  apiSource.match(/export interface ApiAlertEvent\s*\{[\s\S]*?\n\}/)?.[0] ?? '',
  /fields:\s*Record<string,\s*string>;/,
  'alert event API should expose simplified Loki fields',
);
assert.match(
  apiSource.match(/export interface ApiAlertEvent\s*\{[\s\S]*?\n\}/)?.[0] ?? '',
  /raw_stored:\s*boolean;/,
  'alert event API should expose whether raw payload was stored',
);
assert.match(
  apiSource.match(/export interface ApiAlertEvent\s*\{[\s\S]*?\n\}/)?.[0] ?? '',
  /dedup_status\?:\s*EventDedupStatus;/,
  'alert event API should expose event mark status',
);
assert.match(
  apiSource.match(/export interface ApiAlertEvent\s*\{[\s\S]*?\n\}/)?.[0] ?? '',
  /duplicate_count\?:\s*number;/,
  'alert event API should expose duplicate count',
);
assert.doesNotMatch(
  apiSource.match(/export interface ApiAlertEvent\s*\{[\s\S]*?\n\}/)?.[0] ?? '',
  /standard_values/,
  'alert event API contract should not expose deprecated standard_values',
);
assert.match(apiSource, /export interface ListAlertEventsParams/, 'API should expose alert event query params');
assert.match(apiSource, /query\?:\s*string;/, 'alert event query params should include custom LokiSQL');
assert.match(apiSource, /export interface ListAlertEventSuggestionsParams/, 'API should expose Loki autocomplete params');
assert.match(apiSource, /export async function listAlertEventSuggestions/, 'API should expose Loki autocomplete function');
assert.match(apiSource, /\/api\/v1\/alert-events\/suggestions\?/, 'autocomplete should call the backend Loki suggestions endpoint');
assert.match(apiSource, /export async function listAlertEvents/, 'API should provide alert event query function');
assert.match(apiSource, /\/api\/v1\/alert-events\?/, 'alert event query should call the backend event endpoint');

assert.match(routeSource, /'alerts'/, 'alert event page should keep the alerts route key');
assert.match(appSource, /title:\s*'告警事件'/, 'alerts page title should become alert events');
assert.match(appSource, /\{\s*itemKey:\s*'alerts',\s*text:\s*'告警事件'\s*\}/, 'nav should show alert events');
assert.match(appSource, /function AlertEventsPage\(/, 'app should render a dedicated alert events page');
assert.match(appSource, /listAlertEvents\(\{[\s\S]*namespace:/, 'alert events page should query Loki-backed events with filters');
assert.match(appSource, /lokiSqlQuery:\s*string;/, 'alert event filters should store custom LokiSQL');
assert.match(appSource, /limit:\s*AlertEventLimit;/, 'alert event filters should store selectable result limit');
assert.match(appSource, /function validateLokiSqlQuery\(/, 'alert events page should validate custom LokiSQL before querying');
assert.match(appSource, /function normalizeLokiSqlQuery\(/, 'alert events page should normalize bare Loki label matchers');
assert.match(appSource, /const LokiSqlAutoComplete = AutoComplete as unknown as ComponentType/, 'alert events page should use Semi AutoComplete for LokiSQL');
assert.match(appSource, /function getLokiSqlCompletionContext\(query: string,\s*cursorIndex = query\.length\): LokiSqlCompletionContext \| null/, 'alert events page should infer nullable LokiSQL completion context at the cursor');
assert.match(appSource, /const before = query\.slice\(0,\s*cursorIndex\);/, 'LokiSQL completion should inspect text before the cursor');
assert.match(appSource, /const after = query\.slice\(cursorIndex\);/, 'LokiSQL completion should inspect text after the cursor');
assert.match(appSource, /const valueTailMatch = after\.match\(\S+/, 'LokiSQL value completion should include the current value tail when replacing in the middle');
assert.match(appSource, /function closeUnclosedLokiSelector\(/, 'LokiSQL helpers should close unfinished stream selectors');
assert.match(appSource, /closeUnclosedLokiSelector\(selector\)/, 'normalization should close unfinished explicit selectors');
assert.doesNotMatch(appSource, /!value \|\| value\.startsWith\('\{'\)/, 'normalization should not return unfinished explicit selectors before closing them');
assert.match(appSource, /value:\s*replaceRange\(query,\s*context\.replaceStart,\s*context\.replaceEnd,\s*`\$\{item\}"`\)/, 'label value completion should keep visible input brace-free');
assert.doesNotMatch(appSource, /shouldCreateSelector/, 'label completion should not add visible braces');
assert.doesNotMatch(appSource, /closeUnclosedLokiSelector\(replaceRange\(query,\s*context\.replaceStart,\s*context\.replaceEnd,\s*`\$\{item\}"`\)\)/, 'label value completion should not add visible braces');
assert.match(appSource, /listAlertEventSuggestions\(/, 'alert events page should query Loki autocomplete suggestions');
assert.match(appSource, /lokiSqlSuggestions/, 'alert events page should store LokiSQL suggestions');
assert.match(appSource, /if \(!context\) \{\s*setLokiSqlSuggestions\(\[\]\);\s*return;\s*\}/, 'LokiSQL autocomplete should not append labels when no valid completion context exists');
assert.match(appSource, /const \[lokiSqlCursorIndex,\s*setLokiSqlCursorIndex\]/, 'alert events page should track the LokiSQL cursor');
assert.match(appSource, /getLokiSqlCompletionContext\(filters\.lokiSqlQuery,\s*lokiSqlCursorIndex\)/, 'LokiSQL suggestions should use the current cursor position');
assert.doesNotMatch(appSource, /onInputCapture=\{syncLokiSqlCursorFromEvent\}/, 'LokiSQL cursor tracking should not capture input before Semi AutoComplete updates its value');
assert.match(appSource, /onKeyUpCapture=\{syncLokiSqlCursorFromEvent\}/, 'LokiSQL input should update cursor position after keyboard edits');
assert.match(appSource, /onMouseUpCapture=\{syncLokiSqlCursorFromEvent\}/, 'LokiSQL input should update cursor position after clicking into the middle');
assert.match(appSource, /onSelectWithObject/, 'LokiSQL autocomplete should apply selected suggestion objects');
assert.match(appSource, /data=\{lokiSqlSuggestions\}/, 'LokiSQL input should render suggestions from Loki');
assert.match(appSource, /placeholder='输入查询条件，如 namespace="test01"'/, 'LokiSQL input should use a short brace-free hint');
assert.doesNotMatch(appSource, /placeholder=.*LogQL/, 'LokiSQL hint should not mix in LogQL wording');
assert.match(appSource, /lokiSqlValidationError/, 'alert events page should track LokiSQL validation error');
assert.match(appSource, /validateLokiSqlQuery\(normalizeLokiSqlQuery\(filters\.lokiSqlQuery\)\)/, 'LokiSQL validation should run against the normalized query');
assert.match(appSource, /disabled=\{Boolean\(lokiSqlValidationError\)\}/, 'invalid LokiSQL should disable query instead of waiting for click validation');
assert.doesNotMatch(appSource, /Toast\.error\(\{ content: lokiSqlValidationError/, 'LokiSQL validation should happen while typing, not after clicking query');
assert.match(appSource, /const hasLokiSqlQuery = filters\.lokiSqlQuery\.trim\(\) !== '';/, 'alert events page should treat LokiSQL as the preferred query mode');
assert.match(appSource, /const normalizedLokiSqlQuery = normalizeLokiSqlQuery\(filters\.lokiSqlQuery\);/, 'alert events page should normalize LokiSQL before querying');
assert.match(appSource, /query:\s*normalizedLokiSqlQuery/, 'alert events page should send the normalized custom LokiSQL query');
assert.doesNotMatch(appSource, /updateFilter\('lokiSqlQuery',\s*normalizedLokiSqlQuery\)/, 'submitting should not rewrite the visible LokiSQL input');
assert.match(appSource, /namespace:\s*hasLokiSqlQuery \? undefined : filters\.namespace/, 'custom LokiSQL should not be combined with namespace filter');
assert.match(appSource, /status:\s*hasLokiSqlQuery \? undefined : filters\.status/, 'custom LokiSQL should not be combined with status filter');
assert.match(appSource, /severity:\s*hasLokiSqlQuery \? undefined : filters\.severity/, 'custom LokiSQL should not be combined with severity filter');
assert.match(appSource, /parse_status:\s*hasLokiSqlQuery \? undefined : filters\.parseStatus/, 'custom LokiSQL should not be combined with parse status filter');
assert.match(appSource, /limit:\s*filters\.limit/, 'alert events page should send the selected result limit');
assert.match(appSource, /defaultAlertEventConditions/, 'alert events page should define resettable multi-condition defaults');
assert.match(appSource, /resetAlertEventConditions/, 'alert events page should provide a multi-condition restore action');
assert.match(appSource, /setFilters\(\(current\) => \(\{ \.\.\.current, \.\.\.defaultAlertEventConditions \}\)\)/, 'restore should preserve LokiSQL and limit');
assert.match(appSource, /if \(filters\.lokiSqlQuery\.trim\(\) !== ''\) \{\s*return;\s*\}/, 'multi-condition auto query should pause while LokiSQL has priority');
assert.match(appSource, /\}, \[filters\.namespace, filters\.status, filters\.severity, filters\.parseStatus, filters\.timeWindow, filters\.limit\]\);/, 'multi-condition and limit changes should auto query');
assert.doesNotMatch(appSource, /useEffect\(\(\) => \{\s*void loadAlertEvents\(\);\s*\}, \[\]\);/, 'alert events page should not require clicking query after condition changes');
assert.match(appSource, /const alertEventColumns = \[/, 'alert events table should have stable columns');
assert.match(appSource, /import SideSheet from '@douyinfe\/semi-ui\/lib\/es\/sideSheet';/, 'alert events detail should use Semi SideSheet');
assert.match(appSource, /const \[selectedAlertEvent,\s*setSelectedAlertEvent\]/, 'alert events page should track the selected event row');
assert.match(appSource, /onRow=\{\(row\) => \(\{[\s\S]*setSelectedAlertEvent\(row\);[\s\S]*\}\)\}/, 'clicking an event row should open the detail drawer');
assert.match(appSource, /<SideSheet[\s\S]*placement="right"[\s\S]*visible=\{Boolean\(selectedAlertEvent\)\}/, 'alert event detail should open in a right side drawer');
assert.match(appSource, /title="原始事件信息"/, 'detail drawer should use a neutral fixed title');
assert.doesNotMatch(appSource, /<Title heading=\{6\}>事件信息<\/Title>/, 'detail drawer should not render a duplicated event summary section');
assert.doesNotMatch(appSource, /renderAlertEventDetailField/, 'detail drawer should not render redundant event info fields');
assert.match(appSource, /<Title heading=\{6\}>事件字段<\/Title>/, 'detail drawer should rename standard values to event fields');
assert.doesNotMatch(appSource, /<Title heading=\{6\}>标准字段<\/Title>/, 'detail drawer should not keep the old standard field label');
assert.match(appSource, /function buildAlertEventDetailFields\(row: AlertEventRow\)/, 'detail drawer should build merged event fields for display');
assert.match(appSource, /function formatAlertEventDetailId\(id\?: string\)/, 'detail drawer should format numeric event ids like Loki stored ids');
assert.match(appSource, /received_at:\s*row\.receivedAt/, 'detail drawer should show received_at at the top level');
assert.match(appSource, /rule_id:\s*row\.eventBuildRuleId \|\| null/, 'detail drawer should keep rule_id visible at the top level');
assert.match(appSource, /rule_name:\s*row\.eventBuildRuleName \|\| null/, 'detail drawer should keep rule_name visible at the top level');
assert.match(appSource, /dedup_status:\s*row\.dedupStatus \|\| null/, 'detail drawer should keep event mark visible at the top level');
assert.match(appSource, /duplicate_count:\s*row\.duplicateCount/, 'detail drawer should keep duplicate count visible at the top level');
assert.match(appSource, /fields:\s*row\.fields/, 'detail drawer should nest rule generated fields under fields');
assert.match(appSource, /const fields = item\.fields \?\? \{\};/, 'alert events should only use the new fields contract');
assert.doesNotMatch(
  appSource.match(/function apiAlertEventToRow\(item: ApiAlertEvent\): AlertEventRow \{[\s\S]*?\n\}/)?.[0] ?? '',
  /standard_values/,
  'alert events page should not reference deprecated standard_values for Loki events',
);
assert.match(appSource, /JSON\.stringify\(buildAlertEventDetailFields\(selectedAlertEvent\),\s*null,\s*2\)/, 'detail drawer should show merged event field values');
assert.match(appSource, /copyAlertEventDetailJSON\('事件字段',\s*buildAlertEventDetailFields\(selectedAlertEvent\)\)/, 'detail drawer should copy event fields JSON');
assert.match(appSource, /复制事件字段/, 'detail drawer should show a copy button for event fields');
assert.match(appSource, /<Title heading=\{6\}>来源数据<\/Title>/, 'detail drawer should rename raw payload to source data');
assert.doesNotMatch(appSource, /<Title heading=\{6\}>原始事件<\/Title>/, 'detail drawer should not keep the old raw event label');
assert.match(appSource, /selectedAlertEvent\.rawStored/, 'detail drawer should only show raw payloads when Loki stored them');
assert.match(appSource, /copyAlertEventDetailJSON\('来源数据',\s*selectedAlertEvent\.raw\)/, 'detail drawer should copy source data JSON');
assert.match(appSource, /复制来源数据/, 'detail drawer should show a copy button for source data');
assert.match(appSource, /成功解析事件未保存来源数据/, 'detail drawer should explain when successful events did not store raw payloads');

for (const title of ['时间', 'Namespace', '名称', '状态', '标记', '等级', '实例', '摘要', '解析']) {
  assert.match(appSource, new RegExp(`title:\\s*'${title}'`), `alert events table should include ${title} column`);
}

for (const label of ['时间范围', 'Namespace', '状态', '等级', '解析', 'LokiSQL']) {
  assert.match(appSource, new RegExp(`<span className="form-label">${label}</span>`), `alert events page should expose ${label} filter`);
}

assert.match(css, /\.alert-events-toolbar\s*\{[\s\S]*grid-template-columns:/, 'alert events filters should use a dense grid toolbar');
assert.match(css, /\.alert-events-lokisql/, 'custom LokiSQL input should have layout styling');
assert.match(css, /\.alert-events-condition-reset/, 'multi-condition restore should sit with the condition controls');
assert.match(css, /\.alert-events-card-actions/, 'result count and limit selector should have card action styling');
assert.match(css, /\.alert-events-table\s+\.semi-table-body/, 'alert events table should define scrollbar behavior');
assert.match(css, /\.alert-events-table\s+\.semi-table-row/, 'event rows should show a clickable affordance');
assert.match(css, /\.alert-event-detail-json/, 'event detail drawer should style JSON payloads');

assert.match(appSource, /查询\s*<\/Button>/, 'alert events primary action should be labeled query');
assert.match(appSource, /还原\s*<\/Button>/, 'alert events filters should expose restore action');
assert.match(appSource, /<Select\.Option value=\{50\}>50 条<\/Select\.Option>/, 'limit selector should include 50 rows');
assert.match(appSource, /<Select\.Option value=\{100\}>100 条<\/Select\.Option>/, 'limit selector should include 100 rows');
assert.match(appSource, /<Select\.Option value=\{200\}>200 条<\/Select\.Option>/, 'limit selector should include 200 rows');
assert.match(appSource, /<Select\.Option value=\{500\}>500 条<\/Select\.Option>/, 'limit selector should include 500 rows');
