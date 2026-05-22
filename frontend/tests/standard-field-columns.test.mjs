import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');

const columnsStart = appSource.indexOf('function buildStandardFieldColumns(');
const columnsEnd = appSource.indexOf('function MetricCard', columnsStart);
assert.notEqual(columnsStart, -1, 'Standard field column builder should exist');
assert.notEqual(columnsEnd, -1, 'Standard field column builder should be bounded');
const columnsSource = appSource.slice(columnsStart, columnsEnd);

const fieldColumnStart = columnsSource.indexOf("title: '字段'");
const fieldColumnEnd = columnsSource.indexOf("title: '名称'", fieldColumnStart);
assert.notEqual(fieldColumnStart, -1, 'Standard field table should keep a field column');
assert.notEqual(fieldColumnEnd, -1, 'Standard field table field column should be bounded');
const fieldColumn = columnsSource.slice(fieldColumnStart, fieldColumnEnd);

assert.match(fieldColumn, /render:\s*\(value:\s*string\)\s*=>\s*<Text code>\{value\}<\/Text>/, 'Field column should render only the field key');
assert.doesNotMatch(fieldColumn, /row\.description/, 'Field column should not render the description below the key');
assert.match(columnsSource, /title:\s*'描述'[\s\S]*dataIndex:\s*'description'/, 'Description should be its own table column');
assert.match(columnsSource, /dataIndex:\s*'description'[\s\S]*ellipsis=\{\{ showTooltip: true \}\}/, 'Description column should handle long descriptions as table cell text');
assert.match(columnsSource, /row\.system\s*\?\s*<Tag color="light-blue">系统<\/Tag>/, 'Attribute column should render a system tag for system fields');
