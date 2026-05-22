import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const apiSource = readFileSync(resolve(__dirname, '../src/api.ts'), 'utf8');
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');
const mockSource = readFileSync(resolve(__dirname, '../src/mockData.ts'), 'utf8');
const css = readFileSync(resolve(__dirname, '../src/styles.css'), 'utf8');

assert.match(apiSource, /export interface DedupPolicy/, 'API should expose namespace dedup policy');
assert.match(apiSource, /export interface EventBuildRule/, 'API should expose event build rules');
assert.match(apiSource, /window_seconds:\s*number;/, 'Dedup policy should expose window seconds');
assert.match(apiSource, /dedup_policy\?:\s*DedupPolicy;/, 'Namespace API should include dedup policy');
assert.match(apiSource, /key_templates\?:\s*\{[\s\S]*dedup_key\?:\s*string;/, 'Namespace API should expose dedup key template');
assert.match(apiSource, /export interface UpdateNamespaceDedupPolicyRequest/, 'API should expose dedup policy update payload');
assert.match(apiSource, /rule_id\?:\s*string;/, 'Dedup policy update should target an event rule when provided');
assert.match(apiSource, /dedup_key:\s*string;/, 'Dedup policy update should save the dedup key template');
assert.match(apiSource, /export async function updateNamespaceDedupPolicy/, 'API should expose dedup policy update call');
assert.match(apiSource, /\/dedup-policy/, 'Dedup policy update should call the namespace dedup-policy endpoint');

assert.match(mockSource, /dedupPolicy:\s*DedupPolicy;/, 'Namespace rows should retain dedup policy');
assert.match(mockSource, /keyTemplates:\s*ApiNamespace\['key_templates'\];/, 'Namespace rows should retain key templates');

assert.match(appSource, /function DedupPolicyPage\(/, 'Strategy config should render a dedup policy page');
assert.match(appSource, /case 'rules':[\s\S]*<DedupPolicyPage/, 'Rules nav should render dedup policy configuration');
assert.match(appSource, /updateNamespaceDedupPolicy\(/, 'Dedup policy page should save through the backend API');
assert.match(appSource, /getDedupFieldsFromTemplate/, 'Dedup policy page should parse selected fields from the template');
assert.match(appSource, /buildDedupTemplateFromFields/, 'Dedup policy page should build the dedup template from selected fields');
assert.match(appSource, /const \[selectedRuleId,\s*setSelectedRuleId\]/, 'Dedup policy page should bind dedup fields to an event rule');
assert.match(appSource, /const selectedRule = useMemo\(\(\) => \{[\s\S]*selectedNamespace\.eventBuildRules\.find\(\(rule\) => rule\.id === selectedRuleId\) \?\? null;[\s\S]*\}, \[selectedNamespace, selectedRuleId\]\);/, 'Dedup field selection should require an explicit event rule selection');
assert.match(appSource, /getRuleDedupFieldOptions\(selectedRule,\s*props\.standardFields,\s*selectedFields\)/, 'Dedup field options should come from the selected event rule');
assert.match(appSource, /rule_id:\s*selectedRule\.id/, 'Dedup policy save should send the selected event rule id');
assert.match(appSource, /placeholder="先选择事件规则"/, 'Event rule selector should show that rule selection happens before field selection');
assert.match(appSource, /disabled=\{!selectedRule\s*\|\|\s*saving\}/, 'Dedup policy save should be disabled until an event rule is selected');
assert.match(appSource, /请先选择事件规则，再选择重复判断字段/, 'Dedup field panel should tell users to choose a rule before choosing fields');
assert.match(appSource, /事件规则/, 'Dedup policy page should expose event rule selection');
assert.match(appSource, /去重窗口/, 'Dedup policy page should expose the window control');
assert.match(appSource, /重复判断字段/, 'Dedup policy page should expose dedup field selection');
assert.match(appSource, /namespace \+ fingerprint/, 'Dedup policy page should recommend fingerprint for repeated-event judgment');
assert.match(appSource, /保存去重策略/, 'Dedup policy page should expose a save action');

assert.match(css, /\.dedup-policy-layout/, 'Dedup policy page should have stable layout styles');
assert.match(css, /\.dedup-field-list/, 'Dedup field selector should have stable layout styles');
