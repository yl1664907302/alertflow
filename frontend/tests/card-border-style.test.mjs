import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const css = readFileSync(resolve(__dirname, '../src/styles.css'), 'utf8');

const selector = '.semi-card.semi-card-bordered';
const selectorIndex = css.indexOf(selector);
const namespaceListIndex = css.indexOf('.namespace-list-card');

assert.notEqual(selectorIndex, -1, 'bordered Semi cards should have a global app-level rule');
assert.ok(
  selectorIndex < namespaceListIndex,
  'the global card border rule should appear before namespace list overrides',
);

const ruleBody = css
  .slice(selectorIndex)
  .match(/\.semi-card\.semi-card-bordered\s*\{(?<body>[^}]+)\}/)?.groups?.body;
const namespaceListRuleBody = css.match(/\.semi-card\.namespace-list-card\.semi-card-bordered\s*\{(?<body>[^}]+)\}/)?.groups?.body;
const namespaceListHoverRuleBody = css.match(/\.namespace-list-card:hover\s*\{(?<body>[^}]+)\}/)?.groups?.body;

assert.ok(ruleBody, 'bordered Semi card rule should have a CSS body');
assert.match(ruleBody, /border-width:\s*1px;/, 'bordered Semi cards should use a stable 1px border');
assert.match(
  ruleBody,
  /border-color:\s*rgba\(31,\s*35,\s*41,\s*0\.24\);/,
  'bordered Semi cards should keep the stronger app border color by default',
);
assert.ok(namespaceListRuleBody, 'Namespace list cards should have a specific lighter border rule');
assert.match(namespaceListRuleBody, /border-width:\s*1px;/, 'Namespace list cards should use a stable 1px border');
assert.match(
  namespaceListRuleBody,
  /border-color:\s*rgba\(31,\s*35,\s*41,\s*0\.14\);/,
  'Namespace list cards should use a lighter border color for repeated list scanning',
);
assert.match(namespaceListRuleBody, /border-radius:\s*8px;/, 'Namespace list cards should match the create image corner radius');
assert.match(namespaceListRuleBody, /box-shadow:\s*none;/, 'Namespace list cards should explicitly remove shadow');
assert.doesNotMatch(
  namespaceListRuleBody,
  /transition:/,
  'Namespace list cards should not animate hover-specific visual properties',
);
assert.equal(namespaceListHoverRuleBody, undefined, 'Namespace list cards should not define a hover visual state');
