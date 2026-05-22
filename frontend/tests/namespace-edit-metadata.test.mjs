import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const apiSource = readFileSync(resolve(__dirname, '../src/api.ts'), 'utf8');
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');

assert.match(
  apiSource,
  /export interface UpdateNamespaceRequest\s*\{[\s\S]*display_name:\s*string;[\s\S]*description:\s*string;[\s\S]*\}/,
  'API layer should define a metadata-only namespace update payload',
);
assert.doesNotMatch(
  apiSource.match(/export interface UpdateNamespaceRequest\s*\{[\s\S]*?\}/)?.[0] ?? '',
  /key:/,
  'Namespace metadata update payload should not include key',
);
assert.match(
  apiSource,
  /export async function updateNamespace\(namespaceKey:\s*string,\s*payload:\s*UpdateNamespaceRequest\):\s*Promise<ApiNamespace>/,
  'API layer should expose updateNamespace',
);
assert.match(
  apiSource,
  /\/api\/v1\/namespaces\/\$\{encodeURIComponent\(namespaceKey\)\}/,
  'Namespace metadata update should target the namespace resource',
);
assert.match(apiSource, /method:\s*'PUT'/, 'Namespace metadata update should use PUT');

assert.match(
  appSource,
  /updateNamespace,[\s\S]*updateNamespaceEnabled/,
  'App should import updateNamespace from the API layer',
);
assert.match(appSource, /editingNamespaceKey/, 'App should track whether the namespace modal is editing an existing namespace');
const openEditNamespaceBlock = appSource.match(/const openEditNamespace = useCallback\(\(row: NamespaceRow\) => \{[\s\S]*?\}, \[\]\);/)?.[0] ?? '';
assert.match(openEditNamespaceBlock, /displayName:\s*row\.displayName,[\s\S]*key:\s*row\.key,[\s\S]*description:\s*row\.description,[\s\S]*setEditingNamespaceKey\(row\.key\)/, 'Editing should preload the selected row metadata');
assert.doesNotMatch(openEditNamespaceBlock, /setSelectedNamespaceKey\(null\)/, 'Opening the edit modal from namespace detail should keep the current detail page selected');
assert.match(
  appSource,
  /namespaceHeader \? \(\s*<button[\s\S]*className="namespace-detail-title-button"[\s\S]*aria-label=\{`编辑 \$\{namespaceHeader\.displayName\}`\}[\s\S]*onClick=\{\(\) => openEditNamespace\(namespaceHeader\)\}[\s\S]*<Title heading=\{4\} style=\{\{ margin: 0 \}\}>\s*\{headerTitle\}\s*<\/Title>[\s\S]*<\/button>\s*\) : \(/,
  'Namespace detail title should be clickable and open the metadata editor',
);
assert.match(appSource, /await updateNamespace\(editingNamespaceKey,\s*\{[\s\S]*display_name:[\s\S]*description:[\s\S]*\}\)/, 'Editing should save only display name and description');
assert.doesNotMatch(
  appSource.match(/await updateNamespace\(editingNamespaceKey,[\s\S]*?\}\)/)?.[0] ?? '',
  /key:/,
  'Editing should not send key in the update payload',
);
assert.match(appSource, /title=\{editingNamespaceKey\s*\?\s*'编辑 Namespace'\s*:\s*'新建 Namespace'\}/, 'Namespace modal title should switch to edit mode');
assert.match(appSource, /okText=\{editingNamespaceKey\s*\?\s*'保存'\s*:\s*'创建'\}/, 'Namespace modal primary action should switch to save in edit mode');
assert.match(appSource, /disabled=\{Boolean\(editingNamespaceKey\)\}/, 'Key input should be disabled while editing an existing namespace');

const css = readFileSync(resolve(__dirname, '../src/styles.css'), 'utf8');
assert.match(css, /\.namespace-detail-title-button\s*\{[^}]*cursor:\s*pointer;/, 'Clickable detail title should show pointer affordance');
assert.match(css, /\.namespace-detail-title-button:focus-visible\s*\{[^}]*outline:\s*2px\s+solid\s+#0064fa;/, 'Clickable detail title should keep keyboard focus visible');
