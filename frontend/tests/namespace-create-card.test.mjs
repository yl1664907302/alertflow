import assert from 'node:assert/strict';
import { existsSync, readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');
const css = readFileSync(resolve(__dirname, '../src/styles.css'), 'utf8');
const illustrationPath = resolve(__dirname, '../src/assets/namespace-create-illustration.jpg');

const topActionsStart = appSource.indexOf('<Space className="top-actions">');
const topActionsEnd = appSource.indexOf('</Space>', topActionsStart);
assert.notEqual(topActionsStart, -1, 'Top actions block should exist');
assert.notEqual(topActionsEnd, -1, 'Top actions block should be bounded');
const topActions = appSource.slice(topActionsStart, topActionsEnd);

assert.doesNotMatch(
  topActions,
  /activeNavKey === 'namespaces'[\s\S]*新建 Namespace/,
  'New Namespace should no longer render as a top header button',
);

const namespaceListStart = appSource.indexOf('<div className="namespace-list">');
const namespaceListEnd = appSource.indexOf('{namespacesLoading ?', namespaceListStart);
assert.notEqual(namespaceListStart, -1, 'Namespace list should exist');
assert.notEqual(namespaceListEnd, -1, 'Namespace create view should appear before loading and list states');
const namespaceListIntro = appSource.slice(namespaceListStart, namespaceListEnd);

assert.ok(existsSync(illustrationPath), 'Namespace create illustration asset should be stored in the frontend assets');
assert.match(
  appSource,
  /import namespaceCreateIllustration from '\.\/assets\/namespace-create-illustration\.jpg';/,
  'Namespace create view should import the generated illustration asset',
);
assert.match(namespaceListIntro, /<div className="namespace-create-card">/, 'Namespace create entry should render as an unframed view');
assert.doesNotMatch(namespaceListIntro, /<Card className="namespace-create-card"[\s\S]*bordered>/, 'Namespace create entry should not render a background card');
assert.match(namespaceListIntro, /className="namespace-create-card__media"/, 'Create card should include a left media block');
assert.match(namespaceListIntro, /<img[\s\S]*className="namespace-create-card__image"[\s\S]*src=\{namespaceCreateIllustration\}[\s\S]*alt=""/, 'Create card media should render the generated illustration');
assert.match(namespaceListIntro, /className="namespace-create-card__main"/, 'Create card should include a right content block');
assert.match(namespaceListIntro, /创建新的 Namespace/, 'Create card should have a card title');
assert.match(namespaceListIntro, /为 webhook 接入创建独立空间/, 'Create card should explain the namespace purpose');
assert.match(namespaceListIntro, /<Button[\s\S]*type="primary"[\s\S]*onClick=\{openCreateNamespace\}[\s\S]*新建 Namespace/, 'Create card primary action should open the create namespace modal');

const cardRule = css.match(/\.namespace-create-card\s*\{(?<body>[^}]+)\}/)?.groups?.body;
const contentRule = css.match(/\.namespace-create-card__content\s*\{(?<body>[^}]+)\}/)?.groups?.body;
const mediaRule = css.match(/\.namespace-create-card__media\s*\{(?<body>[^}]+)\}/)?.groups?.body;
const mainRule = css.match(/\.namespace-create-card__main\s*\{(?<body>[^}]+)\}/)?.groups?.body;

assert.ok(cardRule, 'Create card CSS rule should exist');
assert.ok(contentRule, 'Create card content CSS rule should exist');
assert.ok(mediaRule, 'Create card media CSS rule should exist');
assert.ok(mainRule, 'Create card main CSS rule should exist');
assert.match(cardRule, /padding:\s*0;/, 'Create view should align its left edge with the namespace channel cards');
assert.match(cardRule, /overflow:\s*visible;/, 'Create view should not clip like a card shell');
assert.match(contentRule, /grid-template-columns:\s*360px\s+minmax\(0,\s*1fr\);/, 'Create card should use the reference two-column layout');
assert.match(contentRule, /align-items:\s*start;/, 'Create card media and text should sit closer to the top of the card');
assert.match(contentRule, /padding:\s*8px\s+0\s+16px;/, 'Create view should remove the card background padding but keep breathing room');
assert.match(mediaRule, /height:\s*168px;/, 'Create card media block should extend downward from the top-aligned position');
assert.match(mediaRule, /overflow:\s*hidden;/, 'Create card media block should crop the illustration to the rounded frame');
assert.match(mediaRule, /background:\s*#f6f8fa;/, 'Create card media block should use the product surface background behind the illustration');
assert.match(mainRule, /gap:\s*16px;/, 'Create card content should keep title, copy, and actions separated');

const imageRule = css.match(/\.namespace-create-card__image\s*\{(?<body>[^}]+)\}/)?.groups?.body;
assert.ok(imageRule, 'Create card illustration CSS rule should exist');
assert.match(imageRule, /width:\s*100%;/, 'Create card illustration should fill the media frame width');
assert.match(imageRule, /height:\s*100%;/, 'Create card illustration should fill the media frame height');
assert.match(imageRule, /object-fit:\s*cover;/, 'Create card illustration should crop cleanly to the target ratio');
assert.match(imageRule, /filter:\s*saturate\(0\.72\)\s+brightness\(1\.04\)\s+contrast\(0\.94\);/, 'Create card landscape should be toned down to match the product theme');
