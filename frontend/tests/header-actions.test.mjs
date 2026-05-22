import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');
const css = readFileSync(resolve(__dirname, '../src/styles.css'), 'utf8');

assert.doesNotMatch(appSource, /import Avatar from '@douyinfe\/semi-ui\/lib\/es\/avatar';/, 'Header should not import the removed user avatar');
assert.doesNotMatch(appSource, /IconBellStroked/, 'Header should not import the removed notification icon');

const topActionsStart = appSource.indexOf('<Space className="top-actions"');
const topActionsEnd = appSource.indexOf('</Space>', topActionsStart);
assert.notEqual(topActionsStart, -1, 'Top actions block should exist');
assert.notEqual(topActionsEnd, -1, 'Top actions block should be bounded');
const topActions = appSource.slice(topActionsStart, topActionsEnd);

assert.match(topActions, /className="namespace-return-button"/, 'Namespace detail header should show a return button in the old close-button position');
assert.match(topActions, />\s*返回\s*</, 'Namespace detail header return button should use a short label');
assert.doesNotMatch(topActions, /namespace-power-button|>\s*关闭\s*<|>\s*启动\s*</, 'Namespace detail header should not render the namespace power button');
assert.doesNotMatch(topActions, /top-notification-badge|aria-label="通知"/, 'Top-right menu should not include the removed notification action');
assert.doesNotMatch(topActions, /top-user-avatar|aria-label="用户头像"|<Avatar/, 'Top-right menu should not include the removed user avatar');
assert.match(
  appSource,
  /const activateNavKey = useCallback\(\(itemKey: unknown\) => \{[\s\S]*setActiveNavKey\(nextKey\);\s*setSelectedNamespaceKey\(null\);[\s\S]*\}, \[\]\);/,
  'Clicking a top nav item should leave namespace detail and return to the selected nav list',
);
assert.doesNotMatch(
  appSource,
  /if \(nextKey !== 'namespaces'\)\s*\{\s*setSelectedNamespaceKey\(null\);\s*\}/,
  'Namespace nav click should also clear the selected namespace detail',
);

const topActionsRule = css.match(/\.top-actions\s*\{(?<body>[^}]+)\}/)?.groups?.body;
const topHeaderRule = css.match(/\.top-header\s*\{(?<body>[^}]+)\}/)?.groups?.body;

assert.ok(topHeaderRule, 'Top header CSS rule should exist');
assert.ok(topActionsRule, 'Top actions CSS rule should exist');
assert.match(topHeaderRule, /border-bottom:\s*1px\s+solid\s+#eef1f4;/, 'Top menu should have a subtle bottom boundary line');
assert.match(topActionsRule, /display:\s*flex;/, 'Top actions should align namespace controls on the nav row');
assert.match(topActionsRule, /align-items:\s*center;/, 'Top actions should vertically center utilities');
assert.doesNotMatch(css, /\.top-notification-badge|\.top-utility-button|\.top-user-avatar/, 'Removed notification and user avatar styles should not remain');
