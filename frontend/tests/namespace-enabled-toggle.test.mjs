import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const apiSource = readFileSync(resolve(__dirname, '../src/api.ts'), 'utf8');
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');
const css = readFileSync(resolve(__dirname, '../src/styles.css'), 'utf8');
const mockSource = readFileSync(resolve(__dirname, '../src/mockData.ts'), 'utf8');

assert.match(apiSource, /enabled:\s*boolean;/, 'ApiNamespace should expose backend enabled state');
assert.match(
  apiSource,
  /export interface UpdateNamespaceEnabledRequest\s*\{[\s\S]*enabled:\s*boolean;[\s\S]*\}/,
  'API layer should define an enabled update payload',
);
assert.match(
  apiSource,
  /export async function updateNamespaceEnabled\(namespaceKey:\s*string,\s*payload:\s*UpdateNamespaceEnabledRequest\):\s*Promise<ApiNamespace>/,
  'API layer should expose updateNamespaceEnabled',
);
assert.match(
  apiSource,
  /\/api\/v1\/namespaces\/\$\{encodeURIComponent\(namespaceKey\)\}\/enabled/,
  'API layer should call the namespace enabled endpoint',
);
assert.match(apiSource, /method:\s*'PUT'/, 'Namespace enabled updates should use PUT');
assert.match(apiSource, /body:\s*JSON\.stringify\(payload\)/, 'Namespace enabled updates should send JSON payload');

assert.match(mockSource, /enabled:\s*boolean;/, 'NamespaceRow should include enabled state');

assert.match(
  appSource,
  /import Switch from '@douyinfe\/semi-ui\/lib\/es\/switch';/,
  'Namespace card should render a real Semi Switch',
);
assert.match(
  appSource,
  /updateNamespaceEnabled,[\s\S]*type ApiNamespace/,
  'App should import updateNamespaceEnabled from the API layer',
);
assert.match(appSource, /import IconPlay from '@douyinfe\/semi-icons\/lib\/es\/icons\/IconPlay';/, 'Namespace detail start button should use a play icon');
assert.match(appSource, /enabled:\s*item\.enabled\s*\?\?\s*true,/, 'Namespace rows should default missing enabled to true');
assert.match(appSource, /updatingNamespaceEnabledKey/, 'App should track the namespace currently updating enabled state');
assert.match(appSource, /handleNamespaceEnabledChange/, 'App should define a handler for backend enabled updates');
assert.match(appSource, /function hasEnabledValidEventBuildRule\(namespace:\s*NamespaceRow\)/, 'App should detect whether a namespace can be started');
assert.match(appSource, /const namespaceStartRequiresRule = namespaceHeader \? !namespaceHeader\.enabled && !hasEnabledValidEventBuildRule\(namespaceHeader\) : false;/, 'Namespace detail should only show the startup rule hint when stopped and no valid rule is enabled');
assert.match(
  appSource,
  /await updateNamespaceEnabled\(row\.key,\s*\{\s*enabled\s*\}\)/,
  'Switch changes should call the backend enabled endpoint',
);
assert.match(appSource, /Toast\.success\(\{ content:\s*enabled\s*\?\s*'Namespace 已启用'\s*:\s*'Namespace 已停用'/, 'Successful toggle should show enabled-specific feedback');
assert.match(appSource, /Toast\.error\(\{ content:\s*`Namespace 状态更新失败：/, 'Failed toggle should show a backend error');
assert.match(appSource, /<Tag color=\{row\.enabled\s*\?\s*'green'\s*:\s*'grey'\}>/, 'Status tag should reflect enabled state');
assert.doesNotMatch(appSource, /关闭接口待接入/, 'Namespace detail close button should not be a placeholder toast');
const powerButtonClassStart = appSource.indexOf('className={`namespace-power-button');
const powerButtonStart = appSource.lastIndexOf('<Button', powerButtonClassStart);
const powerButtonEnd = appSource.indexOf('</Button>', powerButtonClassStart);
assert.notEqual(powerButtonClassStart, -1, 'Namespace detail should render an animated power button');
assert.notEqual(powerButtonStart, -1, 'Namespace detail power button should have a Button wrapper');
assert.notEqual(powerButtonEnd, -1, 'Namespace detail power button should be bounded');
const powerButtonBlock = appSource.slice(powerButtonStart, powerButtonEnd);
assert.match(powerButtonBlock, /key=\{namespaceHeader\.enabled \? 'close' : 'start'\}/, 'Namespace detail power button should remount on state change for the micro animation');
assert.match(powerButtonBlock, /className=\{`namespace-power-button namespace-power-button--\$\{namespaceHeader\.enabled \? 'close' : 'start'\}`\}/, 'Namespace detail power button should expose state-specific animation classes');
assert.match(powerButtonBlock, /disabled=\{updatingNamespaceEnabledKey === namespaceHeader\.key\}/, 'Namespace detail power button should only be disabled while updating');
assert.match(powerButtonBlock, /icon=\{namespaceHeader\.enabled \? <IconStop \/> : <IconPlay \/>\}/, 'Namespace detail power button should switch between stop and play icons');
assert.match(powerButtonBlock, /loading=\{updatingNamespaceEnabledKey === namespaceHeader\.key\}/, 'Namespace detail power button should show loading while updating');
assert.match(powerButtonBlock, /type=\{namespaceHeader\.enabled \? 'danger' : 'primary'\}/, 'Namespace detail power button should use danger for close and primary for start');
assert.match(powerButtonBlock, /onClick=\{\(\) => void handleNamespaceEnabledChange\(namespaceHeader,\s*!namespaceHeader\.enabled\)\}/, 'Namespace detail power button should toggle the namespace through the backend enabled endpoint');
assert.match(powerButtonBlock, /\{namespaceHeader\.enabled \? '关闭' : '启动'\}/, 'Namespace detail power button should become a clickable start button when closed');
assert.match(
  appSource,
  /namespaceStartRequiresRule \? \(\s*<Text className="namespace-start-rule-hint" type="warning" size="small">\s*需先启用一条有效规则\s*<\/Text>\s*\) : null/,
  'Namespace detail should explain why a stopped namespace cannot be started yet',
);
assert.match(
  appSource,
  /\{namespaceHeader \? <Tag color=\{namespaceHeader\.enabled \? 'green' : 'grey'\}>\{namespaceHeader\.enabled \? '启用中' : '已停用'\}<\/Tag> : null\}/,
  'Namespace detail heading status tag should reflect backend enabled state',
);
assert.match(css, /\.namespace-power-button\s*\{[^}]*animation:\s*namespace-power-button-in\s+0\.18s\s+ease-out\s+both;/, 'Namespace power button should have a subtle state-change animation');
assert.match(css, /\.namespace-start-rule-hint\s*\{[^}]*white-space:\s*nowrap;/, 'Namespace startup rule hint should stay compact beside the button');
assert.match(css, /\.namespace-power-button:active\s*\{[^}]*transform:\s*translateY\(1px\)\s+scale\(0\.98\);/, 'Namespace power button should keep a button-style press animation');
assert.match(css, /@keyframes\s+namespace-power-button-in\s*\{[\s\S]*opacity:\s*0;[\s\S]*transform:\s*translateY\(-2px\)\s+scale\(0\.96\);[\s\S]*opacity:\s*1;[\s\S]*transform:\s*translateY\(0\)\s+scale\(1\);[\s\S]*\}/, 'Namespace power button should define a small entrance animation');

const switchStart = appSource.indexOf('<Switch');
const switchEnd = appSource.indexOf('/>', switchStart);
assert.notEqual(switchStart, -1, 'Namespace card should render a Switch');
assert.notEqual(switchEnd, -1, 'Namespace card Switch should be bounded');
const switchBlock = appSource.slice(switchStart, switchEnd);
assert.match(switchBlock, /className="namespace-enabled-switch"/, 'Namespace Switch should keep the card action class');
assert.match(switchBlock, /size="default"/, 'Namespace Switch should use the default size for a larger click target');
assert.doesNotMatch(switchBlock, /size="small"/, 'Namespace Switch should not use the compact small size');
assert.match(css, /\.namespace-enabled-switch\.semi-switch\s*\{[^}]*width:\s*34px;[^}]*height:\s*20px;/, 'Namespace Switch should use an intermediate 34x20 card size');
assert.match(css, /\.namespace-enabled-switch\.semi-switch\s+\.semi-switch-knob\s*\{[^}]*width:\s*16px;[^}]*height:\s*16px;/, 'Namespace Switch knob should scale to the intermediate size');
assert.match(css, /\.namespace-enabled-switch\.semi-switch\s+\.semi-switch-knob\s*\{[^}]*top:\s*1px;[^}]*transform:\s*translateX\(1px\);/, 'Namespace Switch knob should account for the Semi border and stay visually centered');
assert.match(css, /\.namespace-enabled-switch\.semi-switch-checked\s+\.semi-switch-knob\s*\{[^}]*transform:\s*translateX\(15px\);/, 'Checked namespace Switch knob should keep an even right inset inside the track');
assert.match(css, /\.namespace-enabled-switch\.semi-switch-checked:active\s+\.semi-switch-knob\s*\{[^}]*transform:\s*translateX\(11px\);/, 'Pressed namespace Switch knob should keep the active width centered in the checked track');
assert.match(switchBlock, /checked=\{row\.enabled\}/, 'Namespace Switch should be controlled by backend enabled state');
assert.match(switchBlock, /loading=\{updatingNamespaceEnabledKey === row\.key\}/, 'Namespace Switch should show loading while updating');
assert.match(
  switchBlock,
  /onChange=\{\(enabled\) => void handleNamespaceEnabledChange\(row,\s*enabled\)\}/,
  'Namespace Switch changes should call the backend update handler',
);
