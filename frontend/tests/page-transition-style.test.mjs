import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');
const css = readFileSync(resolve(__dirname, '../src/styles.css'), 'utf8');

assert.match(
  appSource,
  /const pageTransitionKey = /,
  'App should derive a stable key so page transitions restart on route changes',
);
assert.match(
  appSource,
  /key=\{pageTransitionKey\}/,
  'page transition wrapper should remount when the active route changes',
);
assert.match(
  appSource,
  /className="page-transition"/,
  'page content should be wrapped in the transition class',
);
assert.match(
  appSource,
  /data-page-transition=\{pageTransitionKey\}/,
  'page transition wrapper should expose a route-specific marker for QA',
);

assert.match(
  css,
  /\.page-transition\s*\{[^}]*animation:\s*page-transition-in\s+0\.18s\s+ease-out\s+both;/s,
  'page transition should use a short content enter animation',
);
assert.match(
  css,
  /@keyframes\s+page-transition-in\s*\{[\s\S]*opacity:\s*0;[\s\S]*transform:\s*translateY\(8px\);[\s\S]*opacity:\s*1;[\s\S]*transform:\s*translateY\(0\);[\s\S]*\}/,
  'page transition keyframes should fade and lift content without changing layout',
);
assert.match(
  css,
  /@media\s*\(prefers-reduced-motion:\s*reduce\)\s*\{[\s\S]*\.page-transition\s*\{[\s\S]*animation:\s*none;[\s\S]*\}/,
  'page transition should respect reduced motion preferences',
);
