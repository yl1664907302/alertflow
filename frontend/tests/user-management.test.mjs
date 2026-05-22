import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const apiSource = readFileSync(resolve(__dirname, '../src/api.ts'), 'utf8');
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');
const css = readFileSync(resolve(__dirname, '../src/styles.css'), 'utf8');

assert.match(apiSource, /export interface ApiUser\b/, 'API should expose user shape');
assert.match(apiSource, /export interface ApiUserGroup\b/, 'API should expose user group shape');
assert.match(apiSource, /export async function login\b/, 'API should expose login');
assert.match(apiSource, /export async function getCurrentUser\b/, 'API should expose current user lookup');
assert.match(apiSource, /export async function listUsers\b/, 'API should expose user listing');
assert.match(apiSource, /export async function listUserGroups\b/, 'API should expose user group listing');
assert.match(apiSource, /Authorization['"]?\s*,\s*`Bearer \$\{token\}`/, 'API requests should attach Bearer token');

assert.match(appSource, /function LoginPage\b/, 'App should render a dedicated login page');
assert.match(appSource, /const \[currentUser, setCurrentUser\]/, 'App should keep the authenticated user in state');
assert.match(appSource, /handleLogout/, 'App should support logout');
assert.match(appSource, /用户管理/, 'Settings should include user management');
assert.match(appSource, /用户组/, 'Settings should include user groups');
assert.match(appSource, /role === 'admin'/, 'User management should be admin-only');
assert.match(appSource, /loadIdentityData/, 'App should load users and user groups together');

assert.match(css, /\.login-page\s*\{/, 'Login page should have dedicated styling');
assert.match(css, /\.identity-grid\s*\{/, 'User management should use a stable settings layout');
