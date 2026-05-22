import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');
const css = readFileSync(resolve(__dirname, '../src/styles.css'), 'utf8');

assert.match(
  appSource,
  /const mappingPreviewEntries = useMemo\([\s\S]*Object\.entries\(eventBuildRuleMapping\(activeMappingRule\)\)\.slice\(0,\s*8\)/,
  'Namespace detail should derive the first eight path mappings from the active event build rule',
);
assert.match(appSource, /className="mapping-preview-list"/, 'Mapping card should render a preview list');
assert.match(appSource, /className="mapping-preview-row"/, 'Mapping preview should render compact rows');
assert.match(appSource, /className="mapping-preview-key"/, 'Mapping preview should show the mapped field key');
assert.match(appSource, /className="mapping-preview-path"/, 'Mapping preview should show the source path');
assert.match(appSource, /暂无字段映射/, 'Mapping preview should keep an empty state');
assert.match(appSource, /headerExtraContent=\{\s*<Button size="small" icon=\{<IconEdit \/>\} onClick=\{props\.onOpenMappingPage\}>编辑映射<\/Button>\s*\}/, 'Mapping preview header should only show the edit action');
assert.doesNotMatch(appSource, /className="mapping-entry-card"[\s\S]*<Tag>\{props\.namespace\.mappingVersion\}<\/Tag>/, 'Mapping preview header should not show the mapping status/version tag');
assert.doesNotMatch(
  appSource,
  /<Card[\s\S]*className="mapping-entry-card"[\s\S]*bordered\s*\/>/,
  'Mapping card should no longer be an empty self-closing card',
);

const gridRule = css.match(/\.namespace-detail__grid\s*\{(?<body>[^}]+)\}/)?.groups?.body;
const cardRule = css.match(/\.mapping-entry-card\.semi-card\s*\{(?<body>[^}]+)\}/)?.groups?.body;
const bodyRule = css.match(/\.mapping-entry-card\s+\.semi-card-body\s*\{(?<body>[^}]+)\}/)?.groups?.body;
const listRule = css.match(/\.mapping-preview-list\s*\{(?<body>[^}]+)\}/)?.groups?.body;
const rowRule = css.match(/\.mapping-preview-row\s*\{(?<body>[^}]+)\}/)?.groups?.body;

assert.ok(gridRule, 'Namespace detail grid CSS rule should exist');
assert.ok(cardRule, 'Mapping card CSS rule should exist');
assert.ok(bodyRule, 'Mapping card body CSS rule should exist');
assert.ok(listRule, 'Mapping preview list CSS rule should exist');
assert.ok(rowRule, 'Mapping preview row CSS rule should exist');
assert.match(gridRule, /align-items:\s*stretch;/, 'Namespace detail grid should stretch right card to match left card height');
assert.match(cardRule, /height:\s*100%;/, 'Mapping card should fill the grid row height');
assert.doesNotMatch(bodyRule, /display:\s*none;/, 'Mapping card body should be visible');
assert.match(bodyRule, /overflow:\s*hidden;/, 'Mapping preview should stay within the equal-height card');
assert.match(listRule, /overflow:\s*hidden;/, 'Mapping preview list should not exceed the card height');
assert.match(rowRule, /grid-template-columns:\s*minmax\(0,\s*96px\)\s+minmax\(0,\s*1fr\);/, 'Mapping preview rows should keep key/path columns compact');
