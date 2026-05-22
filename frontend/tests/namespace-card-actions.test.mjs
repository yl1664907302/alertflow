import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');
const css = readFileSync(resolve(__dirname, '../src/styles.css'), 'utf8');

assert.match(
  appSource,
  /import Dropdown from '@douyinfe\/semi-ui\/lib\/es\/dropdown';/,
  'Namespace card overflow actions should use Semi Dropdown',
);
assert.match(appSource, /IconMore/, 'Namespace card overflow actions should use a more icon trigger');
assert.match(appSource, /IconMore rotate=\{90\}/, 'The more icon should be rotated into a vertical ellipsis');
assert.match(appSource, /function NamespaceActionMenu/, 'Namespace card actions should live in a reusable component');

const actionComponentStart = appSource.indexOf('function NamespaceActionMenu');
const actionComponentEnd = appSource.indexOf('function namespaceToRow', actionComponentStart);
assert.notEqual(actionComponentStart, -1, 'NamespaceActionMenu component should exist');
assert.notEqual(actionComponentEnd, -1, 'NamespaceActionMenu should be defined before namespaceToRow');
const actionComponent = appSource.slice(actionComponentStart, actionComponentEnd);

assert.match(actionComponent, /<Dropdown[\s\S]*trigger="click"[\s\S]*position="bottomRight"/, 'More actions should open on click');
assert.match(actionComponent, /aria-label=\{`\$\{props\.row\.displayName\} 更多操作`\}/, 'More button should be accessible per row');
assert.match(actionComponent, /<Dropdown\.Item[\s\S]*IconCopy[\s\S]*复制[\s\S]*<\/Dropdown\.Item>/, 'Copy should be inside the menu');
assert.match(actionComponent, /<Dropdown\.Item[\s\S]*IconEyeOpened[\s\S]*查看[\s\S]*<\/Dropdown\.Item>/, 'View should be inside the menu');
assert.match(actionComponent, /<Dropdown\.Item[\s\S]*IconEdit[\s\S]*编辑[\s\S]*<\/Dropdown\.Item>/, 'Edit should be inside the menu');
assert.match(actionComponent, /<Dropdown\.Item[\s\S]*IconDelete[\s\S]*删除[\s\S]*<\/Dropdown\.Item>/, 'Delete should be inside the menu');

const listActionsStart = appSource.indexOf('<div className="namespace-list-card__actions">');
const listActionsEnd = appSource.indexOf('</div>\n              </div>\n            </Card>', listActionsStart);
const namespaceCardStart = appSource.indexOf('<Card className="namespace-list-card"');
const namespaceCardEnd = appSource.indexOf('</Card>', namespaceCardStart);
assert.notEqual(listActionsStart, -1, 'Namespace list actions block should exist');
assert.notEqual(listActionsEnd, -1, 'Namespace list actions block should be bounded');
assert.notEqual(namespaceCardStart, -1, 'Namespace list card block should exist');
assert.notEqual(namespaceCardEnd, -1, 'Namespace list card block should be bounded');
const listActions = appSource.slice(listActionsStart, listActionsEnd);
const namespaceCard = appSource.slice(namespaceCardStart, namespaceCardEnd);

assert.match(listActions, /namespace-enabled-switch/, 'Enable status should remain visible on the card');
assert.match(listActions, /<NamespaceActionMenu/, 'Secondary actions should be collapsed into NamespaceActionMenu');
assert.match(listActions, /onEdit=\{openEditNamespace\}/, 'Edit should be wired through the namespace menu');
assert.match(
  namespaceCard,
  /<button[\s\S]*className="namespace-list-card__name"[\s\S]*onClick=\{\(\) => setSelectedNamespaceKey\(row\.key\)\}[\s\S]*>\s*<Text strong>\{row\.displayName\}<\/Text>\s*<\/button>/,
  'Namespace display name should open the detail page directly',
);
assert.doesNotMatch(listActions, /<Button[\s\S]*>\s*复制\s*<\/Button>/, 'Copy should not be a direct card button');
assert.doesNotMatch(listActions, /<Button[\s\S]*>\s*查看\s*<\/Button>/, 'View should not be a direct card button');
assert.doesNotMatch(listActions, /<Button[\s\S]*>\s*编辑\s*<\/Button>/, 'Edit should not be a direct card button');
assert.doesNotMatch(listActions, /<Button[\s\S]*>\s*删除\s*<\/Button>/, 'Delete should not be a direct card button');

const contentRule = css.match(/\.namespace-list-card__content\s*\{(?<body>[^}]+)\}/)?.groups?.body;
const actionsRule = Array.from(css.matchAll(/\.namespace-list-card__actions\s*\{(?<body>[^}]+)\}/g))
  .map((match) => match.groups?.body ?? '')
  .find((body) => /justify-content:/.test(body));

assert.ok(contentRule, 'Namespace list card content CSS rule should exist');
assert.ok(actionsRule, 'Namespace list card actions CSS rule should exist');
assert.match(css, /\.namespace-list-card__name\s*\{[^}]*cursor:\s*pointer;/, 'Clickable namespace name should show pointer affordance');
assert.match(css, /\.namespace-list-card__name:focus-visible\s*\{[^}]*outline:\s*2px\s+solid\s+#0064fa;/, 'Clickable namespace name should keep keyboard focus visible');
assert.match(
  contentRule,
  /grid-template-columns:\s*minmax\(0,\s*1fr\)\s+auto;/,
  'Namespace cards should keep a right-side actions column',
);
assert.match(contentRule, /align-items:\s*start;/, 'Namespace card content should align actions to the top');
assert.match(contentRule, /min-height:\s*76px;/, 'Namespace cards should keep a tighter minimum height');
assert.match(contentRule, /padding:\s*18px\s+20px\s+14px;/, 'Namespace cards should reduce the bottom whitespace');
assert.match(actionsRule, /align-self:\s*start;/, 'Namespace actions should anchor to the top of the card');
assert.match(actionsRule, /justify-content:\s*flex-end;/, 'Namespace actions should stay right-aligned');
assert.match(actionsRule, /margin-top:\s*-8px;/, 'Namespace actions should sit closer to the top edge');
assert.match(actionsRule, /margin-right:\s*-8px;/, 'Namespace actions should sit closer to the right edge');
assert.doesNotMatch(
  css,
  /\.namespace-list-card__content\s*\{[^}]*grid-template-columns:\s*1fr;/,
  'Responsive styles should not move namespace actions onto a lower row',
);
assert.doesNotMatch(
  css,
  /\.namespace-list-card__actions\s*\{[^}]*justify-content:\s*flex-start;/,
  'Responsive styles should not move namespace actions to the left',
);
