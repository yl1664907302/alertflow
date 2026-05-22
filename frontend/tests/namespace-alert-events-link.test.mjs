import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const appSource = readFileSync(resolve(__dirname, '../src/App.tsx'), 'utf8');

assert.match(appSource, /interface AlertEventsSeed \{[\s\S]*namespace: string;[\s\S]*lokiSqlQuery: string;[\s\S]*\}/, 'Alert events navigation should use a structured seed');
assert.match(appSource, /onOpenAlertEvents: \(seed: AlertEventsSeed\) => void;/, 'Namespace detail should accept an alert-event navigation seed callback');
assert.match(appSource, /props\.onOpenAlertEvents\(buildNamespaceAlertEventsSeed\(props\.namespace\.key\)\)/, 'Namespace detail should open alert events for the current namespace');
assert.match(appSource, /alertEventsInitialSeed,\s*setAlertEventsInitialSeed/, 'App should track the seed that should initialize the alert events page');
assert.match(appSource, /function openAlertEvents\(seed: AlertEventsSeed\)/, 'App should define a seed-to-alert-events navigation handler');
assert.match(appSource, /setAlertEventsInitialSeed\(seed\);[\s\S]*setRouteState\(\{ activeNavKey: 'alerts', selectedNamespaceKey: null, namespacePage: 'detail' \}\);/, 'Opening alert events should switch to the alerts page with the selected seed');
assert.match(appSource, /<AlertEventsPage[\s\S]*namespaces=\{namespaceRows\}[\s\S]*initialSeed=\{alertEventsInitialSeed\}[\s\S]*onInitialSeedApplied=\{\(\) => setAlertEventsInitialSeed\(null\)\}[\s\S]*\/>/, 'Alert events page should receive and consume the seed');
assert.match(appSource, /initialSeed\?: AlertEventsSeed \| null;/, 'Alert events page should accept an optional seed');
assert.match(appSource, /onInitialSeedApplied: \(\) => void;/, 'Alert events page should notify App after consuming the seed');
assert.match(appSource, /\{ \.\.\.defaultAlertEventFilters, namespace: props\.initialSeed\?\.namespace \?\? '', lokiSqlQuery: props\.initialSeed\?\.lokiSqlQuery \?\? '' \}/, 'Alert events page should initialize filters from the seed');
assert.match(appSource, /setFilters\(\(current\) => \(\{[\s\S]*namespace: props\.initialSeed\.namespace,[\s\S]*lokiSqlQuery: props\.initialSeed\.lokiSqlQuery,[\s\S]*\}\)\);/, 'Alert events page should apply a new seed while mounted');
assert.match(appSource, /if \(props\.initialSeed\.lokiSqlQuery\.trim\(\) !== ''\) \{[\s\S]*setPendingSeedSearchID/, 'Alert events page should auto-query row-specific LokiSQL seeds');
