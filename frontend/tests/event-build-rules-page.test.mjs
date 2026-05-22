import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const apiSource = readFileSync(resolve(__dirname, '../src/api.ts'), 'utf8');
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');
const routeSource = readFileSync(resolve(__dirname, '../src/routeState.ts'), 'utf8');
const css = readFileSync(resolve(__dirname, '../src/styles.css'), 'utf8');

assert.match(apiSource, /export interface FieldRule/, 'API should expose structured field generation rules');
assert.match(apiSource, /type:\s*'path' \| 'const' \| 'system';/, 'field rules should support path, const, and system sources');
assert.match(apiSource, /value\?:\s*string;/, 'field rules should persist the selected system field in value');
assert.match(apiSource, /export interface EventBuildRule/, 'API should expose event build rules');
assert.match(apiSource, /event_build_rules:\s*EventBuildRule\[];/, 'namespace API response should include event build rules');
assert.match(apiSource, /event_build_rules\?:\s*EventBuildRule\[];/, 'mapping update API should save event build rules');
assert.match(apiSource, /checkNamespaceMapping/, 'API should expose a mapping check endpoint');
assert.match(apiSource, /\/api\/v1\/namespaces\/\$\{encodeURIComponent\(namespaceKey\)\}\/mapping\/check/, 'mapping check should target the namespace mapping check endpoint');
assert.match(apiSource, /system:\s*boolean;/, 'standard fields should expose the system attribute');

assert.match(routeSource, /namespacePage:\s*NamespacePage;/, 'route state should track namespace detail vs mapping page');
assert.match(routeSource, /segments\[2\] === 'mapping' \? 'mapping' : 'detail'/, 'route parser should recognize the mapping subpage');
assert.match(routeSource, /#\/namespaces\/\$\{encodeURIComponent\(routeState\.selectedNamespaceKey\)\}\/mapping/, 'route builder should create a mapping page hash');

assert.match(appSource, /function NamespaceMappingPage/, 'field mapping form should move into a standalone page component');
assert.doesNotMatch(appSource, /title="编辑字段映射"[\s\S]*<Modal/, 'field mapping editor should no longer be a modal');
assert.match(appSource, /事件规则/, 'mapping page should name the new event build rule concept');
assert.match(appSource, /mapping-rule-list/, 'mapping page should render the rule list');
assert.match(appSource, /mapping-rule-status/, 'mapping page should render mapping status');
assert.match(appSource, /const deleteRule = useCallback/, 'mapping page should expose a rule delete handler');
assert.match(appSource, /const confirmDeleteRule = useCallback/, 'rule deletion should require a second confirmation');
assert.match(appSource, /至少保留一条规则/, 'rule deletion should keep one editable rule');
assert.match(appSource, /onContextMenu=\{\(event\) => openRuleContextMenu\(event,\s*rule\)\}/, 'rule deletion should be available from a right-click context menu');
assert.match(appSource, /mapping-rule-context-menu/, 'right-click delete action should render in a custom context menu');
assert.match(appSource, /删除后需要点击保存才会生效/, 'delete confirmation should explain that deletion is saved with the mapping draft');
assert.doesNotMatch(appSource, /aria-label=\{`删除规则 \$\{rule\.name\}`\}/, 'rule delete action should not render as an always-visible icon button');
assert.match(appSource, /启用规则/, 'mapping page should expose enabling a rule');
assert.match(appSource, /规则无效，无法启用/, 'invalid rules should be blocked in the UI with automatic-status wording');
assert.doesNotMatch(appSource, /规则失效|失效规则|>失效</, 'invalid rule wording should use 无效 instead of 失效');
assert.match(appSource, /来源类型/, 'field rows should expose the source type selector');
assert.match(appSource, /固定值/, 'field rows should support fixed values');
assert.match(appSource, /JSONPath/, 'field rows should keep JSONPath mapping');
assert.match(appSource, /系统注入/, 'field rows should show system injected fields');
assert.match(appSource, /const systemFields = useMemo/, 'mapping page should derive system-tagged fields');
assert.match(appSource, /standardFields\.filter\(\(field\) => field\.system\)/, 'system injection should only use system-tagged fields');
assert.match(appSource, /请选择系统字段/, 'system injected fields should render a selectable system field control');
assert.match(appSource, /resolveSystemFieldKey/, 'system field selector should discard stale fixed values when switching to system injection');
assert.match(appSource, /systemFields\.some\(\(field\) => field\.key === currentValue\)/, 'system field selector should only preserve values that are real system field keys');
assert.match(appSource, /optionList=\{systemFieldOptions\}/, 'system field selector should use optionList so the selected value stays compact');
assert.match(appSource, /dropdownClassName="mapping-system-select-dropdown"/, 'system field selector dropdown should have scoped styling');
assert.doesNotMatch(appSource, /renderOptionItem=\{\(option\) => renderSystemFieldOption/, 'system field selector should use normal Select options to avoid squeezed multi-column rows');
assert.doesNotMatch(appSource, /dropdownMatchSelectWidth=\{false\}/, 'system field selector dropdown should keep the same width as the trigger');
assert.doesNotMatch(appSource, /dropdownStyle=\{\{\s*width:/, 'system field selector dropdown should not use a custom width');
assert.match(appSource, /renderSelectedItem=\{renderSelectedSystemField\}/, 'system field selector should render a compact selected value');
assert.match(appSource, /className="mapping-system-value"/, 'system injected fields should render a stable read-only value block');
assert.match(appSource, /由 AlertFlow 根据接入上下文自动注入/, 'system injected fields should explain where the value comes from');
assert.match(appSource, /buildExactFieldPathIndex/, 'mapping page should build exact field-name JSONPath matches for one-click mapping');
assert.match(appSource, /autoMapSelectedRule/, 'mapping page should expose a one-click mapping action');
assert.match(appSource, /一键映射/, 'field mapping section should render the one-click mapping button');
assert.match(appSource, /className="mapping-field-section"/, 'field mapping should render as an inline section instead of a nested card');
assert.match(appSource, /className="mapping-field-section__header"/, 'field mapping section should keep a lightweight header');
assert.doesNotMatch(appSource, /<Card\s+title="标准字库字段映射"/, 'field mapping should not use a second nested Card');
assert.doesNotMatch(appSource, /draft|草稿/, 'event build rules should no longer expose a draft status');
assert.match(appSource, /currentRule\?\.type === 'system' \|\| currentRule\?\.type === 'const'/, 'one-click mapping should not overwrite system injected or fixed value fields');
assert.match(appSource, /fieldPathIndex\.get\(field\.key\)/, 'one-click mapping should match latest message fields by standard field key');
assert.match(appSource, /const nextRule: EventBuildRule = \{\s*\.\.\.selectedRule,/, 'new rules should copy the current rule configuration instead of starting empty');
assert.match(appSource, /rules:\s*\{ \.\.\.\(selectedRule\.rules \?\? \{\}\) \}/, 'new rules should copy current field mappings so they can be enabled when valid');
assert.match(appSource, /enabled:\s*false,[\s\S]*nextRule\.status = getRuleConfiguredStatus\(nextRule\)/, 'new copied rules should start disabled while keeping automatic valid or invalid status');
assert.doesNotMatch(appSource, /const \[arrayPathSaving, setArrayPathSaving\] = useState\(false\);/, 'array field should not have a second save loading state');
assert.doesNotMatch(appSource, /selectedMessageSampleIndex|setSelectedMessageSampleIndex/, 'latest message panel should not keep array item sample switching state');
assert.match(appSource, /const latestMessage = messages\[0\] \?\? null;/, 'latest message panel should use the newest recent message without rendering a message selector');
assert.doesNotMatch(appSource, /saveArrayPath/, 'array field should not expose an independent save action');
assert.doesNotMatch(appSource, /aria-label="保存数组字段"/, 'array field should not render a second save button');
assert.doesNotMatch(appSource, /检查状态/, 'mapping page should not render a manual status check button');
assert.doesNotMatch(appSource, /mappingChecking/, 'mapping page should not keep state for a removed manual status check action');
assert.doesNotMatch(appSource, /const checkRules = useCallback/, 'mapping page should not keep a removed manual status check handler');
assert.match(appSource, /if \(selectedRuleHasInvalidPathMappings\) \{\s*Toast\.error\(\{ content: '无效规则保存失败，请先修正数组字段或字段映射'[\s\S]*?return;\s*\}\s*setMappingSaving\(true\);/, 'saving an invalid selected rule should fail with an explicit toast before submitting');
assert.match(appSource, /saveRules[\s\S]*await loadMessages\(\);/, 'the single top-right save should refresh latest messages after backend update');
assert.doesNotMatch(appSource, /buildLatestMessageSamples|latestMessageSamples|selectedMessageSample|latestMessagePreviewRaw/, 'latest message panel should not derive previews from the array field');
assert.match(appSource, /JSON\.stringify\(latestMessage\?\.raw,\s*null,\s*2\)/, 'latest message preview should always render the full raw payload');
assert.doesNotMatch(appSource, /latestMessage\.receivedAt/, 'latest message panel should not render the latest message timestamp');
assert.doesNotMatch(appSource, /latestMessage\.errorMessage/, 'latest message panel should not render latest message parse errors');
assert.doesNotMatch(appSource, /消息 \$\{index \+ 1\}/, 'latest message panel should not render a recent-message selector');
assert.match(appSource, /isFieldRulePathInvalid\(fieldRule,\s*mappingValidationSuggestions,\s*selectedRule\?\.array_path \?\? ''\)/, 'field mappings should detect paths that are no longer valid in the selected array context');
assert.match(appSource, /const ruleHasInvalidPathMappings = useCallback\(\(rule: EventBuildRule\)/, 'mapping page should validate invalid path mappings for every rule, not just the selected rule');
assert.doesNotMatch(appSource, /rule\.id === selectedRule\.id && selectedRuleHasInvalidPathMappings/, 'rule list should not show stale valid/enabled state for non-selected invalid rules');
assert.match(appSource, /!arrayPath\.trim\(\)/, 'field mappings should become invalid when the array field is empty');
assert.match(appSource, /selectedRuleHasInvalidPathMappings/, 'current rule status should reflect invalid path mappings');
assert.match(appSource, /mappingValidationSuggestions/, 'invalid checks should use validation suggestions separately from autocomplete suggestions');
assert.doesNotMatch(appSource, /updateSelectedRule\(\(rule\) => \(\{ \.\.\.rule, enabled: false \}\)\)/, 'invalid selected rules should not mutate the enabled draft state before saving');
assert.doesNotMatch(appSource, /status:\s*rule\.status === 'invalid' \? 'invalid' : 'draft'/, 'editing a mapping should not restore a removed draft status');
assert.match(appSource, /function getRuleConfiguredStatus/, 'selected rule status should be able to recompute from current field configuration without sticky invalid state');
assert.match(appSource, /const selectedStatus = selectedRuleHasInvalidPathMappings \? 'invalid' : getRuleConfiguredStatus\(selectedRule\);/, 'selected rule display should recover from stale invalid status when current paths are valid');
assert.match(appSource, /selectedRuleHasInvalidPathMappings \|\| getRuleConfiguredStatus\(selectedRule\) !== 'valid'/, 'enable action should use current rule configuration instead of sticky invalid status');
assert.match(appSource, /selectedRuleIsInvalid \? '无法启用' : selectedRule\.enabled \? '关闭规则' : '启用规则'/, 'selected rule action should avoid repeating the automatic invalid status');
assert.match(appSource, /enabled:\s*selectedRule\.enabled \? false : rule\.id === selectedRule\.id/, 'enabling a rule should disable every other rule');
assert.doesNotMatch(appSource, /enabled:\s*rule\.id === selectedRule\.id \? !selectedRule\.enabled : rule\.enabled/, 'selected rule action should not allow multiple enabled rules in the editor draft');
assert.match(appSource, /已有启用规则无法启用/, 'saving multiple enabled rules should show the explicit enabled-rule conflict message');
assert.doesNotMatch(appSource, /status:\s*'draft'/, 'rule edits should not write a removed draft status');
assert.match(appSource, /normalizeRuleBeforeSaveWithPathStatus/, 'saving should persist invalid status when JSONPath mappings no longer match the selected array field');
assert.match(appSource, /normalizeRuleBeforeSaveWithPathStatus\(rule,\s*ruleHasInvalidPathMappings\(rule\)\)/, 'saving should recompute invalid path status for every rule');
assert.match(appSource, /hasInvalidPathMappings \? 'invalid' : getRuleConfiguredStatus\(rule\)/, 'rule list should show every invalid rule as invalid even when it is not selected');
assert.match(appSource, /rule\.enabled && status !== 'invalid'/, 'rule list should hide enabled state for invalid rules');
assert.match(appSource, /mapping-field-rule-row--invalid/, 'invalid field mappings should have a visible row state');
assert.match(appSource, />无效</, 'invalid field mappings should render an invalid tag');
assert.match(appSource, /数组字段为空或当前数组字段下未找到该 JSONPath/, 'invalid field hints should explain the empty array-field case');
assert.doesNotMatch(appSource, /事件样本|组数据/, 'latest message panel should not expose array item sample switching');
assert.match(appSource, /openMappingPage/, 'namespace detail should navigate to the standalone mapping page');
assert.match(appSource, /eventBuildRuleCheckIntervalSeconds/, 'settings should include the event build rule auto-check interval');
assert.match(appSource, /事件规则检查间隔/, 'settings page should label the auto-check interval');
assert.match(appSource, /const syncedMappingNamespaceKeyRef = useRef\(props\.namespace\.key\);/, 'mapping page should track the namespace key used to initialize the local editor draft');
assert.match(
  appSource,
  /if \(syncedMappingNamespaceKeyRef\.current === props\.namespace\.key\) \{\s*return;\s*\}/,
  'mapping page should not reset the local editor draft when the same namespace is refreshed',
);
assert.match(
  appSource,
  /}, \[props\.namespace\.key\]\);/,
  'mapping page draft reset should be scoped to namespace key changes instead of the whole namespace object',
);
assert.match(
  appSource,
  /function applyNamespaceUpdateToMappingDraft[\s\S]*props\.onNamespaceUpdated\(item\);[\s\S]*setRulesDraft\(nextRules\);/,
  'explicit save/check responses should still refresh the local mapping draft from the backend result',
);

assert.match(css, /\.namespace-mapping-page\s*\{/, 'mapping page should have scoped page styles');
assert.match(css, /grid-template-columns:\s*240px minmax\(0,\s*1fr\);/, 'mapping page rule list column should stay compact');
assert.match(css, /\.mapping-rule-list\s*\{/, 'rule list should have dedicated styles');
assert.match(css, /\.mapping-rule-list-card\s*\{[\s\S]*min-width:\s*0;/, 'rule list card should not overflow into the editor card');
assert.match(css, /\.mapping-rule-list__item\s*\{[\s\S]*overflow:\s*hidden;/, 'rule list items should clip long labels inside the card');
assert.match(css, /\.mapping-rule-list__item\s*\{[\s\S]*box-sizing:\s*border-box;/, 'rule list items should include padding and border in their 100% width');
assert.match(css, /\.mapping-rule-list__select\s*\{/, 'rule list should keep selection and delete as separate controls');
assert.match(css, /\.mapping-rule-context-menu\s*\{/, 'rule context menu should have dedicated fixed-position styles');
assert.doesNotMatch(css, /\.mapping-rule-list__delete\s*\{/, 'rule delete button styles should be removed with the always-visible delete icon');
assert.match(css, /\.mapping-field-section\s*\{/, 'field mapping section should have a lightweight uncarded wrapper');
assert.match(css, /\.mapping-field-section__header\s*\{[\s\S]*border-bottom:\s*1px solid #eef1f4;/, 'field mapping section header should separate controls without a nested card border');
assert.match(css, /\.mapping-field-rule-row\s*\{/, 'field rule rows should have dedicated styles');
assert.match(css, /\.mapping-field-rule-row--invalid\s*\{[\s\S]*background:\s*#fff7f7;/, 'invalid field mapping rows should use a visible warning background');
assert.match(css, /\.mapping-field-invalid-hint\s*\{/, 'invalid path hints should have dedicated styles');
assert.match(css, /\.latest-message-sample-switch\s*\{/, 'latest message sample switch should have dedicated styles');
assert.match(css, /\.mapping-system-value\s*\{/, 'system injected read-only value should have stable styling');
assert.match(css, /\.mapping-system-select\s*\{[\s\S]*width:\s*100%;/, 'system injected selector should fit the same one-line value column as other sources');
assert.match(css, /\.mapping-system-select-dropdown\s+\.semi-select-option/, 'system field dropdown options should have scoped compact styles');
assert.match(css, /\.mapping-system-select-dropdown\s+\.semi-select-option\s*\{[\s\S]*min-height:\s*32px;/, 'system field dropdown options should match the trigger height rhythm');
assert.doesNotMatch(css, /\.system-field-option__key/, 'system field dropdown should not render a separate key column');
assert.doesNotMatch(css, /\.mapping-array-field-control/, 'array field should not need a wrapper for a second save action');
assert.doesNotMatch(css, /\.mapping-array-save-button/, 'array field should not style a removed second save action');
assert.doesNotMatch(
  css,
  /@media \(max-width:\s*1240px\)\s*\{[\s\S]*\.mapping-field-rule-row,[\s\S]*\.mapping-field-rule-controls,[\s\S]*grid-template-columns:\s*1fr;/,
  'field mapping rows should not collapse at desktop mapping editor widths',
);
assert.match(
  css,
  /@media \(max-width:\s*760px\)\s*\{[\s\S]*\.mapping-field-rule-row,[\s\S]*\.mapping-field-rule-controls[\s\S]*grid-template-columns:\s*1fr;/,
  'field mapping rows should only collapse on narrow mobile widths',
);
assert.match(
  css,
  /@media \(max-width:\s*760px\)\s*\{[\s\S]*\.mapping-field-invalid-hint\s*\{[\s\S]*grid-column:\s*1;/,
  'invalid path hints should not create a second column on mobile',
);
