import type { ApiNamespace, DedupPolicy, EventBuildRule } from './api';

export type Severity = 'critical' | 'warning' | 'info';
export type AlertStatus = 'firing' | 'acknowledged' | 'resolved' | 'silenced';

export interface NamespaceRow {
  key: string;
  name: string;
  displayName: string;
  description: string;
  provider: string;
  enabled: boolean;
  arrayPath: string;
  source: string;
  mappingVersion: string;
  mapping: Record<string, string>;
  eventBuildRules: EventBuildRule[];
  keyTemplates: ApiNamespace['key_templates'];
  dedupPolicy: DedupPolicy;
  route: string;
  received: number;
  failed: number;
  active: number;
  stormRate: string;
}

const defaultMockKeyTemplates: ApiNamespace['key_templates'] = {
  dedup_key: '{{ namespace }}|{{ alert_name }}|{{ labels.instance }}',
  group_key: '{{ namespace }}|{{ alert_name }}',
  storm_key: '{{ namespace }}|{{ severity }}',
};

const defaultMockDedupPolicy: DedupPolicy = {
  enabled: true,
  window_seconds: 600,
  reset_on_resolved: true,
};

export interface AlertRow {
  key: string;
  alertName: string;
  namespace: string;
  severity: Severity;
  status: AlertStatus;
  instance: string;
  groupKey: string;
  stormKey: string;
  repeats: number;
  owner: string;
  updatedAt: string;
}

export interface StormBucket {
  key: string;
  stormKey: string;
  namespace: string;
  severity: Severity;
  count: number;
  window: string;
  action: string;
}

export interface NamespaceMessageRow {
  key: string;
  namespace: string;
  receivedAt: string;
  alertName: string;
  summary: string;
  status: 'firing' | 'resolved' | 'unknown';
  parseStatus: 'success' | 'failed';
}

export const namespaces: NamespaceRow[] = [
  {
    key: 'payment-prod',
    name: 'payment-prod',
    displayName: '支付生产',
    description: '支付生产告警接入空间',
    provider: 'alertmanager',
    enabled: true,
    arrayPath: '',
    source: 'prometheus-main',
    mappingVersion: 'v1.3',
    mapping: {},
    eventBuildRules: [],
    keyTemplates: defaultMockKeyTemplates,
    dedupPolicy: defaultMockDedupPolicy,
    route: '/api/v1/webhooks/payment-prod/alertmanager',
    received: 1842,
    failed: 3,
    active: 37,
    stormRate: '121 / 10m',
  },
  {
    key: 'vm-ops',
    name: 'vm-ops',
    displayName: 'VM 运维',
    description: 'VM 运维告警接入空间',
    provider: 'vmalert',
    enabled: true,
    arrayPath: '',
    source: 'victoriametrics',
    mappingVersion: 'v1.1',
    mapping: {},
    eventBuildRules: [],
    keyTemplates: defaultMockKeyTemplates,
    dedupPolicy: defaultMockDedupPolicy,
    route: '/api/v1/webhooks/vm-ops/vmalert',
    received: 624,
    failed: 1,
    active: 12,
    stormRate: '24 / 10m',
  },
  {
    key: 'log-platform',
    name: 'log-platform',
    displayName: '日志平台',
    description: '日志平台告警接入空间',
    provider: 'custom',
    enabled: true,
    arrayPath: '',
    source: 'loki-rule',
    mappingVersion: '未配置',
    mapping: {},
    eventBuildRules: [],
    keyTemplates: defaultMockKeyTemplates,
    dedupPolicy: defaultMockDedupPolicy,
    route: '/api/v1/webhooks/log-platform/custom',
    received: 211,
    failed: 0,
    active: 6,
    stormRate: '9 / 10m',
  },
];

export const alerts: AlertRow[] = [
  {
    key: 'a-1',
    alertName: 'ApiHighErrorRate',
    namespace: 'payment-prod',
    severity: 'critical',
    status: 'firing',
    instance: 'checkout-api-7f6b7d9c9f-2qk8z',
    groupKey: 'payment-prod|checkout|critical',
    stormKey: 'payment-prod|checkout',
    repeats: 18,
    owner: '未认领',
    updatedAt: '14:28:10',
  },
  {
    key: 'a-2',
    alertName: 'MysqlSlowQueryBurst',
    namespace: 'payment-prod',
    severity: 'warning',
    status: 'acknowledged',
    instance: 'mysql-primary-01',
    groupKey: 'payment-prod|mysql|warning',
    stormKey: 'payment-prod|mysql',
    repeats: 7,
    owner: 'sre-lin',
    updatedAt: '14:21:33',
  },
  {
    key: 'a-3',
    alertName: 'VmStorageDiskPressure',
    namespace: 'vm-ops',
    severity: 'critical',
    status: 'firing',
    instance: 'vmstorage-03',
    groupKey: 'vm-ops|storage|critical',
    stormKey: 'vm-ops|storage',
    repeats: 11,
    owner: '未认领',
    updatedAt: '14:18:49',
  },
  {
    key: 'a-4',
    alertName: 'LokiIngestLag',
    namespace: 'log-platform',
    severity: 'warning',
    status: 'silenced',
    instance: 'loki-ingester-1',
    groupKey: 'log-platform|ingest|warning',
    stormKey: 'log-platform|ingest',
    repeats: 4,
    owner: 'ops-wang',
    updatedAt: '14:03:20',
  },
];

export const stormBuckets: StormBucket[] = [
  {
    key: 's-1',
    stormKey: 'payment-prod|checkout',
    namespace: 'payment-prod',
    severity: 'critical',
    count: 121,
    window: '10m',
    action: '合并通知 + 升级值班人',
  },
  {
    key: 's-2',
    stormKey: 'vm-ops|storage',
    namespace: 'vm-ops',
    severity: 'critical',
    count: 43,
    window: '10m',
    action: '进入风暴抑制',
  },
  {
    key: 's-3',
    stormKey: 'log-platform|ingest',
    namespace: 'log-platform',
    severity: 'warning',
    count: 18,
    window: '10m',
    action: '仅记录时间线',
  },
];

export const namespaceMessages: NamespaceMessageRow[] = [
  {
    key: 'm-1',
    namespace: 'payment-prod',
    receivedAt: '15:22:10',
    alertName: 'ApiHighErrorRate',
    summary: 'checkout-api-7f6b7d9c9f-2qk8z',
    status: 'firing',
    parseStatus: 'success',
  },
  {
    key: 'm-2',
    namespace: 'payment-prod',
    receivedAt: '15:21:44',
    alertName: 'MysqlSlowQueryBurst',
    summary: 'mysql-primary-01',
    status: 'firing',
    parseStatus: 'success',
  },
  {
    key: 'm-3',
    namespace: 'payment-prod',
    receivedAt: '15:20:02',
    alertName: 'UnknownPayload',
    summary: '缺少字段 labels.alertname',
    status: 'unknown',
    parseStatus: 'failed',
  },
  {
    key: 'm-4',
    namespace: 'vm-ops',
    receivedAt: '15:17:28',
    alertName: 'VmStorageDiskPressure',
    summary: 'vmstorage-03',
    status: 'firing',
    parseStatus: 'success',
  },
  {
    key: 'm-5',
    namespace: 'log-platform',
    receivedAt: '15:13:06',
    alertName: 'LokiIngestLag',
    summary: 'loki-ingester-1',
    status: 'resolved',
    parseStatus: 'success',
  },
  {
    key: 'm-6',
    namespace: 'ops-console',
    receivedAt: '15:18:36',
    alertName: 'DeployHookMessage',
    summary: 'jenkins-main',
    status: 'firing',
    parseStatus: 'success',
  },
  {
    key: 'm-7',
    namespace: 'ops-console',
    receivedAt: '15:16:02',
    alertName: 'UnknownPayload',
    summary: '缺少字段 event.name',
    status: 'unknown',
    parseStatus: 'failed',
  },
];
