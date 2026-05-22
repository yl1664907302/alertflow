import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');

assert.match(
  appSource,
  /const shouldAutoRefreshNamespaces = activeNavKey !== 'rules';/,
  'Strategy config page should disable namespace auto refresh while editing policies',
);
assert.match(
  appSource,
  /if \(!shouldAutoRefreshNamespaces\) \{\s*return undefined;\s*\}[\s\S]*void loadNamespaceRows\(\{ silent: true \}\);/,
  'Namespace list polling should be skipped on the strategy config page',
);
assert.match(
  appSource,
  /if \(!shouldAutoRefreshNamespaces \|\| eventBuildRuleCheckIntervalSeconds <= 0 \|\| namespaceRows\.length === 0\) \{\s*return undefined;\s*\}/,
  'Event rule background checks should be skipped on the strategy config page',
);
