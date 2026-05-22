import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');
const css = readFileSync(resolve(__dirname, '../src/styles.css'), 'utf8');
const topActionsStart = appSource.indexOf('<Space className="top-actions">');
const topActionsEnd = appSource.indexOf('</Space>', topActionsStart);
assert.notEqual(topActionsStart, -1, 'Top actions block should exist');
assert.notEqual(topActionsEnd, -1, 'Top actions block should be bounded');
const topActions = appSource.slice(topActionsStart, topActionsEnd);
const appContentRule = css.match(/\.app-content\s*\{(?<body>[^}]+)\}/)?.groups?.body;
assert.ok(appContentRule, 'App content CSS rule should exist');

assert.match(
  appSource,
  /const currentRouteHash = useMemo\(\(\) => buildRouteHash\(\{ activeNavKey,\s*selectedNamespaceKey,\s*namespacePage \}\), \[activeNavKey,\s*namespacePage,\s*selectedNamespaceKey\]\);/,
  'App should still derive the URL hash from the current route state',
);
assert.match(
  appSource,
  /window\.location\.hash !== currentRouteHash[\s\S]*\$\{currentRouteHash\}/,
  'URL synchronization should keep using the current route hash',
);
assert.doesNotMatch(appSource, /interface RouteInfoItem/, 'Visible route breadcrumb data should be removed');
assert.doesNotMatch(appSource, /routeInfoItems/, 'Visible route breadcrumb state should not be rendered');
assert.doesNotMatch(appSource, /page-route-info/, 'Visible route breadcrumb markup should be removed');
assert.doesNotMatch(appSource, /IconChevronRight/, 'Route breadcrumb arrow icon should not be imported');
assert.match(
  appSource,
  /className="namespace-return-button"[\s\S]*icon=\{<IconArrowLeft \/>\}[\s\S]*onClick=\{\(\) => setSelectedNamespaceKey\(null\)\}[\s\S]*>\s*返回\s*<\/Button>/,
  'Namespace pages should replace the old top-right close action with a return button',
);
assert.match(
  appSource,
  /<div className="content-heading__row">[\s\S]*<div className="content-heading__title">[\s\S]*<div className="content-heading__actions">[\s\S]*className=\{`namespace-power-button/,
  'Namespace power button should move down into the content heading row',
);
assert.doesNotMatch(
  topActions,
  /className=\{`namespace-power-button/,
  'Top-right actions should no longer render the namespace power button',
);

assert.doesNotMatch(css, /\.page-route-info/, 'Removed route breadcrumb styles should not remain');
assert.match(appContentRule, /padding:\s*28px\s+28px\s+36px;/, 'Desktop content should stretch to align with the top header actions');
assert.match(css, /\.content-heading__row\s*\{[\s\S]*display:\s*flex;[\s\S]*justify-content:\s*space-between;/, 'Content heading row should align title and moved power button');
assert.match(css, /\.content-heading\s*\{[\s\S]*width:\s*100%;/, 'Content heading should span the page content width');
assert.match(css, /\.content-heading__row\s*\{[\s\S]*width:\s*100%;/, 'Content heading row should stretch so the moved power button reaches the right edge');
assert.match(css, /\.content-heading__title\s*\{[\s\S]*flex:\s*1;/, 'Content heading title should take remaining space before the action area');
assert.match(css, /\.content-heading__actions\s*\{[\s\S]*margin-left:\s*auto;/, 'Moved power button should align to the right even when the title is short');
assert.match(css, /\.content-heading__actions\s*\{[\s\S]*justify-content:\s*flex-end;/, 'Moved power button should sit on the right side below the top header');
assert.match(css, /\.namespace-return-button\.semi-button\s*\{[\s\S]*min-width:\s*86px;/, 'Top-right return button should keep the old action position stable');
