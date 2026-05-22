import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const packageJson = readFileSync(resolve(__dirname, '../package.json'), 'utf8');
const apiSource = readFileSync(resolve(__dirname, '../src/api.ts'), 'utf8');
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');
const mainSource = readFileSync(resolve(__dirname, '../src/main.tsx'), 'utf8');
const css = readFileSync(resolve(__dirname, '../src/styles.css'), 'utf8');
const currentAlertsPageSource = appSource.slice(
  appSource.indexOf('function CurrentAlertsPage'),
  appSource.indexOf('function AlertEventsPage'),
);

assert.match(packageJson, /"@visactor\/react-vchart"/, 'frontend should install Semi DV compatible VChart React package');
assert.match(packageJson, /"@visactor\/vchart-semi-theme"/, 'frontend should install the Semi VChart theme package');
assert.match(apiSource, /export interface ApiCurrentAlert/, 'API should expose current alert rows');
assert.match(apiSource, /export interface ApiCurrentAlertSummary/, 'API should expose current alert summary');
assert.match(apiSource, /export interface ListCurrentAlertsParams/, 'API should expose current alert query params');
assert.match(apiSource, /export async function listCurrentAlerts/, 'API should provide current alert query function');
assert.match(apiSource, /\/api\/v1\/current-alerts\?/, 'current alerts should query the backend current-alerts endpoint');
assert.match(apiSource, /export async function listCurrentAlertSummary/, 'API should provide current alert summary query function');
assert.match(apiSource, /\/api\/v1\/current-alerts\/summary/, 'summary should call the backend current-alerts summary endpoint');
assert.match(mainSource, /initVChartSemiTheme\(\)/, 'app should initialize the Semi VChart theme once globally');

assert.match(appSource, /title:\s*'当前告警'/, 'overview page title should become current alerts');
assert.match(appSource, /\{\s*itemKey:\s*'overview',\s*text:\s*'当前告警'\s*\}/, 'nav should show current alerts instead of overview');
assert.match(appSource, /activeNavKey !== 'overview'/, 'current alerts should render its own heading with filters on the right');
assert.match(appSource, /interface CurrentAlertRow/, 'app should define a dedicated current alert row shape');
assert.match(appSource, /const \[currentAlerts,\s*setCurrentAlerts\]/, 'app should store current alerts from the backend');
assert.match(appSource, /const \[currentAlertSummary,\s*setCurrentAlertSummary\]/, 'app should store namespace-level summary independently');
assert.match(appSource, /listCurrentAlerts\(\{[\s\S]*namespace:/, 'current alert page should query current alerts with filters');
assert.doesNotMatch(currentAlertsPageSource, /status:\s*filters\.status/, 'current alert page should not submit hidden status filters');
assert.doesNotMatch(currentAlertsPageSource, /acknowledged:\s*filters\.acknowledged/, 'current alert page should not submit hidden acknowledgement filters');
assert.match(apiSource, /export interface ListCurrentAlertSummaryParams/, 'API should expose current alert summary query params');
assert.match(apiSource, /listCurrentAlertSummary\(params: ListCurrentAlertSummaryParams = \{\}\)/, 'current alert summary API should accept filters');
assert.match(currentAlertsPageSource, /listCurrentAlertSummary\(\{\s*namespace:\s*filters\.namespace,\s*\}\)/, 'current alert summary should follow selected namespace');
assert.match(appSource, /MetricCard title="接收总数" value=\{String\(currentAlertSummary\.total\)\}/, 'summary total should use all namespace messages');
assert.match(appSource, /MetricCard title="解析失败" value=\{String\(currentAlertSummary\.failed\)\}/, 'summary failed count should use all namespace messages');
assert.match(appSource, /MetricCard title="Firing 事件" value=\{String\(currentAlertSummary\.firing\)\}/, 'summary firing count should use all namespace messages');
assert.match(appSource, /import \{ BarChart \} from '@visactor\/react-vchart\/esm\/charts\/BarChart';/, 'current alert page should use Semi DV VChart components');
assert.match(appSource, /<BarChart spec=\{namespaceChartSpec\} height=\{240\} \/>/, 'current alert page should render the namespace chart with VChart');
assert.match(appSource, /function buildCurrentAlertColumns\(/, 'current alerts should use dedicated table columns');
assert.match(appSource, /interface AlertEventsSeed/, 'current alerts should share a structured alert-events navigation seed');
assert.match(appSource, /function buildCurrentAlertEventsSeed\(row: CurrentAlertRow\): AlertEventsSeed/, 'current alerts should build an exact alert-events query seed per row');
assert.match(appSource, /dedup_key="\$\{escapeLokiSqlString\(dedupKey\)\}"/, 'current alert event query should prefer dedup_key');
assert.match(appSource, /fields_fingerprint="\$\{escapeLokiSqlString\(fingerprint\)\}"/, 'current alert event query should fall back to fields.fingerprint');
assert.match(appSource, /onOpenAlertEvents\(buildCurrentAlertEventsSeed\(row\)\)/, 'current alert 查看事件 should pass the row-specific event query seed');
assert.match(appSource, /className="current-alerts-table"/, 'current alerts table should have a stable styling hook');
assert.match(appSource, /setSelectedCurrentAlert\(row\);/, 'clicking a current alert should open detail');
assert.match(appSource, /buildCurrentAlertDetailFields\(selectedCurrentAlert\)/, 'current alert detail should show event fields JSON');

assert.doesNotMatch(appSource, /Table columns=\{alertColumns\} dataSource=\{alerts\}/, 'overview should no longer render mock alert data');
assert.doesNotMatch(appSource, /const activeAlerts = alerts\.filter/, 'overview metrics should not use mock alert data');
assert.doesNotMatch(appSource, /currentAlerts\.filter\(\(item\) => item\.status === 'active'\)/, 'overall metrics should not be derived from limited table data');
assert.doesNotMatch(appSource, /MetricCard title="活跃告警" value=\{String\(currentAlertSummary\.active\)\}/, 'summary should not present current-state-only counts as namespace totals');
assert.doesNotMatch(appSource, /itemKey:\s*'overview',\s*text:\s*'总览'/, 'nav should no longer use the overview label');

assert.match(currentAlertsPageSource, /limit:\s*500/, 'current alert page should load the backend max without exposing a limit control');
assert.match(currentAlertsPageSource, /className="content-heading current-alerts-heading"/, 'current alerts page should own the heading row');
assert.match(currentAlertsPageSource, /className="content-heading__actions current-alerts-heading__actions"/, 'namespace filter should move to the heading right side');
assert.doesNotMatch(currentAlertsPageSource, /className="current-alerts-toolbar"/, 'current alerts namespace filter should not render as a separate card');

for (const label of ['Namespace']) {
  assert.match(currentAlertsPageSource, new RegExp(`<span className="form-label">${label}</span>`), `current alerts should expose ${label} control`);
}
assert.match(currentAlertsPageSource, /<Select\.Option value="">所有 Namespace<\/Select\.Option>/, 'current alerts namespace filter should expose an explicit all namespaces option');

for (const label of ['状态', '认领', '条数']) {
  assert.doesNotMatch(currentAlertsPageSource, new RegExp(`<span className="form-label">${label}</span>`), `current alerts filters should not expose ${label}`);
}

for (const title of ['名称', 'Namespace', '等级', '状态', '标记', '认领', '实例', '最近接收']) {
  assert.match(appSource, new RegExp(`title:\\s*'${title}'`), `current alerts table should include ${title} column`);
}

assert.match(css, /\.current-alerts-page/, 'current alerts page should have a layout hook');
assert.doesNotMatch(css, /\.current-alerts-toolbar\s*\{/, 'current alert filters should not keep the old card toolbar');
assert.match(css, /\.current-alerts-heading__actions/, 'current alert filters should align in the heading actions area');
assert.match(css, /\.current-alerts-namespace-filter/, 'current alert namespace filter should have a compact heading layout hook');
assert.match(css, /\.current-alerts-chart/, 'current alerts namespace chart should have a stable layout hook');
assert.match(css, /\.current-alerts-table\s+\.semi-table-body/, 'current alerts table should define scrollbar behavior');
