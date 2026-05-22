import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');

const topActionsStart = appSource.indexOf('<Space className="top-actions">');
const topActionsEnd = appSource.indexOf('</Space>', topActionsStart);
assert.notEqual(topActionsStart, -1, 'Top actions block should exist');
assert.notEqual(topActionsEnd, -1, 'Top actions block should be bounded');

const topActions = appSource.slice(topActionsStart, topActionsEnd);
assert.doesNotMatch(topActions, /IconDelete/, 'Namespace detail top actions should not render a delete icon');
assert.doesNotMatch(topActions, /confirmDeleteNamespace\(namespaceHeader\)/, 'Namespace detail top actions should not trigger namespace deletion');
assert.doesNotMatch(topActions, />\s*删除\s*</, 'Namespace detail top actions should not render a delete button label');

const actionMenuStart = appSource.indexOf('function NamespaceActionMenu');
const actionMenuEnd = appSource.indexOf('function namespaceToRow', actionMenuStart);
assert.notEqual(actionMenuStart, -1, 'Namespace list action menu should still exist');
assert.notEqual(actionMenuEnd, -1, 'Namespace list action menu should be bounded');

const actionMenu = appSource.slice(actionMenuStart, actionMenuEnd);
assert.match(actionMenu, /IconDelete[\s\S]*删除/, 'Namespace list menu should still keep delete as a secondary action');
