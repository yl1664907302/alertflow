import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const apiSource = readFileSync(resolve(__dirname, '../src/api.ts'), 'utf8');
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');
const suggestionSource = readFileSync(resolve(__dirname, '../src/jsonPathSuggestions.ts'), 'utf8');

assert.match(apiSource, /array_path:\s*string;/, 'ApiNamespace should expose array_path from the backend');
assert.match(
  apiSource,
  /export interface UpdateNamespaceMappingRequest\s*\{[\s\S]*array_path:\s*string;[\s\S]*mapping:\s*Record<string,\s*string>;[\s\S]*event_build_rules\?:\s*EventBuildRule\[];/,
  'Mapping update payload should include array_path, legacy mapping, and event build rules',
);
assert.match(appSource, /arrayPath:\s*item\.array_path \?\? ''/, 'Namespace rows should retain array_path');
assert.match(appSource, /selectedRule\?\.array_path/, 'Mapping page should track the selected rule array path');
assert.match(appSource, /buildArrayItemJSONPathSuggestions\(latestMessage\?\.raw,\s*selectedRule\?\.array_path \?\? ''\)/, 'Mapping suggestions should switch to array item paths when array_path is selected');
assert.match(appSource, /const mappingSuggestions = selectedRule\?\.array_path \? arrayItemPathSuggestions : rootPathSuggestions;/, 'Mapping suggestions should use root paths until an array path is selected');
assert.match(appSource, /mergeConfiguredArrayPathSuggestions\(buildArrayPathSuggestions\(latestMessage\?\.raw\),\s*\[selectedRule\?\.array_path,\s*props\.namespace\.arrayPath\]\)/, 'Array field autocomplete should keep configured array paths when latest raw no longer contains the array wrapper');
assert.match(appSource, /commonArrayPathSuggestions[\s\S]*value:\s*'\$\.alerts'[\s\S]*return commonArrayPathSuggestions;/, 'Array field autocomplete should fall back to common array paths when current raw and saved config do not expose one');
assert.match(appSource, /array_path:\s*selectedRule\?\.array_path \?\? ''/, 'Saving mapping should persist the selected rule array_path');
assert.match(appSource, /<span className="form-label">数组字段<\/span>/, 'Mapping page should expose an array field configuration section');
assert.match(appSource, /placeholder="选择数组字段，例如 \$\.events"/, 'Array field selector should guide users to choose an array path');
assert.match(suggestionSource, /export function buildArrayPathSuggestions/, 'JSON path helpers should expose array path suggestions');
assert.match(suggestionSource, /export function buildArrayItemJSONPathSuggestions/, 'JSON path helpers should expose array item suggestions');
assert.match(suggestionSource, /export function buildRootJSONPathSuggestions/, 'JSON path helpers should hide array child fields before array_path is selected');
assert.match(suggestionSource, /if \(value === '\$'\) \{\s*return \{ parent: '\$', prefix: '' \};\s*\}/, 'JSON path autocomplete should offer root suggestions as soon as users type $');
assert.match(
  suggestionSource,
  /return buildJSONPathSuggestions\(raw\);/,
  'Array item suggestions should fall back to the saved event raw when latest messages no longer contain the original array wrapper',
);
