import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { ComponentType, MouseEvent as ReactMouseEvent, ReactNode, SyntheticEvent as ReactSyntheticEvent } from 'react';
import AutoComplete from '@douyinfe/semi-ui/lib/es/autoComplete';
import Button from '@douyinfe/semi-ui/lib/es/button';
import Card from '@douyinfe/semi-ui/lib/es/card';
import Dropdown from '@douyinfe/semi-ui/lib/es/dropdown';
import Input from '@douyinfe/semi-ui/lib/es/input';
import TextArea from '@douyinfe/semi-ui/lib/es/input/textarea';
import Layout from '@douyinfe/semi-ui/lib/es/layout';
import Modal from '@douyinfe/semi-ui/lib/es/modal';
import Nav from '@douyinfe/semi-ui/lib/es/navigation';
import type { OnSelectedData } from '@douyinfe/semi-ui/lib/es/navigation';
import SideSheet from '@douyinfe/semi-ui/lib/es/sideSheet';
import Space from '@douyinfe/semi-ui/lib/es/space';
import Select from '@douyinfe/semi-ui/lib/es/select';
import type { OptionProps } from '@douyinfe/semi-ui/lib/es/select';
import Switch from '@douyinfe/semi-ui/lib/es/switch';
import Table from '@douyinfe/semi-ui/lib/es/table';
import Tag from '@douyinfe/semi-ui/lib/es/tag';
import Toast from '@douyinfe/semi-ui/lib/es/toast';
import Typography from '@douyinfe/semi-ui/lib/es/typography';
import { BarChart } from '@visactor/react-vchart/esm/charts/BarChart';
import {
  default as IconChevronUpDown,
} from '@douyinfe/semi-icons/lib/es/icons/IconChevronUpDown';
import IconAlarm from '@douyinfe/semi-icons/lib/es/icons/IconAlarm';
import IconAlertTriangle from '@douyinfe/semi-icons/lib/es/icons/IconAlertTriangle';
import IconArrowLeft from '@douyinfe/semi-icons/lib/es/icons/IconArrowLeft';
import IconBell from '@douyinfe/semi-icons/lib/es/icons/IconBell';
import IconCode from '@douyinfe/semi-icons/lib/es/icons/IconCode';
import IconCopy from '@douyinfe/semi-icons/lib/es/icons/IconCopy';
import IconDelete from '@douyinfe/semi-icons/lib/es/icons/IconDelete';
import IconEdit from '@douyinfe/semi-icons/lib/es/icons/IconEdit';
import IconEyeOpened from '@douyinfe/semi-icons/lib/es/icons/IconEyeOpened';
import IconMore from '@douyinfe/semi-icons/lib/es/icons/IconMore';
import IconPlay from '@douyinfe/semi-icons/lib/es/icons/IconPlay';
import IconPlus from '@douyinfe/semi-icons/lib/es/icons/IconPlus';
import IconPulse from '@douyinfe/semi-icons/lib/es/icons/IconPulse';
import IconRestore from '@douyinfe/semi-icons/lib/es/icons/IconRestore';
import IconSearch from '@douyinfe/semi-icons/lib/es/icons/IconSearch';
import IconStop from '@douyinfe/semi-icons/lib/es/icons/IconStop';
import IconExit from '@douyinfe/semi-icons/lib/es/icons/IconExit';
import IconLockStroked from '@douyinfe/semi-icons/lib/es/icons/IconLockStroked';
import IconUser from '@douyinfe/semi-icons/lib/es/icons/IconUser';
import IconUserAdd from '@douyinfe/semi-icons/lib/es/icons/IconUserAdd';
import IconUserGroup from '@douyinfe/semi-icons/lib/es/icons/IconUserGroup';
import {
  acknowledgeAlertEvent,
  clearAuthToken,
  createUser,
  createUserGroup,
  createNamespace,
  createStandardField,
  deleteStandardField,
  updateStandardField,
  checkNamespaceMapping,
  deleteNamespace,
  deleteUserGroup,
  getAuthToken,
  getCurrentUser,
  listAlertEvents,
  listAlertEventSuggestions,
  listCurrentAlertSummary,
  listCurrentAlerts,
  listNamespaceMessages,
  listNamespaces,
  listStandardFields,
  listUserGroups,
  listUsers,
  login,
  logout,
  resetUserPassword,
  setAuthToken,
  setUserEnabled,
  setUserGroups,
  unacknowledgeAlertEvent,
  updateNamespace,
  updateNamespaceDedupPolicy,
  updateNamespaceEnabled,
  updateNamespaceMapping,
  updateUserGroup,
  type ApiAlertEvent,
  type ApiAlertState,
  type ApiCurrentAlertSummary,
  type ApiCurrentAlert,
  type ApiNamespace,
  type ApiNamespaceMessage,
  type ApiUser,
  type ApiUserGroup,
  type ApiUserRole,
  type CreateNamespaceRequest,
  type CreateStandardFieldRequest,
  type UpdateStandardFieldRequest,
  type DedupPolicy,
  type EventBuildRule,
  type EventBuildRuleStatus,
  type EventDedupStatus,
  type FieldRule,
  type NamespaceMessageTimeField,
  type StandardField,
} from './api';
import {
  stormBuckets,
  type NamespaceRow,
  type Severity,
  type StormBucket,
} from './mockData';
import {
  buildArrayItemJSONPathSuggestions,
  buildArrayPathSuggestions,
  buildRootJSONPathSuggestions,
  filterJSONPathSuggestions,
  getJSONValueAtPath,
  type JsonPathSuggestion,
} from './jsonPathSuggestions';
import { buildRouteHash, defaultRouteState, parseRouteHash, type NavKey, type RouteState } from './routeState';
import namespaceCreateIllustration from './assets/namespace-create-illustration.jpg';

const { Header, Content } = Layout;
const { Text, Title } = Typography;

const routeKeyPattern = /^[A-Za-z0-9][A-Za-z0-9._-]*$/;

interface JsonPathAutoCompleteProps {
  className?: string;
  data: JsonPathSuggestion[];
  emptyContent?: ReactNode;
  placeholder?: string;
  prefix?: ReactNode;
  renderItem?: (item: JsonPathSuggestion) => ReactNode;
  renderSelectedItem?: (item: JsonPathSuggestion) => string;
  showClear?: boolean;
  value?: string;
  onChange?: (value: string | number) => void;
  onFocus?: () => void;
  onSearch?: (value: string) => void;
  onSelect?: (item: string | number | JsonPathSuggestion) => void;
  onSelectWithObject?: boolean;
}

const JsonPathAutoComplete = AutoComplete as unknown as ComponentType<JsonPathAutoCompleteProps>;

type LokiSqlSuggestionKind = 'label' | 'label_value' | 'operator';

interface LokiSqlSuggestion {
  value: string;
  label: string;
  kind: LokiSqlSuggestionKind;
  detail?: string;
  cursorIndex?: number;
}

interface LokiSqlAutoCompleteProps {
  className?: string;
  data: LokiSqlSuggestion[];
  emptyContent?: ReactNode;
  placeholder?: string;
  prefix?: ReactNode;
  renderItem?: (item: LokiSqlSuggestion) => ReactNode;
  renderSelectedItem?: (item: LokiSqlSuggestion) => string;
  showClear?: boolean;
  value?: string;
  onChange?: (value: string | number) => void;
  onSearch?: (value: string) => void;
  onSelect?: (item: string | number | LokiSqlSuggestion) => void;
  onSelectWithObject?: boolean;
}

const LokiSqlAutoComplete = AutoComplete as unknown as ComponentType<LokiSqlAutoCompleteProps>;

type SystemFieldSelectOption = OptionProps;

const pageMeta: Record<NavKey, { title: string; subtitle: string }> = {
  overview: {
    title: '当前告警',
    subtitle: 'Namespace 级总体统计与当前需处理告警明细',
  },
  namespaces: {
    title: 'Namespace',
    subtitle: '',
  },
  'standard-fields': {
    title: '标准字库',
    subtitle: '统一字段定义，供 Namespace 字段映射使用',
  },
  alerts: {
    title: '告警事件',
    subtitle: '从 Loki 查询 AlertFlow 标准化后的事件日志',
  },
  storm: {
    title: '风暴治理',
    subtitle: '按 storm_key 观察告警风暴窗口和处置动作',
  },
  rules: {
    title: '策略配置',
    subtitle: '配置去重、聚合、升级、抑制和通知策略',
  },
  settings: {
    title: '系统设置',
    subtitle: '管理系统连接、存储和运行参数',
  },
};

const navItems = [
  { itemKey: 'overview', text: '当前告警' },
  { itemKey: 'namespaces', text: 'Namespace' },
  { itemKey: 'standard-fields', text: '标准字库' },
  { itemKey: 'alerts', text: '告警事件' },
  { itemKey: 'storm', text: '风暴治理' },
  { itemKey: 'rules', text: '策略配置' },
  { itemKey: 'settings', text: '系统设置' },
];

const severityColor: Record<Severity, 'red' | 'orange' | 'blue'> = {
  critical: 'red',
  warning: 'orange',
  info: 'blue',
};

const parseStatusMeta: Record<NamespaceMessageRow['parseStatus'], { text: string; color: 'green' | 'red' }> = {
  success: { text: '成功', color: 'green' },
  failed: { text: '失败', color: 'red' },
};

const eventMarkMeta: Record<EventDedupStatus, { text: string; color: 'green' | 'orange' | 'blue' }> = {
  first: { text: '首次', color: 'green' },
  duplicate: { text: '重复', color: 'orange' },
  resolved: { text: '恢复', color: 'blue' },
};

const mappingRuleStatusMeta: Record<EventBuildRuleStatus, { text: string; color: 'green' | 'red' | 'grey' }> = {
  valid: { text: '有效', color: 'green' },
  invalid: { text: '无效', color: 'red' },
  disabled: { text: '停用', color: 'grey' },
};

const fieldRuleSourceLabels: Record<FieldRule['type'], string> = {
  path: 'JSONPath',
  const: '固定值',
  system: '系统注入',
};

interface NamespaceFormState {
  displayName: string;
  key: string;
  description: string;
}

const defaultNamespaceForm: NamespaceFormState = {
  displayName: '',
  key: '',
  description: '',
};

interface LoginFormState {
  username: string;
  password: string;
}

const defaultLoginForm: LoginFormState = {
  username: 'admin',
  password: '',
};

interface UserFormState {
  username: string;
  displayName: string;
  role: ApiUserRole;
  password: string;
  groupIDs: number[];
}

const defaultUserForm: UserFormState = {
  username: '',
  displayName: '',
  role: 'viewer',
  password: '',
  groupIDs: [],
};

interface UserGroupFormState {
  name: string;
  displayName: string;
  description: string;
}

const defaultUserGroupForm: UserGroupFormState = {
  name: '',
  displayName: '',
  description: '',
};

interface NamespaceMessageRow {
  key: string;
  namespace: string;
  receivedAt: string;
  triggeredAt: string;
  endedAt: string;
  parseStatus: 'success' | 'failed';
  errorMessage?: string;
  eventBuildRuleId?: string;
  eventBuildRuleName?: string;
  dedupKey?: string;
  groupKey?: string;
  stormKey?: string;
  dedupStatus?: EventDedupStatus;
  duplicateCount: number;
  standardValues: Record<string, string>;
  raw: Record<string, unknown>;
}

interface AlertEventRow {
  key: string;
  id?: string;
  timestamp: string;
  receivedAt: string;
  namespace: string;
  provider: string;
  parseStatus: string;
  errorMessage?: string;
  dedupKey?: string;
  groupKey?: string;
  stormKey?: string;
  dedupStatus?: EventDedupStatus;
  duplicateCount: number;
  alertName: string;
  status: string;
  severity: string;
  instance: string;
  summary: string;
  eventBuildRuleId?: string;
  eventBuildRuleName?: string;
  fields: Record<string, string>;
  rawStored: boolean;
  raw: Record<string, unknown>;
  acknowledged: boolean;
  acknowledgedByUserId?: number;
  acknowledgedByName?: string;
  acknowledgedAt?: string;
}

interface CurrentAlertRow {
  key: string;
  namespace: string;
  dedupKey: string;
  status: string;
  acknowledged: boolean;
  acknowledgedByUserId?: number;
  acknowledgedByName?: string;
  acknowledgedAt?: string;
  lastEventAt: string;
  provider: string;
  parseStatus: string;
  eventBuildRuleId?: string;
  eventBuildRuleName?: string;
  groupKey?: string;
  stormKey?: string;
  dedupStatus?: EventDedupStatus;
  duplicateCount: number;
  alertName: string;
  alertStatus: string;
  severity: string;
  instance: string;
  summary: string;
  fields: Record<string, string>;
}

interface AlertEventFilters {
  lokiSqlQuery: string;
  namespace: string;
  status: string;
  severity: string;
  parseStatus: string;
  timeWindow: AlertEventTimeWindow;
  limit: AlertEventLimit;
}

interface AlertEventsSeed {
  namespace: string;
  lokiSqlQuery: string;
}

type AlertEventTimeWindow = '1h' | '6h' | '24h' | '7d';
type AlertEventLimit = 50 | 100 | 200 | 500;

interface CurrentAlertFilters {
  namespace: string;
}

interface CurrentAlertNamespaceChartDatum {
  namespace: string;
  metric: string;
  count: number;
}

const defaultAlertEventConditions = {
  namespace: '',
  status: '',
  severity: '',
  parseStatus: '',
  timeWindow: '24h' as AlertEventTimeWindow,
};

const defaultAlertEventFilters: AlertEventFilters = {
  lokiSqlQuery: '',
  ...defaultAlertEventConditions,
  limit: 100,
};

const emptyCurrentAlertSummary: ApiCurrentAlertSummary = {
  total: 0,
  success: 0,
  failed: 0,
  firing: 0,
  resolved: 0,
  namespaces: [],
};

const messageDisplayFieldKeys = ['alert_name', 'status', 'severity', 'labels.instance', 'summary'];

const defaultNamespaceKeyTemplates: NonNullable<ApiNamespace['key_templates']> = {
  dedup_key: '{{ namespace }}|{{ alert_name }}|{{ labels.instance }}',
  group_key: '{{ namespace }}|{{ alert_name }}',
  storm_key: '{{ namespace }}|{{ severity }}',
};

const defaultDedupPolicy: DedupPolicy = {
  enabled: true,
  window_seconds: 600,
  reset_on_resolved: true,
};

const defaultDedupFieldKeys = ['namespace', 'alert_name', 'labels.instance'];

const commonDedupFieldOptions = [
  { key: 'namespace', label: 'Namespace' },
  { key: 'fingerprint', label: '告警指纹' },
  { key: 'alert_name', label: '名称' },
  { key: 'labels.instance', label: '实例' },
  { key: 'labels.service', label: '服务' },
  { key: 'severity', label: '等级' },
  { key: 'status', label: '状态' },
  { key: 'provider', label: '来源' },
];

const alertEventTimeWindowHours: Record<AlertEventTimeWindow, number> = {
  '1h': 1,
  '6h': 6,
  '24h': 24,
  '7d': 24 * 7,
};

const messageTimeLabels: Record<NamespaceMessageTimeField, string> = {
  received_at: '接收时间',
  triggered_at: '触发时间',
  ended_at: '恢复时间',
};

const commonArrayPathSuggestions: JsonPathSuggestion[] = [
  { value: '$.alerts', label: '$.alerts', kind: 'array', sample: '常用' },
  { value: '$.events', label: '$.events', kind: 'array', sample: '常用' },
  { value: '$.data', label: '$.data', kind: 'array', sample: '常用' },
  { value: '$.items', label: '$.items', kind: 'array', sample: '常用' },
];

const stormColumns = [
  {
    title: 'Storm Key',
    dataIndex: 'stormKey',
    render: (_: string, row: StormBucket) => (
      <Space vertical spacing={2} align="start">
        <Text strong>{row.stormKey}</Text>
        <Text type="tertiary" size="small">
          {row.namespace} / {row.window}
        </Text>
      </Space>
    ),
  },
  {
    title: '等级',
    dataIndex: 'severity',
    width: 100,
    render: (value: Severity) => <Tag color={severityColor[value]}>{value}</Tag>,
  },
  {
    title: '数量',
    dataIndex: 'count',
    width: 90,
  },
  {
    title: '动作',
    dataIndex: 'action',
    width: 180,
  },
];

const alertEventColumns = [
  {
    title: '时间',
    dataIndex: 'timestamp',
    width: 168,
    render: (value: string) => <Text className="message-time-cell" type="tertiary">{value}</Text>,
  },
  {
    title: 'Namespace',
    dataIndex: 'namespace',
    width: 132,
    render: (value: string) => <Tag color="light-blue">{value || '-'}</Tag>,
  },
  {
    title: '名称',
    dataIndex: 'alertName',
    width: 180,
    render: (value: string, row: AlertEventRow) => (
      <Space className="alert-event-name-cell" vertical spacing={2} align="start">
        <Text strong ellipsis={{ showTooltip: true }}>{value || '-'}</Text>
        {row.eventBuildRuleName || row.eventBuildRuleId ? (
          <Text type="tertiary" size="small" ellipsis={{ showTooltip: true }}>
            {row.eventBuildRuleName || row.eventBuildRuleId}
          </Text>
        ) : null}
      </Space>
    ),
  },
  {
    title: '状态',
    dataIndex: 'status',
    width: 100,
    render: (value: string) => renderAlertEventStatus(value),
  },
  {
    title: '标记',
    dataIndex: 'dedupStatus',
    width: 112,
    render: (_: string, row: AlertEventRow) => renderEventMark(row.dedupStatus, row.duplicateCount),
  },
  {
    title: '认领',
    dataIndex: 'acknowledged',
    width: 126,
    render: (_: boolean, row: AlertEventRow) => renderAlertEventAcknowledgement(row),
  },
  {
    title: '等级',
    dataIndex: 'severity',
    width: 100,
    render: (value: string) => renderAlertEventSeverity(value),
  },
  {
    title: '实例',
    dataIndex: 'instance',
    width: 170,
    render: (value: string) => <Text ellipsis={{ showTooltip: true }}>{value || '-'}</Text>,
  },
  {
    title: '摘要',
    dataIndex: 'summary',
    render: (value: string) => <Text ellipsis={{ showTooltip: true }}>{value || '-'}</Text>,
  },
  {
    title: '解析',
    dataIndex: 'parseStatus',
    width: 160,
    render: (_: string, row: AlertEventRow) => renderAlertEventParseStatus(row),
  },
];

function buildCurrentAlertColumns(onOpenAlertEvents: (seed: AlertEventsSeed) => void) {
  return [
    {
      title: '名称',
      dataIndex: 'alertName',
      width: 210,
      render: (value: string, row: CurrentAlertRow) => (
        <Space className="current-alert-name-cell" vertical spacing={2} align="start">
          <Text strong ellipsis={{ showTooltip: true }}>{value || '-'}</Text>
          {row.summary ? (
            <Text type="tertiary" size="small" ellipsis={{ showTooltip: true }}>
              {row.summary}
            </Text>
          ) : null}
        </Space>
      ),
    },
    {
      title: 'Namespace',
      dataIndex: 'namespace',
      width: 112,
      render: (value: string) => <Tag color="light-blue">{value || '-'}</Tag>,
    },
    {
      title: '等级',
      dataIndex: 'severity',
      width: 92,
      render: (value: string) => renderAlertEventSeverity(value),
    },
    {
      title: '状态',
      dataIndex: 'alertStatus',
      width: 92,
      render: (value: string, row: CurrentAlertRow) => renderCurrentAlertStatus(value, row.status),
    },
    {
      title: '标记',
      dataIndex: 'dedupStatus',
      width: 96,
      render: (_: string, row: CurrentAlertRow) => renderEventMark(row.dedupStatus, row.duplicateCount),
    },
    {
      title: '认领',
      dataIndex: 'acknowledged',
      width: 104,
      render: (_: boolean, row: CurrentAlertRow) => renderAlertEventAcknowledgement(row),
    },
    {
      title: '实例',
      dataIndex: 'instance',
      width: 160,
      render: (value: string) => <Text ellipsis={{ showTooltip: true }}>{value || '-'}</Text>,
    },
    {
      title: '最近接收',
      dataIndex: 'lastEventAt',
      width: 152,
      render: (value: string) => <Text className="message-time-cell" type="tertiary">{value || '-'}</Text>,
    },
    {
      title: '操作',
      dataIndex: 'action',
      width: 96,
      render: (_: string, row: CurrentAlertRow) => (
        <Button
          size="small"
          icon={<IconSearch />}
          onClick={(event: ReactMouseEvent) => {
            event.stopPropagation();
            onOpenAlertEvents(buildCurrentAlertEventsSeed(row));
          }}
        >
          查看事件
        </Button>
      ),
    },
  ];
}

function buildNamespaceMessageColumns(
  fields: StandardField[],
  messageTimeField: NamespaceMessageTimeField,
  availableMessageTimeFields: NamespaceMessageTimeField[],
  toggleMessageTimeField: () => void,
  messagesRefreshing: boolean,
): Array<Record<string, unknown>> {
  const timeTitle = messageTimeLabels[messageTimeField];
  const currentIndex = availableMessageTimeFields.indexOf(messageTimeField);
  const nextTimeField = availableMessageTimeFields[(currentIndex + 1) % availableMessageTimeFields.length] ?? 'received_at';
  const nextTimeTitle = messageTimeLabels[nextTimeField];
  const canSwitchTimeField = availableMessageTimeFields.length > 1;
  const timeToggleTitle = canSwitchTimeField ? `按${nextTimeTitle}排序` : '未映射 starts_at 或 ends_at，无法切换排序时间';
  return [
    {
      title: (
        <Space className="message-time-title" spacing={4}>
          <span>{timeTitle}</span>
          <Button
            aria-label={timeToggleTitle}
            className="message-time-toggle-button"
            icon={<IconChevronUpDown />}
            loading={messagesRefreshing}
            size="small"
            theme="borderless"
            title={timeToggleTitle}
            disabled={!canSwitchTimeField}
            onClick={toggleMessageTimeField}
          />
        </Space>
      ),
      dataIndex: messageTimeField === 'ended_at' ? 'endedAt' : messageTimeField === 'triggered_at' ? 'triggeredAt' : 'receivedAt',
      width: 168,
      render: (value: string) => <Text className="message-time-cell" type="tertiary">{value || '-'}</Text>,
    },
    {
      title: '命中规则',
      dataIndex: 'eventBuildRuleName',
      width: 144,
      render: (_: string, row: NamespaceMessageRow) => renderMessageRule(row),
    },
    {
      title: '标记',
      dataIndex: 'dedupStatus',
      width: 112,
      render: (_: string, row: NamespaceMessageRow) => renderEventMark(row.dedupStatus, row.duplicateCount),
    },
    ...fields.map((field) => ({
      title: field.display_name,
      dataIndex: field.key,
      render: (_: string, row: NamespaceMessageRow) => renderStandardValue(field, row.standardValues[field.key]),
    })),
    {
      title: '解析',
      dataIndex: 'parseStatus',
      width: 184,
      render: (_: NamespaceMessageRow['parseStatus'], row: NamespaceMessageRow) => renderParseStatus(row),
    },
  ];
}

function renderMessageRule(row: NamespaceMessageRow) {
  const ruleName = row.eventBuildRuleName || row.eventBuildRuleId;
  if (!ruleName) {
    return <Text type="tertiary">-</Text>;
  }
  return (
    <Space className="message-rule-cell" vertical spacing={2} align="start">
      <Text strong ellipsis={{ showTooltip: true }}>
        {ruleName}
      </Text>
      {row.eventBuildRuleId && row.eventBuildRuleId !== ruleName ? (
        <Text code size="small" ellipsis={{ showTooltip: true }}>
          {row.eventBuildRuleId}
        </Text>
      ) : null}
    </Space>
  );
}

function renderParseStatus(row: NamespaceMessageRow) {
  const meta = parseStatusMeta[row.parseStatus];
  return (
    <Space className="message-parse-cell" vertical spacing={2} align="start">
      <Tag color={meta.color}>{meta.text}</Tag>
      {row.parseStatus === 'failed' && row.errorMessage ? (
        <Text className="message-parse-error" type="danger" size="small" ellipsis={{ showTooltip: true }}>
          {row.errorMessage}
        </Text>
      ) : null}
    </Space>
  );
}

function renderEventMark(status?: EventDedupStatus, duplicateCount = 0) {
  if (!status) {
    return <Text type="tertiary">-</Text>;
  }
  const meta = eventMarkMeta[status];
  return (
    <Space className="event-mark-cell" spacing={4}>
      <Tag color={meta.color}>{meta.text}</Tag>
      {status === 'duplicate' && duplicateCount > 1 ? (
        <Text type="tertiary" size="small">
          x{duplicateCount}
        </Text>
      ) : null}
    </Space>
  );
}

function renderStandardValue(field: StandardField, value?: string) {
  if (!value) {
    return <Text type="tertiary">-</Text>;
  }
  if (field.key === 'status') {
    return <Tag color={value === 'firing' ? 'red' : 'green'}>{value}</Tag>;
  }
  if (field.key === 'severity') {
    return <Tag color={value === 'critical' ? 'red' : value === 'warning' ? 'orange' : 'blue'}>{value}</Tag>;
  }
  return (
    <Text ellipsis={{ showTooltip: true }}>
      {value}
    </Text>
  );
}

function renderCurrentAlertStatus(value: string, currentStatus: string) {
  const display = value || (currentStatus === 'resolved' ? 'resolved' : currentStatus || '');
  if (!display) {
    return <Text type="tertiary">-</Text>;
  }
  return (
    <Tag color={display === 'firing' || currentStatus === 'active' ? 'red' : display === 'resolved' || currentStatus === 'resolved' ? 'green' : 'grey'}>
      {display}
    </Tag>
  );
}

function renderAlertEventStatus(value: string) {
  if (!value) {
    return <Text type="tertiary">-</Text>;
  }
  return <Tag color={value === 'firing' ? 'red' : value === 'resolved' ? 'green' : 'grey'}>{value}</Tag>;
}

function renderAlertEventSeverity(value: string) {
  if (!value) {
    return <Text type="tertiary">-</Text>;
  }
  return <Tag color={value === 'critical' ? 'red' : value === 'warning' ? 'orange' : 'blue'}>{value}</Tag>;
}

function renderAlertEventAcknowledgement(row: { acknowledged: boolean; acknowledgedByName?: string }) {
  if (!row.acknowledged) {
    return <Tag color="grey">未认领</Tag>;
  }
  return (
    <Space vertical spacing={2} align="start">
      <Tag color="green">已认领</Tag>
      <Text type="tertiary" size="small" ellipsis={{ showTooltip: true }}>
        {row.acknowledgedByName || '-'}
      </Text>
    </Space>
  );
}

function renderAlertEventParseStatus(row: AlertEventRow) {
  const meta = row.parseStatus === 'failed'
    ? { text: '失败', color: 'red' as const }
    : { text: row.parseStatus === 'success' ? '成功' : row.parseStatus || '-', color: row.parseStatus === 'success' ? 'green' as const : 'grey' as const };
  return (
    <Space className="message-parse-cell" vertical spacing={2} align="start">
      <Tag color={meta.color}>{meta.text}</Tag>
      {row.errorMessage ? (
        <Text className="message-parse-error" type="danger" size="small" ellipsis={{ showTooltip: true }}>
          {row.errorMessage}
        </Text>
      ) : null}
    </Space>
  );
}

function buildStandardFieldColumns(onEdit: (field: StandardField) => void, onDelete: (key: string) => void, deletingKey: string | null) {
  return [
    {
      title: '字段',
      dataIndex: 'key',
      width: 220,
      render: (value: string) => <Text code>{value}</Text>,
    },
    {
      title: '名称',
      dataIndex: 'display_name',
      width: 140,
    },
    {
      title: '描述',
      dataIndex: 'description',
      render: (value: string) => (
        <Text type="tertiary" ellipsis={{ showTooltip: true }}>
          {value}
        </Text>
      ),
    },
    {
      title: '类型',
      dataIndex: 'data_type',
      width: 100,
      render: (value: string) => <Tag>{value}</Tag>,
    },
    {
      title: '属性',
      dataIndex: 'required',
      width: 140,
      render: (_: boolean, row: StandardField) => (
        <Space spacing={6}>
          {row.required ? <Tag color="red">必填</Tag> : <Tag>可选</Tag>}
          {row.builtin ? <Tag color="blue">内置</Tag> : null}
          {row.system ? <Tag color="light-blue">系统</Tag> : null}
        </Space>
      ),
    },
    {
      title: '操作',
      width: 120,
      render: (_: unknown, row: StandardField) => {
        if (row.builtin) {
          return null;
        }
        return (
          <Space spacing={4}>
            <Button size="small" theme="borderless" icon={<IconEdit />} onClick={() => onEdit(row)} />
            <Button
              size="small"
              theme="borderless"
              type="danger"
              icon={<IconDelete />}
              loading={deletingKey === row.key}
              onClick={() => onDelete(row.key)}
            />
          </Space>
        );
      },
    },
  ];
}

function MetricCard(props: {
  title: string;
  value: string;
  trend: string;
  icon: ReactNode;
  tone: 'red' | 'orange' | 'green' | 'blue';
}) {
  return (
    <Card bodyStyle={{ padding: 18 }} className={`metric-card metric-${props.tone}`} bordered>
      <div className="metric-card__top">
        <span className="metric-card__icon">{props.icon}</span>
        <Text type="tertiary">{props.title}</Text>
      </div>
      <div className="metric-card__value">{props.value}</div>
      <Text size="small" type="tertiary">
        {props.trend}
      </Text>
    </Card>
  );
}

function NamespaceActionMenu(props: {
  row: NamespaceRow;
  isDeleting: boolean;
  onCopy: (route: string) => void | Promise<void>;
  onDelete: (row: NamespaceRow) => void;
  onEdit: (row: NamespaceRow) => void;
  onView: (key: string) => void;
}) {
  return (
    <Dropdown
      trigger="click"
      position="bottomRight"
      render={
        <Dropdown.Menu>
          <Dropdown.Item icon={<IconCopy />} onClick={() => void props.onCopy(props.row.route)}>
            复制
          </Dropdown.Item>
          <Dropdown.Item icon={<IconEyeOpened />} onClick={() => props.onView(props.row.key)}>
            查看
          </Dropdown.Item>
          <Dropdown.Item icon={<IconEdit />} onClick={() => props.onEdit(props.row)}>
            编辑
          </Dropdown.Item>
          <Dropdown.Item
            disabled={props.isDeleting}
            icon={<IconDelete />}
            type="danger"
            onClick={() => props.onDelete(props.row)}
          >
            删除
          </Dropdown.Item>
        </Dropdown.Menu>
      }
    >
      <Button
        aria-label={`${props.row.displayName} 更多操作`}
        icon={<IconMore rotate={90} />}
        size="small"
        theme="borderless"
      />
    </Dropdown>
  );
}

function namespaceToRow(item: ApiNamespace): NamespaceRow {
  const key = item.key || item.name;
  const eventBuildRules = item.event_build_rules ?? [];
  const activeRule = eventBuildRules.find((rule) => rule.enabled) ?? eventBuildRules[0];
  const mappingCount = activeRule ? Object.keys(eventBuildRuleMapping(activeRule)).length : Object.keys(item.mapping ?? {}).length;
  const status = activeRule ? mappingRuleStatusMeta[getRuleStatus(activeRule)]?.text ?? activeRule.status : '未配置';
  const keyTemplates = { ...defaultNamespaceKeyTemplates, ...(item.key_templates ?? {}) };
  const dedupPolicy = getNamespaceDedupPolicy(item.dedup_policy);
  return {
    key,
    name: key,
    displayName: item.display_name || key,
    description: item.description || '',
    provider: item.provider,
    enabled: item.enabled ?? true,
    arrayPath: item.array_path ?? '',
    source: item.provider,
    mappingVersion: activeRule ? `${status} · ${mappingCount} 字段` : '未配置',
    mapping: item.mapping ?? {},
    eventBuildRules,
    keyTemplates,
    dedupPolicy,
    route: item.webhook_route,
    received: item.received_today ?? 0,
    failed: item.failed_today ?? 0,
    active: 0,
    stormRate: `0 / ${formatDedupWindow(dedupPolicy.window_seconds)}`,
  };
}

function buildNamespacePayload(form: NamespaceFormState): CreateNamespaceRequest {
  return {
    key: form.key.trim(),
    display_name: form.displayName.trim(),
    description: form.description.trim(),
  };
}

function validateNamespaceForm(form: NamespaceFormState): string | undefined {
  if (!form.displayName.trim()) {
    return '显示名称不能为空';
  }
  if (!form.description.trim()) {
    return '描述不能为空';
  }
  if (!routeKeyPattern.test(form.key.trim())) {
    return 'Namespace 只能使用字母、数字、点、下划线或中划线，并且必须以字母或数字开头';
  }
  return undefined;
}

function buildWebhookURL(route: string): string {
  const url = new URL(route, window.location.origin);
  if (url.port === '5173') {
    url.port = '8080';
  }
  return url.toString();
}

async function copyTextToClipboard(text: string): Promise<boolean> {
  if (navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // Fall through to the textarea path for IP-based HTTP access and denied permissions.
    }
  }

  const textarea = document.createElement('textarea');
  const activeElement = document.activeElement instanceof HTMLElement ? document.activeElement : null;
  textarea.value = text;
  textarea.setAttribute('readonly', '');
  textarea.style.position = 'fixed';
  textarea.style.top = '0';
  textarea.style.left = '0';
  textarea.style.width = '1px';
  textarea.style.height = '1px';
  textarea.style.opacity = '0';
  textarea.style.pointerEvents = 'none';
  document.body.appendChild(textarea);
  textarea.focus();
  textarea.select();
  textarea.setSelectionRange(0, textarea.value.length);

  try {
    return document.execCommand('copy');
  } catch {
    return false;
  } finally {
    textarea.remove();
    if (activeElement && document.contains(activeElement)) {
      activeElement.focus({ preventScroll: true });
    }
  }
}

function apiMessageToRow(item: ApiNamespaceMessage): NamespaceMessageRow {
  return {
    key: String(item.id),
    namespace: item.namespace,
    receivedAt: formatTime(item.received_at),
    triggeredAt: formatTime(item.triggered_at ?? item.standard_values?.starts_at ?? ''),
    endedAt: formatTime(item.ended_at ?? item.standard_values?.ends_at ?? ''),
    parseStatus: item.parse_status,
    errorMessage: item.error_message,
    eventBuildRuleId: item.event_build_rule_id,
    eventBuildRuleName: item.event_build_rule_name,
    dedupKey: item.dedup_key,
    groupKey: item.group_key,
    stormKey: item.storm_key,
    dedupStatus: item.dedup_status,
    duplicateCount: item.duplicate_count ?? 0,
    standardValues: item.standard_values ?? {},
    raw: item.raw ?? {},
  };
}

function apiAlertEventToRow(item: ApiAlertEvent): AlertEventRow {
  const timestamp = formatTime(item.timestamp);
  const fields = item.fields ?? {};
  return {
    key: `${item.timestamp}:${item.id || item.alert_name || item.namespace}`,
    id: item.id,
    timestamp,
    receivedAt: item.received_at ?? item.timestamp,
    namespace: item.namespace,
    provider: item.provider,
    parseStatus: item.parse_status,
    errorMessage: item.error_message,
    alertName: item.alert_name || fields.alert_name || '',
    status: item.status || fields.status || '',
    severity: item.severity || fields.severity || '',
    instance: item.instance || fields['labels.instance'] || '',
    summary: item.summary || fields.summary || '',
    eventBuildRuleId: item.event_build_rule_id,
    eventBuildRuleName: item.event_build_rule_name,
    dedupKey: item.dedup_key,
    groupKey: item.group_key,
    stormKey: item.storm_key,
    dedupStatus: item.dedup_status,
    duplicateCount: item.duplicate_count ?? 0,
    fields,
    rawStored: item.raw_stored ?? (Object.keys(item.raw ?? {}).length > 0),
    raw: item.raw ?? {},
    acknowledged: item.acknowledged ?? false,
    acknowledgedByUserId: item.acknowledged_by_user_id,
    acknowledgedByName: item.acknowledged_by_name,
    acknowledgedAt: item.acknowledged_at ? formatTime(item.acknowledged_at) : undefined,
  };
}

function apiCurrentAlertToRow(item: ApiCurrentAlert): CurrentAlertRow {
  const fields = item.fields ?? {};
  return {
    key: `${item.namespace}:${item.dedup_key}`,
    namespace: item.namespace,
    dedupKey: item.dedup_key,
    status: item.status || 'active',
    acknowledged: item.acknowledged ?? false,
    acknowledgedByUserId: item.acknowledged_by_user_id,
    acknowledgedByName: item.acknowledged_by_name,
    acknowledgedAt: item.acknowledged_at ? formatTime(item.acknowledged_at) : undefined,
    lastEventAt: formatTime(item.last_event_at),
    provider: item.provider || '',
    parseStatus: item.parse_status || '',
    eventBuildRuleId: item.event_build_rule_id,
    eventBuildRuleName: item.event_build_rule_name,
    groupKey: item.group_key,
    stormKey: item.storm_key,
    dedupStatus: item.dedup_status,
    duplicateCount: item.duplicate_count ?? 0,
    alertName: item.alert_name || fields.alert_name || '',
    alertStatus: item.alert_status || fields.status || '',
    severity: item.severity || fields.severity || '',
    instance: item.instance || fields['labels.instance'] || '',
    summary: item.summary || fields.summary || '',
    fields,
  };
}

function formatAlertEventDetailId(id?: string) {
  if (!id) {
    return null;
  }
  const numericId = Number(id);
  if (/^\d+$/.test(id) && Number.isSafeInteger(numericId)) {
    return numericId;
  }
  return id;
}

function buildCurrentAlertDetailFields(row: CurrentAlertRow) {
  return {
    namespace: row.namespace,
    provider: row.provider || null,
    parse_status: row.parseStatus || null,
    rule_id: row.eventBuildRuleId || null,
    rule_name: row.eventBuildRuleName || null,
    dedup_key: row.dedupKey,
    group_key: row.groupKey || null,
    storm_key: row.stormKey || null,
    status: row.status,
    alert_status: row.alertStatus || null,
    dedup_status: row.dedupStatus || null,
    duplicate_count: row.duplicateCount,
    acknowledged: row.acknowledged,
    acknowledged_by_user_id: row.acknowledgedByUserId || null,
    acknowledged_by_name: row.acknowledgedByName || null,
    acknowledged_at: row.acknowledgedAt || null,
    last_event_at: row.lastEventAt,
    fields: row.fields,
  };
}

function buildAlertEventDetailFields(row: AlertEventRow) {
  return {
    id: formatAlertEventDetailId(row.id),
    received_at: row.receivedAt,
    namespace: row.namespace,
    provider: row.provider,
    parse_status: row.parseStatus,
    ...(row.errorMessage ? { error_message: row.errorMessage } : {}),
    rule_id: row.eventBuildRuleId || null,
    rule_name: row.eventBuildRuleName || null,
    dedup_key: row.dedupKey || null,
    group_key: row.groupKey || null,
    storm_key: row.stormKey || null,
    dedup_status: row.dedupStatus || null,
    duplicate_count: row.duplicateCount,
    acknowledged: row.acknowledged,
    acknowledged_by_user_id: row.acknowledgedByUserId || null,
    acknowledged_by_name: row.acknowledgedByName || null,
    acknowledged_at: row.acknowledgedAt || null,
    fields: row.fields,
  };
}

function applyAlertStateToCurrentAlertRow(row: CurrentAlertRow, state: ApiAlertState): CurrentAlertRow {
  if (row.namespace !== state.namespace || row.dedupKey !== state.dedup_key) {
    return row;
  }
  return {
    ...row,
    status: state.status,
    acknowledged: state.acknowledged,
    acknowledgedByUserId: state.acknowledged_by_user_id,
    acknowledgedByName: state.acknowledged_by_name,
    acknowledgedAt: state.acknowledged_at ? formatTime(state.acknowledged_at) : undefined,
  };
}

function applyAlertStateToRow(row: AlertEventRow, state: ApiAlertState): AlertEventRow {
  if (row.namespace !== state.namespace || row.dedupKey !== state.dedup_key) {
    return row;
  }
  return {
    ...row,
    acknowledged: state.acknowledged,
    acknowledgedByUserId: state.acknowledged_by_user_id,
    acknowledgedByName: state.acknowledged_by_name,
    acknowledgedAt: state.acknowledged_at ? formatTime(state.acknowledged_at) : undefined,
  };
}

function buildAlertEventTimeRange(timeWindow: AlertEventTimeWindow): { start: string; end: string } {
  const end = new Date();
  const start = new Date(end.getTime() - alertEventTimeWindowHours[timeWindow] * 60 * 60 * 1000);
  return {
    start: start.toISOString(),
    end: end.toISOString(),
  };
}

function validateLokiSqlQuery(query: string): string {
  const value = query.trim();
  if (!value) {
    return '';
  }
  const stack: string[] = [];
  let inString = false;
  let escaped = false;
  const closingPairs: Record<string, string> = {
    '}': '{',
    ']': '[',
    ')': '(',
  };

  for (const char of value) {
    if (inString) {
      if (escaped) {
        escaped = false;
        continue;
      }
      if (char === '\\') {
        escaped = true;
        continue;
      }
      if (char === '"') {
        inString = false;
      }
      continue;
    }

    if (char === '"') {
      inString = true;
      continue;
    }
    if (char === '{' || char === '[' || char === '(') {
      stack.push(char);
      continue;
    }
    if (char === '}' || char === ']' || char === ')') {
      const expected = closingPairs[char];
      if (stack[stack.length - 1] !== expected) {
        return `LokiSQL 语法错误：多余的 ${char}`;
      }
      stack.pop();
    }
  }

  if (inString) {
    return 'LokiSQL 语法错误：字符串缺少结束引号';
  }
  if (stack.length > 0) {
    return `LokiSQL 语法错误：${stack[stack.length - 1]} 缺少对应闭合符`;
  }
  return '';
}

function normalizeLokiSqlQuery(query: string): string {
  const value = query.trim();
  if (!value || value.startsWith('(')) {
    return value;
  }

  const pipeIndex = value.indexOf('|');
  const selector = pipeIndex === -1 ? value : value.slice(0, pipeIndex).trim();
  const suffix = pipeIndex === -1 ? '' : value.slice(pipeIndex).trim();
  if (!selector) {
    return suffix ? `{} ${suffix}` : '{}';
  }
  if (selector.startsWith('{')) {
    const normalizedSelector = closeUnclosedLokiSelector(selector);
    return suffix ? `${normalizedSelector} ${suffix}` : normalizedSelector;
  }
  if (!isBareLokiLabelMatcher(selector)) {
    return value;
  }
  return suffix ? `{${selector}} ${suffix}` : `{${selector}}`;
}

function escapeLokiSqlString(value: string): string {
  return value.replace(/\\/g, '\\\\').replace(/"/g, '\\"');
}

function buildNamespaceAlertEventsSeed(namespaceKey: string): AlertEventsSeed {
  return {
    namespace: namespaceKey,
    lokiSqlQuery: '',
  };
}

function buildCurrentAlertEventsSeed(row: CurrentAlertRow): AlertEventsSeed {
  const namespace = row.namespace.trim();
  const selector = namespace
    ? `app="alertflow",namespace="${escapeLokiSqlString(namespace)}"`
    : 'app="alertflow"';
  const dedupKey = row.dedupKey.trim();
  if (dedupKey) {
    return {
      namespace,
      lokiSqlQuery: `${selector} | json | dedup_key="${escapeLokiSqlString(dedupKey)}"`,
    };
  }
  const fingerprint = row.fields.fingerprint?.trim() ?? '';
  if (fingerprint) {
    return {
      namespace,
      lokiSqlQuery: `${selector} | json | fields_fingerprint="${escapeLokiSqlString(fingerprint)}"`,
    };
  }
  return {
    namespace,
    lokiSqlQuery: selector,
  };
}

function isBareLokiLabelMatcher(value: string): boolean {
  const matcher = String.raw`[A-Za-z_][A-Za-z0-9_.-]*\s*(=~|=|!=|!~)\s*"[^"]*"`;
  return new RegExp(`^${matcher}(\\s*,\\s*${matcher})*$`).test(value.trim());
}

function closeUnclosedLokiSelector(query: string): string {
  const suffixWhitespace = query.match(/\s*$/)?.[0] ?? '';
  const value = query.slice(0, query.length - suffixWhitespace.length);
  const lastOpen = value.lastIndexOf('{');
  const lastClose = value.lastIndexOf('}');
  if (lastOpen >= 0 && lastOpen > lastClose) {
    const selectorBody = value.slice(lastOpen + 1);
    if (isBareLokiLabelMatcher(selectorBody)) {
      return `${value}}${suffixWhitespace}`;
    }
    return query;
  }
  if (isBareLokiLabelMatcher(value)) {
    return `{${value}}${suffixWhitespace}`;
  }
  return query;
}

interface LokiSqlCompletionContext {
  kind: LokiSqlSuggestionKind;
  label?: string;
  prefix: string;
  replaceStart: number;
  replaceEnd: number;
}

const staticLokiSqlOperatorSuggestions = [
  { label: '| json', insert: '| json' },
  { label: '| line_format', insert: '| line_format ' },
  { label: '| label_format', insert: '| label_format ' },
  { label: '|= ""', insert: '|= ""' },
  { label: '|~ ""', insert: '|~ ""' },
  { label: '!= ""', insert: '!= ""' },
  { label: '!~ ""', insert: '!~ ""' },
];

function clampTextCursorIndex(value: string, cursorIndex: number): number {
  if (!Number.isFinite(cursorIndex)) {
    return value.length;
  }
  return Math.max(0, Math.min(value.length, cursorIndex));
}

function getTextInputCursorIndex(event: ReactSyntheticEvent): number | null {
  const target = event.target;
  if (target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement) {
    return target.selectionStart ?? target.value.length;
  }
  return null;
}

function getLokiSqlCompletionContext(query: string, cursorIndex = query.length): LokiSqlCompletionContext | null {
  cursorIndex = clampTextCursorIndex(query, cursorIndex);
  const before = query.slice(0, cursorIndex);
  const after = query.slice(cursorIndex);
  if (before.trim() === '') {
    return {
      kind: 'label',
      prefix: '',
      replaceStart: cursorIndex,
      replaceEnd: cursorIndex,
    };
  }

  const labelValueMatch = before.match(/(^|[{\s,])([A-Za-z_][A-Za-z0-9_.-]*)\s*(=~|=|!=|!~)\s*"([^"]*)$/);
  if (labelValueMatch) {
    const prefix = labelValueMatch[4] ?? '';
    const valueTailMatch = after.match(/^[^",|}]*"/);
    const valueTailLength = valueTailMatch?.[0].length ?? 0;
    return {
      kind: 'label_value',
      label: labelValueMatch[2],
      prefix,
      replaceStart: cursorIndex - prefix.length,
      replaceEnd: cursorIndex + valueTailLength,
    };
  }

  const operatorMatch = before.match(/(^|\s)(\|[A-Za-z_]*)$/);
  if (operatorMatch) {
    const prefix = operatorMatch[2] ?? '';
    const operatorTailMatch = after.match(/^[A-Za-z_]*/);
    return {
      kind: 'operator',
      prefix,
      replaceStart: cursorIndex - prefix.length,
      replaceEnd: cursorIndex + (operatorTailMatch?.[0].length ?? 0),
    };
  }

  const labelMatch = before.match(/(^|[{\s,])([A-Za-z_][A-Za-z0-9_.-]*)$/);
  if (labelMatch) {
    const prefix = labelMatch[2] ?? '';
    const labelTailMatch = after.match(/^[A-Za-z0-9_.-]*/);
    return {
      kind: 'label',
      prefix,
      replaceStart: cursorIndex - prefix.length,
      replaceEnd: cursorIndex + (labelTailMatch?.[0].length ?? 0),
    };
  }

  if (/(^|[{\s,])$/.test(before)) {
    return {
      kind: 'label',
      prefix: '',
      replaceStart: cursorIndex,
      replaceEnd: cursorIndex,
    };
  }

  return null;
}

function buildLokiSqlSuggestionItems(query: string, context: LokiSqlCompletionContext, items: string[]): LokiSqlSuggestion[] {
  if (context.kind === 'operator') {
    const normalizedPrefix = context.prefix.trim();
    return staticLokiSqlOperatorSuggestions
      .filter((item) => item.label.startsWith(normalizedPrefix))
      .map((item) => ({
        value: replaceRange(query, context.replaceStart, context.replaceEnd, item.insert),
        label: item.label,
        kind: 'operator',
        detail: '操作符',
        cursorIndex: context.replaceStart + item.insert.length,
      }));
  }

  const uniqueItems = Array.from(new Set(items)).filter(Boolean);
  return uniqueItems.map((item) => {
    if (context.kind === 'label_value') {
      return {
        value: replaceRange(query, context.replaceStart, context.replaceEnd, `${item}"`),
        label: item,
        kind: 'label_value',
        detail: context.label,
        cursorIndex: context.replaceStart + `${item}"`.length,
      };
    }

    const replacement = `${item}="`;
    return {
      value: replaceRange(query, context.replaceStart, context.replaceEnd, replacement),
      label: item,
      kind: 'label',
      detail: 'Label',
      cursorIndex: context.replaceStart + replacement.length,
    };
  });
}

function replaceRange(value: string, start: number, end: number, replacement: string): string {
  return `${value.slice(0, start)}${replacement}${value.slice(end)}`;
}

function renderLokiSqlSuggestion(item: LokiSqlSuggestion): ReactNode {
  const kindLabel: Record<LokiSqlSuggestionKind, string> = {
    label: 'Label',
    label_value: 'Value',
    operator: 'Op',
  };
  const kindColor: Record<LokiSqlSuggestionKind, 'blue' | 'green' | 'grey'> = {
    label: 'blue',
    label_value: 'green',
    operator: 'grey',
  };
  return (
    <div className="loki-sql-option">
      <Tag color={kindColor[item.kind]}>{kindLabel[item.kind]}</Tag>
      <span className="loki-sql-option__label">{item.label}</span>
      {item.detail ? <span className="loki-sql-option__detail">{item.detail}</span> : null}
    </div>
  );
}

function formatTime(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return value;
  }
  return `${date.getFullYear()}-${padDatePart(date.getMonth() + 1)}-${padDatePart(date.getDate())} ${padDatePart(date.getHours())}:${padDatePart(date.getMinutes())}:${padDatePart(date.getSeconds())}`;
}

function padDatePart(value: number): string {
  return String(value).padStart(2, '0');
}

function getMessageDisplayFields(standardFields: StandardField[]): StandardField[] {
  const selected = messageDisplayFieldKeys
    .map((key) => standardFields.find((field) => field.key === key))
    .filter((field): field is StandardField => Boolean(field));
  return selected.length > 0 ? selected : standardFields.filter((field) => field.builtin).slice(0, 5);
}

function getDedupFieldsFromTemplate(template = ''): string[] {
  const fields: string[] = [];
  const pattern = /\{\{\s*([A-Za-z0-9_.-]+)\s*\}\}/g;
  let match = pattern.exec(template);
  while (match) {
    const fieldKey = match[1];
    if (fieldKey && !fields.includes(fieldKey)) {
      fields.push(fieldKey);
    }
    match = pattern.exec(template);
  }
  return fields.length > 0 ? fields : defaultDedupFieldKeys;
}

function buildDedupTemplateFromFields(fields: string[]): string {
  const cleanFields = fields.map((field) => field.trim()).filter(Boolean);
  const uniqueFields = Array.from(new Set(cleanFields));
  return (uniqueFields.length > 0 ? uniqueFields : defaultDedupFieldKeys)
    .map((field) => `{{ ${field} }}`)
    .join('|');
}

function getRuleKeyTemplates(rule: EventBuildRule | null | undefined, namespaceTemplates?: ApiNamespace['key_templates']) {
  return {
    ...defaultNamespaceKeyTemplates,
    ...(namespaceTemplates ?? {}),
    ...(rule?.key_templates ?? {}),
  };
}

function getRuleDedupFields(rule: EventBuildRule | null | undefined, namespaceTemplates?: ApiNamespace['key_templates']): string[] {
  const ruleFields = Object.keys(rule?.rules ?? {});
  if (ruleFields.length === 0) {
    return getDedupFieldsFromTemplate(getRuleKeyTemplates(rule, namespaceTemplates).dedup_key);
  }
  const availableFields = new Set(ruleFields);
  const configuredFields = getDedupFieldsFromTemplate(getRuleKeyTemplates(rule, namespaceTemplates).dedup_key)
    .filter((field) => availableFields.has(field));
  if (configuredFields.length > 1 || (configuredFields.length === 1 && configuredFields[0] !== 'namespace')) {
    return configuredFields;
  }
  if (availableFields.has('namespace') && availableFields.has('fingerprint')) {
    return ['namespace', 'fingerprint'];
  }
  const instanceFields = ['namespace', 'alert_name', 'labels.instance'].filter((field) => availableFields.has(field));
  if (instanceFields.length > 1) {
    return instanceFields;
  }
  return ruleFields.slice(0, 1);
}

function getRuleDedupFieldOptions(rule: EventBuildRule | null | undefined, standardFields: StandardField[], selectedFields: string[] = []) {
  const labels = new Map<string, string>();
  commonDedupFieldOptions.forEach((item) => labels.set(item.key, item.label));
  standardFields.forEach((field) => labels.set(field.key, field.display_name));
  const ruleFields = Array.from(new Set([...Object.keys(rule?.rules ?? {}), ...selectedFields]));
  return ruleFields
    .map((field) => ({ key: field, label: labels.get(field) ?? field }))
    .sort((left, right) => left.label.localeCompare(right.label, 'zh-Hans-CN'));
}

function getNamespaceDedupPolicy(policy?: DedupPolicy): DedupPolicy {
  return {
    enabled: policy?.enabled ?? defaultDedupPolicy.enabled,
    window_seconds: policy?.window_seconds && policy.window_seconds > 0
      ? policy.window_seconds
      : defaultDedupPolicy.window_seconds,
    reset_on_resolved: policy?.reset_on_resolved ?? defaultDedupPolicy.reset_on_resolved,
  };
}

function formatDedupWindow(seconds: number): string {
  if (seconds >= 3600 && seconds % 3600 === 0) {
    return `${seconds / 3600}h`;
  }
  if (seconds >= 60 && seconds % 60 === 0) {
    return `${seconds / 60}m`;
  }
  return `${seconds}s`;
}

function cleanMapping(mapping: Record<string, string>): Record<string, string> {
  return Object.fromEntries(
    Object.entries(mapping)
      .map(([key, value]) => [key, value.trim()])
      .filter(([, value]) => value),
  );
}

function buildDefaultEventBuildRule(provider: string, arrayPath = '', mapping: Record<string, string> = {}): EventBuildRule {
  const rules: Record<string, FieldRule> = {
    namespace: { type: 'system', value: 'namespace' },
    provider: { type: 'const', value: provider || 'generic' },
  };
  Object.entries(mapping).forEach(([fieldKey, path]) => {
    if (path) {
      rules[fieldKey] = { type: 'path', path };
    }
  });
  return {
    id: 'default',
    name: '默认生成规则',
    enabled: Object.keys(mapping).length > 0,
    status: hasRequiredFieldRules(rules) ? 'valid' : 'invalid',
    array_path: arrayPath,
    rules,
  };
}

function getEventBuildRules(namespace: NamespaceRow): EventBuildRule[] {
  if (namespace.eventBuildRules.length > 0) {
    return namespace.eventBuildRules;
  }
  return [buildDefaultEventBuildRule(namespace.provider, namespace.arrayPath, namespace.mapping)];
}

function getActiveEventBuildRule(namespace: NamespaceRow): EventBuildRule {
  return getEventBuildRules(namespace).find((rule) => rule.enabled) ?? getEventBuildRules(namespace)[0];
}

function hasEnabledValidEventBuildRule(namespace: NamespaceRow): boolean {
  return getEventBuildRules(namespace).some((rule) => rule.enabled && getRuleStatus(rule) === 'valid');
}

function eventBuildRuleMapping(rule: EventBuildRule): Record<string, string> {
  return Object.fromEntries(
    Object.entries(rule.rules ?? {})
      .filter(([, fieldRule]) => fieldRule.type === 'path' && Boolean(fieldRule.path))
      .map(([fieldKey, fieldRule]) => [fieldKey, fieldRule.path ?? '']),
  );
}

function hasRequiredFieldRules(rules: Record<string, FieldRule>): boolean {
  return ['namespace', 'provider', 'alert_name', 'status', 'severity'].every((fieldKey) => {
    const rule = rules[fieldKey];
    if (!rule) {
      return false;
    }
    if (rule.type === 'path') {
      return Boolean(rule.path?.trim());
    }
    if (rule.type === 'const') {
      return Boolean(rule.value?.trim());
    }
    return rule.type === 'system' && Boolean(rule.value?.trim());
  });
}

function getRuleConfiguredStatus(rule: EventBuildRule): EventBuildRuleStatus {
  return hasRequiredFieldRules(rule.rules ?? {}) ? 'valid' : 'invalid';
}

function getRuleStatus(rule: EventBuildRule): EventBuildRuleStatus {
  if (rule.status === 'invalid') {
    return 'invalid';
  }
  return getRuleConfiguredStatus(rule);
}

function normalizeRuleBeforeSave(rule: EventBuildRule): EventBuildRule {
  const status = getRuleStatus(rule);
  return {
    ...rule,
    enabled: rule.enabled && status === 'valid',
    status,
    array_path: rule.array_path?.trim() ?? '',
    rules: Object.fromEntries(
      Object.entries(rule.rules ?? {}).filter(([, fieldRule]) => fieldRule.type === 'system' || fieldRule.path?.trim() || fieldRule.value?.trim()),
    ),
  };
}

function normalizeRuleBeforeSaveWithPathStatus(rule: EventBuildRule, hasInvalidPathMappings: boolean): EventBuildRule {
  if (!hasInvalidPathMappings) {
    const status = getRuleConfiguredStatus(rule);
    return {
      ...rule,
      enabled: rule.enabled && status === 'valid',
      status,
      array_path: rule.array_path?.trim() ?? '',
      rules: Object.fromEntries(
        Object.entries(rule.rules ?? {}).filter(([, fieldRule]) => fieldRule.type === 'system' || fieldRule.path?.trim() || fieldRule.value?.trim()),
      ),
    };
  }
  const normalized = normalizeRuleBeforeSave(rule);
  return {
    ...normalized,
    enabled: false,
    status: 'invalid',
  };
}

function renderJSONPathSuggestion(item: JsonPathSuggestion) {
  return (
    <div className="json-path-option">
      <div className="json-path-option__main">
        <Text code>{item.value}</Text>
        <Tag>{item.kind}</Tag>
      </div>
      {item.sample ? (
        <Text type="tertiary" size="small" ellipsis={{ showTooltip: true }}>
          {item.sample}
        </Text>
      ) : null}
    </div>
  );
}

function renderSelectedSystemField(option: Record<string, unknown>) {
  if (typeof option.label === 'string') {
    return option.label;
  }
  if (typeof option.displayName === 'string') {
    return option.displayName;
  }
  return String(option.value ?? '');
}

function getDefaultSystemFieldKey(fieldKey: string, systemFields: StandardField[]): string {
  return systemFields.find((field) => field.key === fieldKey)?.key ?? systemFields[0]?.key ?? '';
}

function resolveSystemFieldKey(fieldKey: string, currentValue: string | undefined, systemFields: StandardField[]): string {
  if (currentValue && systemFields.some((field) => field.key === currentValue)) {
    return currentValue;
  }
  return getDefaultSystemFieldKey(fieldKey, systemFields);
}

function buildExactFieldPathIndex(suggestions: JsonPathSuggestion[]): Map<string, string> {
  const index = new Map<string, string>();
  suggestions.forEach((item) => {
    const fieldKey = getJSONPathTailKey(item.value);
    if (!fieldKey) {
      return;
    }
    const currentPath = index.get(fieldKey);
    if (!currentPath || compareJSONPathPriority(item.value, currentPath) < 0) {
      index.set(fieldKey, item.value);
    }
  });
  return index;
}

function compareJSONPathPriority(left: string, right: string): number {
  const depthDelta = getJSONPathDepth(left) - getJSONPathDepth(right);
  if (depthDelta !== 0) {
    return depthDelta;
  }
  return left.length - right.length;
}

function getJSONPathDepth(path: string): number {
  return path.replace(/\[\d+\]/g, '').split('.').length;
}

function getJSONPathTailKey(path: string): string {
  const withoutIndexes = path.replace(/\[\d+\]/g, '');
  const dot = withoutIndexes.lastIndexOf('.');
  if (dot < 0) {
    return '';
  }
  return withoutIndexes.slice(dot + 1);
}

function mergeConfiguredArrayPathSuggestions(suggestions: JsonPathSuggestion[], configuredPaths: Array<string | undefined>): JsonPathSuggestion[] {
  const seen = new Set(suggestions.map((item) => item.value));
  const merged = [...suggestions];
  configuredPaths.forEach((path) => {
    const value = path?.trim();
    if (!value || seen.has(value)) {
      return;
    }
    seen.add(value);
    merged.push({
      value,
      label: value,
      kind: 'array',
      sample: '已配置',
    });
  });
  if (merged.length === 0) {
    return commonArrayPathSuggestions;
  }
  return merged;
}

function isFieldRulePathInvalid(fieldRule: FieldRule, suggestions: JsonPathSuggestion[], arrayPath: string): boolean {
  if (fieldRule.type !== 'path' || !fieldRule.path?.trim()) {
    return false;
  }
  if (!arrayPath.trim()) {
    return true;
  }
  const availablePaths = new Set(suggestions.map((item) => item.value));
  return !availablePaths.has(fieldRule.path.trim());
}

function isRecordValue(value: unknown): value is Record<string, unknown> {
  return Boolean(value) && typeof value === 'object' && !Array.isArray(value);
}

function NamespaceDetail(props: {
  namespace: NamespaceRow;
  standardFields: StandardField[];
  onCopy: (route: string) => void;
  onOpenAlertEvents: (seed: AlertEventsSeed) => void;
  onOpenMappingPage: () => void;
  onNamespaceUpdated: (namespace: ApiNamespace) => void;
}) {
  const [messages, setMessages] = useState<NamespaceMessageRow[]>([]);
  const [messagesLoading, setMessagesLoading] = useState(false);
  const [messagesRefreshing, setMessagesRefreshing] = useState(false);
  const [messageTimeField, setMessageTimeField] = useState<NamespaceMessageTimeField>('received_at');
  const messageRequestId = useRef(0);
  const messageCountRef = useRef(0);
  const displayFields = useMemo(() => getMessageDisplayFields(props.standardFields), [props.standardFields]);
  const availableMessageTimeFields = useMemo<NamespaceMessageTimeField[]>(() => {
    const fields: NamespaceMessageTimeField[] = ['received_at'];
    if (props.namespace.mapping?.starts_at) {
      fields.push('triggered_at');
    }
    if (props.namespace.mapping?.ends_at) {
      fields.push('ended_at');
    }
    return fields;
  }, [props.namespace.mapping?.ends_at, props.namespace.mapping?.starts_at]);
  const toggleMessageTimeField = useCallback(() => {
    setMessageTimeField((current) => {
      if (availableMessageTimeFields.length <= 1) {
        return 'received_at';
      }
      const currentIndex = availableMessageTimeFields.indexOf(current);
      const nextIndex = currentIndex < 0 ? 0 : (currentIndex + 1) % availableMessageTimeFields.length;
      return availableMessageTimeFields[nextIndex] ?? 'received_at';
    });
  }, [availableMessageTimeFields]);
  const namespaceMessageColumns = useMemo(
    () => buildNamespaceMessageColumns(displayFields, messageTimeField, availableMessageTimeFields, toggleMessageTimeField, messagesRefreshing),
    [availableMessageTimeFields, displayFields, messageTimeField, messagesRefreshing, toggleMessageTimeField],
  );

  useEffect(() => {
    if (!availableMessageTimeFields.includes(messageTimeField)) {
      setMessageTimeField('received_at');
    }
  }, [availableMessageTimeFields, messageTimeField]);

  const loadMessages = useCallback(async (options?: { silent?: boolean }) => {
    const silent = options?.silent ?? false;
    const requestId = messageRequestId.current + 1;
    messageRequestId.current = requestId;
    const showInitialLoading = !silent && messageCountRef.current === 0;
    if (showInitialLoading) {
      setMessagesLoading(true);
    } else if (!silent) {
      setMessagesRefreshing(true);
    }
    try {
      const response = await listNamespaceMessages(props.namespace.key, 5, messageTimeField);
      if (messageRequestId.current === requestId) {
        const nextMessages = response.items.map(apiMessageToRow);
        messageCountRef.current = nextMessages.length;
        setMessages(nextMessages);
      }
    } catch (error) {
      if (!silent && messageRequestId.current === requestId) {
        Toast.error({ content: `最近消息加载失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
      }
    } finally {
      if (messageRequestId.current === requestId) {
        setMessagesLoading(false);
        setMessagesRefreshing(false);
      }
    }
  }, [messageTimeField, props.namespace.key]);

  useEffect(() => {
    void loadMessages();
  }, [loadMessages]);

  const failedMessages = props.namespace.failed;
  const latestMessageAt = messages[0]?.receivedAt ?? '暂无消息';
  const receivedCount = props.namespace.received;
  const showMessagesTableLoading = messagesLoading && messages.length === 0;
  const activeMappingRule = getActiveEventBuildRule(props.namespace);
  const mappingPreviewEntries = useMemo(
    () => Object.entries(eventBuildRuleMapping(activeMappingRule)).slice(0, 8),
    [activeMappingRule],
  );

  return (
    <div className="namespace-detail">
      <div className="namespace-detail__grid namespace-detail__grid--top">
        <Card
          className="webhook-card"
          title="Webhook URI"
          bordered
        >
          <div className="webhook-card__body">
            <div className="webhook-method">POST</div>
            <code className="webhook-path">{props.namespace.route}</code>
            <Button icon={<IconCopy />} onClick={() => props.onCopy(props.namespace.route)}>
              复制完整地址
            </Button>
          </div>
        </Card>

        <Card
          className="namespace-status-panel"
          title="接收状态"
          headerExtraContent={
            <Button size="small" icon={<IconSearch />} onClick={() => props.onOpenAlertEvents(buildNamespaceAlertEventsSeed(props.namespace.key))}>查看事件</Button>
          }
          bordered
        >
          <div className="namespace-status-list">
            <div className="namespace-status-row">
              <Text type="tertiary">今日接收</Text>
              <Text strong>{receivedCount}</Text>
            </div>
            <div className="namespace-status-row">
              <Text type="tertiary">消息异常</Text>
              <Text strong type={failedMessages > 0 ? 'danger' : 'tertiary'}>
                {failedMessages}
              </Text>
            </div>
            <div className="namespace-status-row">
              <Text type="tertiary">最近消息</Text>
              <Text strong type="secondary">
                {latestMessageAt}
              </Text>
            </div>
          </div>
        </Card>
      </div>

      <div className="namespace-detail__grid">
        <Card
          title="最近经过消息"
          headerExtraContent={<Tag>最近 5 条</Tag>}
          bodyStyle={{ padding: 0 }}
          bordered
        >
          <Table
            className="recent-messages-table"
            columns={namespaceMessageColumns}
            dataSource={messages}
            empty="暂无映射后的经过消息"
            loading={showMessagesTableLoading}
            pagination={false}
            rowKey="key"
            size="middle"
          />
        </Card>

        <Card
          className="mapping-entry-card"
          title="字段映射"
          headerLine={false}
          headerExtraContent={
            <Button size="small" icon={<IconEdit />} onClick={props.onOpenMappingPage}>编辑映射</Button>
          }
          bordered
        >
          {mappingPreviewEntries.length > 0 ? (
            <div className="mapping-preview-list">
              {mappingPreviewEntries.map(([fieldKey, sourcePath]) => (
                <div className="mapping-preview-row" key={fieldKey}>
                  <Text className="mapping-preview-key" code ellipsis={{ showTooltip: true }}>
                    {fieldKey}
                  </Text>
                  <Text className="mapping-preview-path" type="tertiary" ellipsis={{ showTooltip: true }}>
                    {sourcePath}
                  </Text>
                </div>
              ))}
            </div>
          ) : (
            <div className="mapping-preview-empty">暂无字段映射</div>
          )}
        </Card>
      </div>
    </div>
  );
}

function NamespaceMappingPage(props: {
  namespace: NamespaceRow;
  standardFields: StandardField[];
  onNamespaceUpdated: (namespace: ApiNamespace) => void;
}) {
  const [messages, setMessages] = useState<NamespaceMessageRow[]>([]);
  const [messagesLoading, setMessagesLoading] = useState(false);
  const [rulesDraft, setRulesDraft] = useState<EventBuildRule[]>(() => getEventBuildRules(props.namespace));
  const [selectedRuleId, setSelectedRuleId] = useState(() => getActiveEventBuildRule(props.namespace).id);
  const syncedMappingNamespaceKeyRef = useRef(props.namespace.key);
  const [arrayPathOptions, setArrayPathOptions] = useState<JsonPathSuggestion[]>([]);
  const [mappingPathOptions, setMappingPathOptions] = useState<JsonPathSuggestion[]>([]);
  const [mappingSaving, setMappingSaving] = useState(false);
  const [ruleContextMenu, setRuleContextMenu] = useState<{ ruleId: string; x: number; y: number } | null>(null);
  const latestMessage = messages[0] ?? null;
  const selectedRule = rulesDraft.find((rule) => rule.id === selectedRuleId) ?? rulesDraft[0];
  const rootPathSuggestions = useMemo(() => buildRootJSONPathSuggestions(latestMessage?.raw), [latestMessage]);
  const arrayPathSuggestions = useMemo(
    () => mergeConfiguredArrayPathSuggestions(buildArrayPathSuggestions(latestMessage?.raw), [selectedRule?.array_path, props.namespace.arrayPath]),
    [latestMessage, props.namespace.arrayPath, selectedRule?.array_path],
  );
  const arrayItemPathSuggestions = useMemo(
    () => buildArrayItemJSONPathSuggestions(latestMessage?.raw, selectedRule?.array_path ?? ''),
    [latestMessage, selectedRule?.array_path],
  );
  const mappingSuggestions = selectedRule?.array_path ? arrayItemPathSuggestions : rootPathSuggestions;
  const getRuleMappingValidationSuggestions = useCallback((rule: EventBuildRule): JsonPathSuggestion[] => {
    const arrayPath = rule.array_path?.trim() ?? '';
    const ruleMappingSuggestions = arrayPath
      ? buildArrayItemJSONPathSuggestions(latestMessage?.raw, arrayPath)
      : rootPathSuggestions;
    if (!arrayPath) {
      return ruleMappingSuggestions;
    }
    const arrayPathValue = getJSONValueAtPath(latestMessage?.raw, arrayPath);
    if (Array.isArray(arrayPathValue)) {
      return arrayPathValue.length > 0 && isRecordValue(arrayPathValue[0]) ? ruleMappingSuggestions : [];
    }
    return arrayPath === props.namespace.arrayPath ? ruleMappingSuggestions : [];
  }, [latestMessage?.raw, props.namespace.arrayPath, rootPathSuggestions]);
  const mappingValidationSuggestions = useMemo(
    () => (selectedRule ? getRuleMappingValidationSuggestions(selectedRule) : []),
    [getRuleMappingValidationSuggestions, selectedRule],
  );
  const systemFields = useMemo(() => props.standardFields.filter((field) => field.system), [props.standardFields]);
  const systemFieldOptions = useMemo<SystemFieldSelectOption[]>(
    () => systemFields.map((field) => ({
      label: field.display_name,
      value: field.key,
    })),
    [systemFields],
  );

  function applyNamespaceUpdateToMappingDraft(item: ApiNamespace, preferredRuleId?: string) {
    props.onNamespaceUpdated(item);
    const nextNamespace = namespaceToRow(item);
    const nextRules = getEventBuildRules(nextNamespace);
    setRulesDraft(nextRules);
    setSelectedRuleId((current) => {
      if (preferredRuleId && nextRules.some((rule) => rule.id === preferredRuleId)) {
        return preferredRuleId;
      }
      if (nextRules.some((rule) => rule.id === current)) {
        return current;
      }
      return getActiveEventBuildRule(nextNamespace).id;
    });
  }

  useEffect(() => {
    if (syncedMappingNamespaceKeyRef.current === props.namespace.key) {
      return;
    }
    syncedMappingNamespaceKeyRef.current = props.namespace.key;
    const nextRules = getEventBuildRules(props.namespace);
    setRulesDraft(nextRules);
    setSelectedRuleId(getActiveEventBuildRule(props.namespace).id);
  }, [props.namespace.key]);

  useEffect(() => {
    setMappingPathOptions([]);
  }, [mappingSuggestions]);

  const loadMessages = useCallback(async () => {
    setMessagesLoading(true);
    try {
      const response = await listNamespaceMessages(props.namespace.key, 5, 'received_at');
      setMessages(response.items.map(apiMessageToRow));
    } catch (error) {
      Toast.error({ content: `最新消息加载失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setMessagesLoading(false);
    }
  }, [props.namespace.key]);

  useEffect(() => {
    void loadMessages();
  }, [loadMessages]);

  useEffect(() => {
    if (!ruleContextMenu) {
      return undefined;
    }
    const closeRuleContextMenu = () => setRuleContextMenu(null);
    const closeRuleContextMenuOnEscape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        closeRuleContextMenu();
      }
    };
    window.addEventListener('click', closeRuleContextMenu);
    window.addEventListener('scroll', closeRuleContextMenu, true);
    window.addEventListener('keydown', closeRuleContextMenuOnEscape);
    return () => {
      window.removeEventListener('click', closeRuleContextMenu);
      window.removeEventListener('scroll', closeRuleContextMenu, true);
      window.removeEventListener('keydown', closeRuleContextMenuOnEscape);
    };
  }, [ruleContextMenu]);

  const updateSelectedRule = useCallback((updater: (rule: EventBuildRule) => EventBuildRule) => {
    setRulesDraft((current) => current.map((rule) => (rule.id === selectedRuleId ? updater(rule) : rule)));
  }, [selectedRuleId]);

  const updateRuleField = useCallback((fieldKey: string, nextRule: FieldRule) => {
    updateSelectedRule((rule) => {
      const nextRules = {
        ...rule.rules,
        [fieldKey]: nextRule,
      };
      return {
        ...rule,
        status: getRuleConfiguredStatus({ ...rule, rules: nextRules }),
        rules: nextRules,
      };
    });
  }, [updateSelectedRule]);

  const updateRuleFieldType = useCallback((fieldKey: string, currentRule: FieldRule, nextType: FieldRule['type']) => {
    if (nextType === 'const') {
      updateRuleField(fieldKey, { type: 'const', value: currentRule.value ?? '' });
      return;
    }
    if (nextType === 'system') {
      updateRuleField(fieldKey, { type: 'system', value: resolveSystemFieldKey(fieldKey, currentRule.value, systemFields) });
      return;
    }
    updateRuleField(fieldKey, { type: 'path', path: currentRule.path ?? '' });
  }, [systemFields, updateRuleField]);

  const updateMappingPathOptions = useCallback((value: string) => {
    setMappingPathOptions(filterJSONPathSuggestions(mappingSuggestions, value));
  }, [mappingSuggestions]);

  const updateMappingArrayPathOptions = useCallback((value: string) => {
    const nextOptions = value.trim()
      ? filterJSONPathSuggestions(arrayPathSuggestions, value)
      : arrayPathSuggestions.slice(0, 40);
    setArrayPathOptions(nextOptions);
  }, [arrayPathSuggestions]);

  const ruleHasInvalidPathMappings = useCallback((rule: EventBuildRule) => {
    return Object.values(rule.rules ?? {}).some((fieldRule) =>
      isFieldRulePathInvalid(fieldRule, getRuleMappingValidationSuggestions(rule), rule.array_path ?? ''),
    );
  }, [getRuleMappingValidationSuggestions]);
  const selectedRuleHasInvalidPathMappings = useMemo(() => {
    return selectedRule ? ruleHasInvalidPathMappings(selectedRule) : false;
  }, [ruleHasInvalidPathMappings, selectedRule]);

  const autoMapSelectedRule = useCallback(() => {
    if (!selectedRule) {
      return;
    }
    const fieldPathIndex = buildExactFieldPathIndex(mappingSuggestions);
    if (fieldPathIndex.size === 0) {
      Toast.warning({ content: '暂无可用于自动映射的最新消息字段', stack: true });
      return;
    }
    const nextRules = { ...(selectedRule.rules ?? {}) };
    let mappedCount = 0;
    props.standardFields.forEach((field) => {
      const currentRule = nextRules[field.key];
      if (currentRule?.type === 'system' || currentRule?.type === 'const') {
        return;
      }
      const matchedPath = fieldPathIndex.get(field.key);
      if (!matchedPath) {
        return;
      }
      if (currentRule?.type === 'path' && currentRule.path === matchedPath) {
        return;
      }
      nextRules[field.key] = { type: 'path', path: matchedPath };
      mappedCount += 1;
    });
    if (mappedCount === 0) {
      Toast.warning({ content: '没有找到可新增的同名字段映射', stack: true });
      return;
    }
    updateSelectedRule((rule) => ({
      ...rule,
      status: getRuleConfiguredStatus({ ...rule, rules: nextRules }),
      rules: nextRules,
    }));
    Toast.success({ content: `已自动映射 ${mappedCount} 个字段`, stack: true });
  }, [mappingSuggestions, props.standardFields, selectedRule, updateSelectedRule]);

  const addRule = useCallback(() => {
    if (!selectedRule) {
      return;
    }
    const nextRule: EventBuildRule = {
      ...selectedRule,
      id: `rule-${Date.now()}`,
      name: `事件规则 ${rulesDraft.length + 1}`,
      enabled: false,
      rules: { ...(selectedRule.rules ?? {}) },
    };
    nextRule.status = getRuleConfiguredStatus(nextRule);
    setRulesDraft((current) => [...current, nextRule]);
    setSelectedRuleId(nextRule.id);
  }, [rulesDraft.length, selectedRule]);

  const openRuleContextMenu = useCallback((event: ReactMouseEvent, rule: EventBuildRule) => {
    event.preventDefault();
    setSelectedRuleId(rule.id);
    setRuleContextMenu({ ruleId: rule.id, x: event.clientX, y: event.clientY });
  }, []);

  const deleteRule = useCallback((ruleId: string) => {
    if (rulesDraft.length <= 1) {
      Toast.warning({ content: '至少保留一条规则', stack: true });
      return;
    }
    const deletedIndex = rulesDraft.findIndex((rule) => rule.id === ruleId);
    const nextRules = rulesDraft.filter((rule) => rule.id !== ruleId);
    setRulesDraft(nextRules);
    if (selectedRuleId === ruleId) {
      const nextSelectedRule = nextRules[Math.max(0, deletedIndex - 1)] ?? nextRules[0];
      setSelectedRuleId(nextSelectedRule.id);
    }
  }, [rulesDraft, selectedRuleId]);

  const confirmDeleteRule = useCallback((rule: EventBuildRule) => {
    setRuleContextMenu(null);
    if (rulesDraft.length <= 1) {
      Toast.warning({ content: '至少保留一条规则', stack: true });
      return;
    }
    Modal.confirm({
      title: `删除规则 ${rule.name}`,
      content: (
        <Space vertical align="start" spacing={8}>
          <Text>删除后需要点击保存才会生效。</Text>
          <Text type="tertiary">未保存前刷新页面会恢复当前规则。</Text>
        </Space>
      ),
      okText: '删除',
      cancelText: '取消',
      okButtonProps: { type: 'danger' },
      onOk: () => deleteRule(rule.id),
    });
  }, [deleteRule, rulesDraft.length]);

  const toggleSelectedRule = useCallback(() => {
    if (!selectedRule) {
      return;
    }
    if (!selectedRule.enabled && (selectedRuleHasInvalidPathMappings || getRuleConfiguredStatus(selectedRule) !== 'valid')) {
      Toast.warning({ content: '规则无效，无法启用', stack: true });
      return;
    }
    setRulesDraft((current) =>
      current.map((rule) => ({
        ...rule,
        enabled: selectedRule.enabled ? false : rule.id === selectedRule.id,
      })),
    );
  }, [selectedRule, selectedRuleHasInvalidPathMappings]);

  const saveRules = useCallback(async () => {
    if (selectedRuleHasInvalidPathMappings) {
      Toast.error({ content: '无效规则保存失败，请先修正数组字段或字段映射', stack: true });
      return;
    }
    const normalizedRules = rulesDraft.map((rule) =>
      normalizeRuleBeforeSaveWithPathStatus(rule, ruleHasInvalidPathMappings(rule)),
    );
    if (normalizedRules.filter((rule) => rule.enabled).length > 1) {
      Toast.error({ content: '已有启用规则无法启用', stack: true });
      return;
    }
    setMappingSaving(true);
    try {
      const updated = await updateNamespaceMapping(props.namespace.key, {
        array_path: selectedRule?.array_path ?? '',
        mapping: selectedRule ? cleanMapping(eventBuildRuleMapping(selectedRule)) : {},
        event_build_rules: normalizedRules,
      });
      applyNamespaceUpdateToMappingDraft(updated, selectedRule?.id);
      setArrayPathOptions([]);
      setMappingPathOptions([]);
      await loadMessages();
      Toast.success({ content: '字段映射已保存', stack: true });
    } catch (error) {
      Toast.error({ content: `字段映射保存失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setMappingSaving(false);
    }
  }, [loadMessages, props, rulesDraft, ruleHasInvalidPathMappings, selectedRule, selectedRuleHasInvalidPathMappings]);

  if (!selectedRule) {
    return (
      <div className="namespace-mapping-page">
        <Card bordered>
          <Text type="tertiary">暂无事件规则</Text>
        </Card>
      </div>
    );
  }

  const selectedStatus = selectedRuleHasInvalidPathMappings ? 'invalid' : getRuleConfiguredStatus(selectedRule);
  const selectedStatusMeta = mappingRuleStatusMeta[selectedStatus];
  const selectedRuleIsInvalid = selectedStatus === 'invalid';

  return (
    <div className="namespace-mapping-page">
      <Card
        className="mapping-rule-list-card"
        title="事件规则"
        headerExtraContent={<Button icon={<IconPlus />} size="small" onClick={addRule}>新建规则</Button>}
        bordered
      >
        <div className="mapping-rule-list">
          {rulesDraft.map((rule) => {
            const hasInvalidPathMappings = ruleHasInvalidPathMappings(rule);
            const status = hasInvalidPathMappings ? 'invalid' : getRuleConfiguredStatus(rule);
            const statusMeta = mappingRuleStatusMeta[status];
            return (
              <div
                className={`mapping-rule-list__item${rule.id === selectedRule.id ? ' mapping-rule-list__item--active' : ''}`}
                key={rule.id}
                onContextMenu={(event) => openRuleContextMenu(event, rule)}
              >
                <button className="mapping-rule-list__select" type="button" onClick={() => setSelectedRuleId(rule.id)}>
                  <span>
                    <Text strong>{rule.name}</Text>
                    <Text type="tertiary" size="small">
                      {Object.keys(rule.rules ?? {}).length} 字段
                    </Text>
                  </span>
                </button>
                <Space className="mapping-rule-list__meta" spacing={4}>
                  {rule.enabled && status !== 'invalid' ? <Tag color="green">启用</Tag> : null}
                  <Tag className="mapping-rule-status" color={statusMeta.color}>{statusMeta.text}</Tag>
                </Space>
              </div>
            );
          })}
        </div>
        {ruleContextMenu ? (() => {
          const contextRule = rulesDraft.find((rule) => rule.id === ruleContextMenu.ruleId);
          return contextRule ? (
            <div
              className="mapping-rule-context-menu"
              role="menu"
              style={{ left: ruleContextMenu.x, top: ruleContextMenu.y }}
              onClick={(event) => event.stopPropagation()}
            >
              <Button
                disabled={rulesDraft.length <= 1}
                icon={<IconDelete />}
                size="small"
                theme="borderless"
                type="danger"
                onClick={() => confirmDeleteRule(contextRule)}
              >
                删除规则
              </Button>
            </div>
          ) : null;
        })() : null}
      </Card>

      <div className="mapping-rule-editor">
        <Card
          title="规则内容"
          headerExtraContent={
            <Space spacing={8}>
              <Tag className="mapping-rule-status" color={selectedStatusMeta.color}>{selectedStatusMeta.text}</Tag>
              <Button disabled={selectedRuleIsInvalid} size="small" onClick={toggleSelectedRule}>
                {selectedRuleIsInvalid ? '无法启用' : selectedRule.enabled ? '关闭规则' : '启用规则'}
              </Button>
              <Button loading={mappingSaving} size="small" type="primary" onClick={() => void saveRules()}>
                保存
              </Button>
            </Space>
          }
          bordered
        >
          <div className="mapping-editor">
            <div className="mapping-editor__main">
              <div className="mapping-rule-name-row">
                <label className="form-field">
                  <span className="form-label">规则名称</span>
                  <Input
                    value={selectedRule.name}
                    onChange={(value) => updateSelectedRule((rule) => ({ ...rule, name: value }))}
                  />
                </label>
                <div className="form-field">
                  <span className="form-label">数组字段</span>
                  <JsonPathAutoComplete
                    className="mapping-path-autocomplete"
                    data={arrayPathOptions}
                    emptyContent={null}
                    prefix={<IconCode />}
                    placeholder="选择数组字段，例如 $.events"
                    renderItem={renderJSONPathSuggestion}
                    renderSelectedItem={(item) => item.value}
                    showClear
                    value={selectedRule.array_path}
                    onChange={(value) => {
                      const nextValue = String(value ?? '');
                      updateSelectedRule((rule) => ({ ...rule, array_path: nextValue, status: getRuleConfiguredStatus({ ...rule, array_path: nextValue }) }));
                      updateMappingArrayPathOptions(nextValue);
                    }}
                    onFocus={() => updateMappingArrayPathOptions(selectedRule.array_path)}
                    onSearch={updateMappingArrayPathOptions}
                    onSelect={(item) => {
                      const nextValue = typeof item === 'object' ? item.value : String(item);
                      updateSelectedRule((rule) => ({ ...rule, array_path: nextValue, status: getRuleConfiguredStatus({ ...rule, array_path: nextValue }) }));
                      updateMappingArrayPathOptions(nextValue);
                    }}
                    onSelectWithObject
                  />
                </div>
              </div>

              <div className="mapping-field-section">
                <div className="mapping-field-section__header">
                  <Text strong>标准字库字段映射</Text>
                  <Button disabled={mappingSuggestions.length === 0} size="small" theme="borderless" onClick={autoMapSelectedRule}>
                    一键映射
                  </Button>
                </div>
                <div className="mapping-field-list">
                  {props.standardFields.map((field) => {
                    const fieldRule = selectedRule.rules[field.key] ?? { type: 'path' as const, path: '' };
                    const fieldRulePathInvalid = isFieldRulePathInvalid(fieldRule, mappingValidationSuggestions, selectedRule?.array_path ?? '');
                    const selectedSystemFieldKey = fieldRule.type === 'system'
                      ? resolveSystemFieldKey(field.key, fieldRule.value, systemFields)
                      : '';
                    return (
                      <div className={`mapping-field-rule-row${fieldRulePathInvalid ? ' mapping-field-rule-row--invalid' : ''}`} key={field.key}>
                        <span className="mapping-field-meta">
                          <span className="mapping-field-title">
                            <Text code ellipsis={{ showTooltip: true }}>{field.key}</Text>
                            {field.required ? <Tag color="red">必填</Tag> : null}
                            {fieldRulePathInvalid ? <Tag color="red">无效</Tag> : null}
                          </span>
                          <Text className="mapping-field-description" type="tertiary" size="small" ellipsis={{ showTooltip: true }}>
                            {field.display_name} / {field.description}
                          </Text>
                        </span>
                        <div className="mapping-field-rule-controls">
                          <label className="mapping-field-rule-source">
                            <span>来源类型</span>
                            <Select
                              value={fieldRule.type}
                              onChange={(value) => updateRuleFieldType(field.key, fieldRule, value as FieldRule['type'])}
                            >
                              <Select.Option value="path">JSONPath</Select.Option>
                              <Select.Option value="const">固定值</Select.Option>
                              <Select.Option value="system">系统注入</Select.Option>
                            </Select>
                          </label>
                          {fieldRule.type === 'path' ? (
                            <>
                              <JsonPathAutoComplete
                                className="mapping-path-autocomplete"
                                data={mappingPathOptions}
                                emptyContent={null}
                                prefix={<IconCode />}
                                placeholder="JSONPath"
                                renderItem={renderJSONPathSuggestion}
                                renderSelectedItem={(item) => item.value}
                                showClear
                                value={fieldRule.path ?? ''}
                                onChange={(value) => {
                                  const nextValue = String(value ?? '');
                                  updateRuleField(field.key, { ...fieldRule, type: 'path', path: nextValue });
                                  updateMappingPathOptions(nextValue);
                                }}
                                onFocus={() => updateMappingPathOptions(fieldRule.path ?? '')}
                                onSearch={updateMappingPathOptions}
                                onSelect={(item) => {
                                  const nextValue = typeof item === 'object' ? item.value : String(item);
                                  updateRuleField(field.key, { ...fieldRule, type: 'path', path: nextValue });
                                  updateMappingPathOptions(nextValue);
                                }}
                                onSelectWithObject
                              />
                              {fieldRulePathInvalid ? (
                                <Text className="mapping-field-invalid-hint" type="danger" size="small">
                                  数组字段为空或当前数组字段下未找到该 JSONPath
                                </Text>
                              ) : null}
                            </>
                          ) : fieldRule.type === 'const' ? (
                            <Input
                              placeholder="固定值"
                              value={fieldRule.value ?? ''}
                              onChange={(value) => updateRuleField(field.key, { ...fieldRule, type: 'const', value })}
                            />
                          ) : (
                            <div className="mapping-system-value" title="由 AlertFlow 根据接入上下文自动注入">
                              <Select
                                className="mapping-system-select"
                                disabled={systemFields.length === 0}
                                dropdownClassName="mapping-system-select-dropdown"
                                optionList={systemFieldOptions}
                                placeholder="请选择系统字段"
                                renderSelectedItem={renderSelectedSystemField}
                                value={selectedSystemFieldKey}
                                onChange={(value) => updateRuleField(field.key, { type: 'system', value: String(value ?? '') })}
                              />
                            </div>
                          )}
                        </div>
                      </div>
                    );
                  })}
                </div>
              </div>
            </div>

            <Card
              title="当前空间最新消息"
              headerExtraContent={
                <Button loading={messagesLoading} size="small" theme="borderless" onClick={() => void loadMessages()}>
                  获取最新消息
                </Button>
              }
              bordered
            >
              {messagesLoading && !latestMessage ? (
                <Text type="tertiary">正在获取最新消息…</Text>
              ) : latestMessage ? (
                <div className="latest-message-panel">
                  <pre className="raw-payload-preview">{JSON.stringify(latestMessage?.raw, null, 2)}</pre>
                </div>
              ) : (
                <div className="empty-message-hint">暂无可用于识别字段结构的消息</div>
              )}
            </Card>
          </div>
        </Card>
      </div>
    </div>
  );
}

function DedupPolicyPage(props: {
  namespaces: NamespaceRow[];
  standardFields: StandardField[];
  onNamespaceUpdated: (namespace: ApiNamespace) => void;
}) {
  const [selectedNamespaceKey, setSelectedNamespaceKey] = useState(() => props.namespaces[0]?.key ?? '');
  const selectedNamespace = useMemo(
    () => props.namespaces.find((namespace) => namespace.key === selectedNamespaceKey) ?? null,
    [props.namespaces, selectedNamespaceKey],
  );
  const [selectedRuleId, setSelectedRuleId] = useState('');
  const selectedRule = useMemo(() => {
    if (!selectedNamespace) {
      return null;
    }
    return selectedNamespace.eventBuildRules.find((rule) => rule.id === selectedRuleId) ?? null;
  }, [selectedNamespace, selectedRuleId]);
  const [enabled, setEnabled] = useState(defaultDedupPolicy.enabled);
  const [windowSeconds, setWindowSeconds] = useState(String(defaultDedupPolicy.window_seconds));
  const [resetOnResolved, setResetOnResolved] = useState(defaultDedupPolicy.reset_on_resolved);
  const [selectedFields, setSelectedFields] = useState<string[]>([]);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (props.namespaces.length === 0) {
      setSelectedNamespaceKey('');
      return;
    }
    if (!selectedNamespaceKey || !props.namespaces.some((namespace) => namespace.key === selectedNamespaceKey)) {
      setSelectedNamespaceKey(props.namespaces[0].key);
    }
  }, [props.namespaces, selectedNamespaceKey]);

  useEffect(() => {
    if (!selectedNamespace) {
      setSelectedRuleId('');
      setSelectedFields([]);
      return;
    }
    setSelectedRuleId('');
    setSelectedFields([]);
    const policy = getNamespaceDedupPolicy(selectedNamespace.dedupPolicy);
    setEnabled(policy.enabled);
    setWindowSeconds(String(policy.window_seconds));
    setResetOnResolved(policy.reset_on_resolved);
  }, [selectedNamespaceKey]);

  useEffect(() => {
    if (!selectedNamespace || !selectedRule) {
      setSelectedFields([]);
      return;
    }
    setSelectedFields(getRuleDedupFields(selectedRule, selectedNamespace.keyTemplates));
  }, [selectedNamespace, selectedRule]);

  const fieldOptions = useMemo(() => {
    return getRuleDedupFieldOptions(selectedRule, props.standardFields, selectedFields);
  }, [props.standardFields, selectedFields, selectedRule]);

  const dedupTemplate = useMemo(() => buildDedupTemplateFromFields(selectedFields), [selectedFields]);

  const toggleDedupField = useCallback((fieldKey: string) => {
    setSelectedFields((current) => {
      if (current.includes(fieldKey)) {
        if (current.length <= 1) {
          Toast.warning({ content: '至少保留一个重复判断字段', stack: true });
          return current;
        }
        return current.filter((field) => field !== fieldKey);
      }
      return [...current, fieldKey];
    });
  }, []);

  const resetSelectedFields = useCallback(() => {
    if (!selectedNamespace || !selectedRule) {
      return;
    }
    const policy = getNamespaceDedupPolicy(selectedNamespace.dedupPolicy);
    setEnabled(policy.enabled);
    setWindowSeconds(String(policy.window_seconds));
    setResetOnResolved(policy.reset_on_resolved);
    setSelectedFields(getRuleDedupFields(selectedRule, selectedNamespace.keyTemplates));
  }, [selectedNamespace, selectedRule]);

  const saveDedupPolicy = useCallback(async () => {
    if (!selectedNamespace || !selectedRule) {
      return;
    }
    const normalizedWindow = Number(windowSeconds);
    if (!Number.isInteger(normalizedWindow) || normalizedWindow < 1 || normalizedWindow > 86400) {
      Toast.warning({ content: '去重窗口需填写 1 到 86400 之间的秒数', stack: true });
      return;
    }
    setSaving(true);
    try {
      const updated = await updateNamespaceDedupPolicy(selectedNamespace.key, {
        enabled,
        window_seconds: normalizedWindow,
        reset_on_resolved: resetOnResolved,
        rule_id: selectedRule.id,
        dedup_key: dedupTemplate,
      });
      props.onNamespaceUpdated(updated);
      Toast.success({ content: '去重策略已保存', stack: true });
    } catch (error) {
      Toast.error({ content: `去重策略保存失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setSaving(false);
    }
  }, [dedupTemplate, enabled, props, resetOnResolved, selectedNamespace, selectedRule, windowSeconds]);

  if (props.namespaces.length === 0) {
    return (
      <Card bordered>
        <Text type="tertiary">暂无 Namespace，创建空间后可配置去重策略。</Text>
      </Card>
    );
  }

  return (
    <div className="dedup-policy-layout">
      <Card
        title="去重策略"
        headerExtraContent={
          <Space spacing={8}>
            <Button icon={<IconRestore />} onClick={resetSelectedFields}>
              还原
            </Button>
            <Button disabled={!selectedRule || saving} loading={saving} type="primary" onClick={() => void saveDedupPolicy()}>
              保存去重策略
            </Button>
          </Space>
        }
        bordered
      >
        <div className="dedup-policy-form">
          <label className="form-field">
            <span className="form-label">Namespace</span>
            <Select value={selectedNamespaceKey} onChange={(value) => setSelectedNamespaceKey(String(value ?? ''))}>
              {props.namespaces.map((namespace) => (
                <Select.Option key={namespace.key} value={namespace.key}>
                  {namespace.displayName}
                </Select.Option>
              ))}
            </Select>
          </label>

          <label className="form-field">
            <span className="form-label">事件规则</span>
            <Select
              disabled={!selectedNamespace?.eventBuildRules.length}
              placeholder="先选择事件规则"
              value={selectedRuleId || undefined}
              onChange={(value) => setSelectedRuleId(String(value ?? ''))}
            >
              {(selectedNamespace?.eventBuildRules ?? []).map((rule) => (
                <Select.Option key={rule.id} value={rule.id}>
                  {rule.name}
                </Select.Option>
              ))}
            </Select>
            <Text type="tertiary" size="small">
              先选择事件规则，再选择重复判断字段；可选字段来自该规则已映射出的标准字段。
            </Text>
          </label>

          <div className="dedup-policy-switch-row">
            <div>
              <Text strong>启用去重</Text>
              <Text type="tertiary" size="small">
                停用后事件仍会入库，但不会根据 dedup_key 标记重复。
              </Text>
            </div>
            <input
              checked={enabled}
              className="dedup-policy-checkbox"
              type="checkbox"
              onChange={(event) => setEnabled(event.target.checked)}
            />
          </div>

          <label className="form-field">
            <span className="form-label">去重窗口</span>
            <Input
              suffix="秒"
              value={windowSeconds}
              onChange={(value) => setWindowSeconds(value.replace(/[^\d]/g, ''))}
            />
            <Text type="tertiary" size="small">
              同一个 dedup_key 在窗口内再次出现会标记为重复，当前窗口 {formatDedupWindow(Number(windowSeconds) || 0)}。
            </Text>
          </label>

          <div className="dedup-policy-switch-row">
            <div>
              <Text strong>恢复事件重置重复计数</Text>
              <Text type="tertiary" size="small">
                resolved 事件出现后，后续 firing 从首次重新开始。
              </Text>
            </div>
            <input
              checked={resetOnResolved}
              className="dedup-policy-checkbox"
              type="checkbox"
              onChange={(event) => setResetOnResolved(event.target.checked)}
            />
          </div>
        </div>
      </Card>

      <Card title="重复判断字段" headerExtraContent={selectedRule ? <Tag color={selectedRule.enabled ? 'green' : 'grey'}>{selectedRule.enabled ? '当前启用规则' : '未启用规则'}</Tag> : <Tag color="grey">等待选择规则</Tag>} bordered>
        {!selectedRule ? (
          <Text type="tertiary" size="small">
            请先选择事件规则，再选择重复判断字段。
          </Text>
        ) : (
          <>
            <div className="dedup-field-list">
              {fieldOptions.map((field) => (
                <label
                  className={`dedup-field-item${selectedFields.includes(field.key) ? ' dedup-field-item--selected' : ''}`}
                  key={field.key}
                >
                  <input
                    checked={selectedFields.includes(field.key)}
                    type="checkbox"
                    onChange={() => toggleDedupField(field.key)}
                  />
                  <span>
                    <Text strong>{field.label}</Text>
                    <Text code size="small">{field.key}</Text>
                  </span>
                </label>
              ))}
            </div>
            {fieldOptions.length === 0 ? (
              <Text type="tertiary" size="small">
                当前规则还没有可用于重复判断的映射字段，请先到字段映射里补齐字段。
              </Text>
            ) : null}
            <div className="dedup-template-preview">
              <Text type="tertiary" size="small">
                推荐优先使用 namespace + fingerprint；当前规则未映射 fingerprint 时，再使用 namespace + alert_name + labels.instance。
              </Text>
              <Text code>{dedupTemplate}</Text>
            </div>
          </>
        )}
      </Card>
    </div>
  );
}

function CurrentAlertsPage(props: {
  namespaces: NamespaceRow[];
  onOpenAlertEvents: (seed: AlertEventsSeed) => void;
}) {
  const [filters, setFilters] = useState<CurrentAlertFilters>({
    namespace: '',
  });
  const [currentAlerts, setCurrentAlerts] = useState<CurrentAlertRow[]>([]);
  const [currentAlertsLoading, setCurrentAlertsLoading] = useState(false);
  const [currentAlertSummary, setCurrentAlertSummary] = useState<ApiCurrentAlertSummary>(emptyCurrentAlertSummary);
  const [currentAlertSummaryLoading, setCurrentAlertSummaryLoading] = useState(false);
  const [selectedCurrentAlert, setSelectedCurrentAlert] = useState<CurrentAlertRow | null>(null);
  const [acknowledgementLoading, setAcknowledgementLoading] = useState(false);
  const currentAlertColumns = useMemo(() => buildCurrentAlertColumns(props.onOpenAlertEvents), [props.onOpenAlertEvents]);

  const updateFilter = useCallback(<Key extends keyof CurrentAlertFilters>(key: Key, value: CurrentAlertFilters[Key]) => {
    setFilters((current) => ({ ...current, [key]: value }));
  }, []);

  const loadCurrentAlerts = useCallback(async () => {
    setCurrentAlertsLoading(true);
    try {
      const response = await listCurrentAlerts({
        namespace: filters.namespace,
        limit: 500,
      });
      setCurrentAlerts(response.items.map(apiCurrentAlertToRow));
    } catch (error) {
      Toast.error({ content: `当前告警加载失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setCurrentAlertsLoading(false);
    }
  }, [filters]);

  const loadCurrentAlertSummary = useCallback(async () => {
    setCurrentAlertSummaryLoading(true);
    try {
      const response = await listCurrentAlertSummary({
        namespace: filters.namespace,
      });
      setCurrentAlertSummary(response);
    } catch (error) {
      Toast.error({ content: `当前告警统计加载失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setCurrentAlertSummaryLoading(false);
    }
  }, [filters.namespace]);

  const refreshCurrentAlertPage = useCallback(async () => {
    await Promise.all([loadCurrentAlerts(), loadCurrentAlertSummary()]);
  }, [loadCurrentAlerts, loadCurrentAlertSummary]);

  useEffect(() => {
    void loadCurrentAlerts();
  }, [loadCurrentAlerts]);

  useEffect(() => {
    void loadCurrentAlertSummary();
  }, [loadCurrentAlertSummary]);

  const namespaceChartData = useMemo<CurrentAlertNamespaceChartDatum[]>(() => (
    currentAlertSummary.namespaces.flatMap((item) => [
      { namespace: item.namespace, metric: '解析成功', count: item.success },
      { namespace: item.namespace, metric: '解析失败', count: item.failed },
    ])
  ), [currentAlertSummary.namespaces]);

  const namespaceChartSpec = useMemo(() => ({
    type: 'bar',
    data: [{ id: 'namespace-current-alert-summary', values: namespaceChartData }],
    xField: 'namespace',
    yField: 'count',
    seriesField: 'metric',
    stack: true,
    padding: { top: 12, right: 12, bottom: 12, left: 12 },
    legends: { visible: true, orient: 'bottom' },
    axes: [
      { orient: 'bottom', label: { autoHide: true, autoRotate: false } },
      { orient: 'left', tick: { tickCount: 4 }, min: 0 },
    ],
    tooltip: { visible: true },
  }), [namespaceChartData]);

  const copyCurrentAlertDetailJSON = useCallback(async (label: string, value: unknown) => {
    const copied = await copyTextToClipboard(JSON.stringify(value, null, 2));
    if (copied) {
      Toast.success({ content: `${label}已复制`, stack: true });
      return;
    }
    Toast.error({ content: `${label}复制失败，请手动复制 JSON`, stack: true });
  }, []);

  const syncCurrentAlertState = useCallback((state: ApiAlertState) => {
    setCurrentAlerts((current) => current.map((row) => applyAlertStateToCurrentAlertRow(row, state)));
    setSelectedCurrentAlert((current) => (current ? applyAlertStateToCurrentAlertRow(current, state) : current));
  }, []);

  const acknowledgeSelectedCurrentAlert = useCallback(async () => {
    if (!selectedCurrentAlert?.dedupKey) {
      Toast.warning({ content: '缺少 dedup_key，无法认领该告警', stack: true });
      return;
    }
    setAcknowledgementLoading(true);
    try {
      const state = await acknowledgeAlertEvent({
        namespace: selectedCurrentAlert.namespace,
        dedup_key: selectedCurrentAlert.dedupKey,
      });
      syncCurrentAlertState(state);
      void loadCurrentAlertSummary();
      Toast.success({ content: '告警已认领', stack: true });
    } catch (error) {
      Toast.error({ content: `认领告警失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setAcknowledgementLoading(false);
    }
  }, [loadCurrentAlertSummary, selectedCurrentAlert, syncCurrentAlertState]);

  const unacknowledgeSelectedCurrentAlert = useCallback(async () => {
    if (!selectedCurrentAlert?.dedupKey) {
      Toast.warning({ content: '缺少 dedup_key，无法取消认领该告警', stack: true });
      return;
    }
    setAcknowledgementLoading(true);
    try {
      const state = await unacknowledgeAlertEvent({
        namespace: selectedCurrentAlert.namespace,
        dedup_key: selectedCurrentAlert.dedupKey,
      });
      syncCurrentAlertState(state);
      void loadCurrentAlertSummary();
      Toast.success({ content: '已取消认领', stack: true });
    } catch (error) {
      Toast.error({ content: `取消认领失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setAcknowledgementLoading(false);
    }
  }, [loadCurrentAlertSummary, selectedCurrentAlert, syncCurrentAlertState]);

  return (
    <div className="current-alerts-page">
      <div className="content-heading current-alerts-heading">
        <div className="content-heading__row">
          <div className="content-heading__title">
            <Title heading={4} style={{ margin: 0 }}>
              当前告警
            </Title>
            <Text type="tertiary">Namespace 级总体统计与当前需处理告警明细</Text>
          </div>
          <div className="content-heading__actions current-alerts-heading__actions">
            <label className="current-alerts-namespace-filter">
              <span className="form-label">Namespace</span>
              <Select value={filters.namespace} onChange={(value) => updateFilter('namespace', String(value ?? ''))}>
                <Select.Option value="">所有 Namespace</Select.Option>
                {props.namespaces.map((namespace) => (
                  <Select.Option key={namespace.key} value={namespace.key}>
                    {namespace.displayName}
                  </Select.Option>
                ))}
              </Select>
            </label>
            <Button type="primary" icon={<IconSearch />} loading={currentAlertsLoading || currentAlertSummaryLoading} onClick={() => void refreshCurrentAlertPage()}>
              刷新
            </Button>
          </div>
        </div>
      </div>

      <div className="current-alerts-summary">
        <MetricCard title="接收总数" value={String(currentAlertSummary.total)} trend="所有 Namespace 入库消息" icon={<IconAlarm />} tone="blue" />
        <MetricCard title="解析成功" value={String(currentAlertSummary.success)} trend="字段映射成功的事件" icon={<IconPulse />} tone="green" />
        <MetricCard title="解析失败" value={String(currentAlertSummary.failed)} trend="全量入库的异常消息" icon={<IconAlertTriangle />} tone="red" />
        <MetricCard title="Firing 事件" value={String(currentAlertSummary.firing)} trend={`Resolved ${currentAlertSummary.resolved} 条`} icon={<IconUser />} tone="orange" />
      </div>

      <Card title="Namespace 总体分布" bodyStyle={{ padding: 16 }} bordered>
        {namespaceChartData.length > 0 ? (
          <div className="current-alerts-chart">
            <BarChart spec={namespaceChartSpec} height={240} />
          </div>
        ) : (
          <Text type="tertiary">暂无当前告警统计</Text>
        )}
      </Card>

      <Card
        title="当前告警"
        headerExtraContent={<Tag color="blue">{currentAlerts.length} 条</Tag>}
        bodyStyle={{ padding: 0 }}
        bordered
      >
        <Table
          className="current-alerts-table"
          columns={currentAlertColumns}
          dataSource={currentAlerts}
          empty="暂无当前告警"
          loading={currentAlertsLoading && currentAlerts.length === 0}
          onRow={(row) => ({
            onClick: () => {
              if (!row) {
                return;
              }
              setSelectedCurrentAlert(row);
            },
            title: '查看当前告警详情',
          })}
          pagination={false}
          rowKey="key"
          size="middle"
        />
      </Card>

      <SideSheet
        bodyStyle={{ padding: 0 }}
        className="alert-event-detail-drawer"
        onCancel={() => setSelectedCurrentAlert(null)}
        placement="right"
        title="当前告警详情"
        visible={Boolean(selectedCurrentAlert)}
        width={620}
      >
        {selectedCurrentAlert ? (
          <div className="alert-event-detail current-alert-detail">
            <section className="alert-event-ack-panel">
              <div className="alert-event-ack-panel__content">
                <Text strong>认领状态</Text>
                {selectedCurrentAlert.acknowledged ? (
                  <Text type="tertiary" size="small">
                    {selectedCurrentAlert.acknowledgedByName || '-'} / {selectedCurrentAlert.acknowledgedAt || '-'}
                  </Text>
                ) : (
                  <Text type="tertiary" size="small">未认领</Text>
                )}
              </div>
              {selectedCurrentAlert.acknowledged ? (
                <Button
                  loading={acknowledgementLoading}
                  onClick={() => void unacknowledgeSelectedCurrentAlert()}
                >
                  取消认领
                </Button>
              ) : (
                <Button
                  type="primary"
                  loading={acknowledgementLoading}
                  onClick={() => void acknowledgeSelectedCurrentAlert()}
                >
                  认领告警
                </Button>
              )}
            </section>
            <section className="alert-event-detail-section">
              <div className="alert-event-detail-section-header">
                <Title heading={6}>事件字段</Title>
                <Button
                  icon={<IconCopy />}
                  size="small"
                  onClick={() => void copyCurrentAlertDetailJSON('事件字段', buildCurrentAlertDetailFields(selectedCurrentAlert))}
                >
                  复制事件字段
                </Button>
              </div>
              <pre className="alert-event-detail-json">{JSON.stringify(buildCurrentAlertDetailFields(selectedCurrentAlert), null, 2)}</pre>
            </section>
          </div>
        ) : null}
      </SideSheet>
    </div>
  );
}

function AlertEventsPage(props: {
  namespaces: NamespaceRow[];
  initialSeed?: AlertEventsSeed | null;
  onInitialSeedApplied: () => void;
}) {
  const [filters, setFilters] = useState<AlertEventFilters>(() => ({ ...defaultAlertEventFilters, namespace: props.initialSeed?.namespace ?? '', lokiSqlQuery: props.initialSeed?.lokiSqlQuery ?? '' }));
  const [events, setEvents] = useState<AlertEventRow[]>([]);
  const [eventsLoading, setEventsLoading] = useState(false);
  const [lokiSqlSuggestions, setLokiSqlSuggestions] = useState<LokiSqlSuggestion[]>([]);
  const [lokiSqlCursorIndex, setLokiSqlCursorIndex] = useState(0);
  const [pendingSeedSearchID, setPendingSeedSearchID] = useState(0);
  const [selectedAlertEvent, setSelectedAlertEvent] = useState<AlertEventRow | null>(null);
  const [acknowledgementLoading, setAcknowledgementLoading] = useState(false);
  const lokiSqlValidationError = useMemo(() => validateLokiSqlQuery(normalizeLokiSqlQuery(filters.lokiSqlQuery)), [filters.lokiSqlQuery]);

  useEffect(() => {
    if (props.initialSeed) {
      setFilters((current) => ({
        ...current,
        namespace: props.initialSeed.namespace,
        lokiSqlQuery: props.initialSeed.lokiSqlQuery,
      }));
      setLokiSqlCursorIndex(props.initialSeed.lokiSqlQuery.length);
      if (props.initialSeed.lokiSqlQuery.trim() !== '') {
        setPendingSeedSearchID((current) => current + 1);
      }
      props.onInitialSeedApplied();
    }
  }, [props.initialSeed, props.onInitialSeedApplied]);

  const copyAlertEventDetailJSON = useCallback(async (label: string, value: unknown) => {
    const copied = await copyTextToClipboard(JSON.stringify(value, null, 2));
    if (copied) {
      Toast.success({ content: `${label}已复制`, stack: true });
      return;
    }
    Toast.error({ content: `${label}复制失败，请手动复制 JSON`, stack: true });
  }, []);

  const syncAlertState = useCallback((state: ApiAlertState) => {
    setEvents((current) => current.map((row) => applyAlertStateToRow(row, state)));
    setSelectedAlertEvent((current) => (current ? applyAlertStateToRow(current, state) : current));
  }, []);

  const acknowledgeSelectedAlertEvent = useCallback(async () => {
    if (!selectedAlertEvent?.dedupKey) {
      Toast.warning({ content: '缺少 dedup_key，无法认领该事件', stack: true });
      return;
    }
    setAcknowledgementLoading(true);
    try {
      const state = await acknowledgeAlertEvent({
        namespace: selectedAlertEvent.namespace,
        dedup_key: selectedAlertEvent.dedupKey,
      });
      syncAlertState(state);
      Toast.success({ content: '事件已认领', stack: true });
    } catch (error) {
      Toast.error({ content: `认领事件失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setAcknowledgementLoading(false);
    }
  }, [selectedAlertEvent, syncAlertState]);

  const unacknowledgeSelectedAlertEvent = useCallback(async () => {
    if (!selectedAlertEvent?.dedupKey) {
      Toast.warning({ content: '缺少 dedup_key，无法取消认领该事件', stack: true });
      return;
    }
    setAcknowledgementLoading(true);
    try {
      const state = await unacknowledgeAlertEvent({
        namespace: selectedAlertEvent.namespace,
        dedup_key: selectedAlertEvent.dedupKey,
      });
      syncAlertState(state);
      Toast.success({ content: '已取消认领', stack: true });
    } catch (error) {
      Toast.error({ content: `取消认领失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setAcknowledgementLoading(false);
    }
  }, [selectedAlertEvent, syncAlertState]);

  const updateFilter = useCallback(<Key extends keyof AlertEventFilters>(key: Key, value: AlertEventFilters[Key]) => {
    setFilters((current) => ({ ...current, [key]: value }));
  }, []);

  const resetAlertEventConditions = useCallback(() => {
    setFilters((current) => ({ ...current, ...defaultAlertEventConditions }));
  }, []);

  const applyLokiSqlSuggestion = useCallback((item: string | number | LokiSqlSuggestion) => {
    if (typeof item === 'object' && item !== null && 'value' in item) {
      updateFilter('lokiSqlQuery', item.value);
      setLokiSqlCursorIndex(item.cursorIndex ?? item.value.length);
      return;
    }
    const nextQuery = String(item);
    updateFilter('lokiSqlQuery', nextQuery);
    setLokiSqlCursorIndex(nextQuery.length);
  }, [updateFilter]);

  const updateLokiSqlQuery = useCallback((value: string | number) => {
    const nextQuery = String(value);
    updateFilter('lokiSqlQuery', nextQuery);
    setLokiSqlCursorIndex((current) => clampTextCursorIndex(nextQuery, current));
  }, [updateFilter]);

  const syncLokiSqlCursorFromEvent = useCallback((event: ReactSyntheticEvent) => {
    const cursorIndex = getTextInputCursorIndex(event);
    if (cursorIndex !== null) {
      setLokiSqlCursorIndex(cursorIndex);
    }
  }, []);

  const loadAlertEvents = useCallback(async () => {
    if (lokiSqlValidationError) {
      return;
    }
    setEventsLoading(true);
    const timeRange = buildAlertEventTimeRange(filters.timeWindow);
    const normalizedLokiSqlQuery = normalizeLokiSqlQuery(filters.lokiSqlQuery);
    const hasLokiSqlQuery = filters.lokiSqlQuery.trim() !== '';
    try {
      const response = await listAlertEvents({
        query: normalizedLokiSqlQuery,
        namespace: hasLokiSqlQuery ? undefined : filters.namespace,
        status: hasLokiSqlQuery ? undefined : filters.status,
        severity: hasLokiSqlQuery ? undefined : filters.severity,
        parse_status: hasLokiSqlQuery ? undefined : filters.parseStatus,
        start: timeRange.start,
        end: timeRange.end,
        limit: filters.limit,
      });
      setEvents(response.items.map(apiAlertEventToRow));
    } catch (error) {
      Toast.error({ content: `告警事件加载失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setEventsLoading(false);
    }
  }, [filters, lokiSqlValidationError]);

  useEffect(() => {
    if (filters.lokiSqlQuery.trim() !== '') {
      return;
    }
    void loadAlertEvents();
  }, [filters.namespace, filters.status, filters.severity, filters.parseStatus, filters.timeWindow, filters.limit]);

  useEffect(() => {
    if (pendingSeedSearchID <= 0) {
      return;
    }
    void loadAlertEvents();
  }, [loadAlertEvents, pendingSeedSearchID]);

  useEffect(() => {
    const context = getLokiSqlCompletionContext(filters.lokiSqlQuery, lokiSqlCursorIndex);
    if (!context) {
      setLokiSqlSuggestions([]);
      return;
    }
    if (context.kind === 'operator') {
      setLokiSqlSuggestions(buildLokiSqlSuggestionItems(filters.lokiSqlQuery, context, []));
      return;
    }

    let active = true;
    const timeoutID = window.setTimeout(async () => {
      const timeRange = buildAlertEventTimeRange(filters.timeWindow);
      try {
        const response = await listAlertEventSuggestions({
          kind: context.kind === 'label_value' ? 'label_value' : 'label',
          label: context.label,
          prefix: context.prefix,
          start: timeRange.start,
          end: timeRange.end,
          limit: 20,
        });
        if (active) {
          setLokiSqlSuggestions(buildLokiSqlSuggestionItems(filters.lokiSqlQuery, context, response.items));
        }
      } catch {
        if (active) {
          setLokiSqlSuggestions([]);
        }
      }
    }, 180);

    return () => {
      active = false;
      window.clearTimeout(timeoutID);
    };
  }, [filters.lokiSqlQuery, filters.timeWindow, lokiSqlCursorIndex]);

  return (
    <div className="alert-events-page">
      <div className="alert-events-toolbar">
        <label className="form-field">
          <span className="form-label">时间范围</span>
          <Select value={filters.timeWindow} onChange={(value) => updateFilter('timeWindow', value as AlertEventTimeWindow)}>
            <Select.Option value="1h">最近 1 小时</Select.Option>
            <Select.Option value="6h">最近 6 小时</Select.Option>
            <Select.Option value="24h">最近 24 小时</Select.Option>
            <Select.Option value="7d">最近 7 天</Select.Option>
          </Select>
        </label>
        <label className="form-field">
          <span className="form-label">Namespace</span>
          <Select placeholder="全部" showClear value={filters.namespace || undefined} onChange={(value) => updateFilter('namespace', String(value ?? ''))}>
            {props.namespaces.map((namespace) => (
              <Select.Option key={namespace.key} value={namespace.key}>
                {namespace.displayName}
              </Select.Option>
            ))}
          </Select>
        </label>
        <label className="form-field">
          <span className="form-label">状态</span>
          <Select placeholder="全部" showClear value={filters.status || undefined} onChange={(value) => updateFilter('status', String(value ?? ''))}>
            <Select.Option value="firing">firing</Select.Option>
            <Select.Option value="resolved">resolved</Select.Option>
            <Select.Option value="unknown">unknown</Select.Option>
          </Select>
        </label>
        <label className="form-field">
          <span className="form-label">等级</span>
          <Select placeholder="全部" showClear value={filters.severity || undefined} onChange={(value) => updateFilter('severity', String(value ?? ''))}>
            <Select.Option value="critical">critical</Select.Option>
            <Select.Option value="warning">warning</Select.Option>
            <Select.Option value="info">info</Select.Option>
          </Select>
        </label>
        <label className="form-field">
          <span className="form-label">解析</span>
          <Select placeholder="全部" showClear value={filters.parseStatus || undefined} onChange={(value) => updateFilter('parseStatus', String(value ?? ''))}>
            <Select.Option value="success">成功</Select.Option>
            <Select.Option value="failed">失败</Select.Option>
          </Select>
        </label>
        <div className="alert-events-condition-reset">
          <Button icon={<IconRestore />} onClick={resetAlertEventConditions}>
            还原
          </Button>
        </div>
        <label className="form-field alert-events-lokisql">
          <span className="form-label">LokiSQL</span>
          <div
            onFocusCapture={syncLokiSqlCursorFromEvent}
            onKeyUpCapture={syncLokiSqlCursorFromEvent}
            onMouseUpCapture={syncLokiSqlCursorFromEvent}
          >
            <LokiSqlAutoComplete
              className="loki-sql-autocomplete"
              data={lokiSqlSuggestions}
              emptyContent={null}
              placeholder='输入查询条件，如 namespace="test01"'
              renderItem={renderLokiSqlSuggestion}
              renderSelectedItem={(item) => item.value}
              showClear
              value={filters.lokiSqlQuery}
              onChange={updateLokiSqlQuery}
              onSearch={updateLokiSqlQuery}
              onSelect={applyLokiSqlSuggestion}
              onSelectWithObject
            />
          </div>
          {lokiSqlValidationError ? (
            <Text className="alert-events-query-error" type="danger" size="small">
              {lokiSqlValidationError}
            </Text>
          ) : null}
        </label>
        <div className="alert-events-toolbar__actions">
          <Button type="primary" icon={<IconSearch />} disabled={Boolean(lokiSqlValidationError)} loading={eventsLoading} onClick={() => void loadAlertEvents()}>
            查询
          </Button>
        </div>
      </div>

      <Card
        title="Loki 事件"
        headerExtraContent={(
          <Space className="alert-events-card-actions" spacing={8}>
            <Tag color="blue">{events.length} 条</Tag>
            <Select
              className="alert-events-limit-select"
              size="small"
              value={filters.limit}
              onChange={(value) => updateFilter('limit', Number(value) as AlertEventLimit)}
            >
              <Select.Option value={50}>50 条</Select.Option>
              <Select.Option value={100}>100 条</Select.Option>
              <Select.Option value={200}>200 条</Select.Option>
              <Select.Option value={500}>500 条</Select.Option>
            </Select>
          </Space>
        )}
        bodyStyle={{ padding: 0 }}
        bordered
      >
        <Table
          className="alert-events-table"
          columns={alertEventColumns}
          dataSource={events}
          empty="暂无 Loki 告警事件"
          loading={eventsLoading && events.length === 0}
          onRow={(row) => ({
            onClick: () => {
              if (!row) {
                return;
              }
              setSelectedAlertEvent(row);
            },
            title: '查看原始事件信息',
          })}
          pagination={false}
          rowKey="key"
          size="middle"
        />
      </Card>
      <SideSheet
        bodyStyle={{ padding: 0 }}
        className="alert-event-detail-drawer"
        onCancel={() => setSelectedAlertEvent(null)}
        placement="right"
        title="原始事件信息"
        visible={Boolean(selectedAlertEvent)}
        width={620}
      >
        {selectedAlertEvent ? (
          <div className="alert-event-detail">
            <section className="alert-event-ack-panel">
              <div className="alert-event-ack-panel__content">
                <Text strong>认领状态</Text>
                {selectedAlertEvent.acknowledged ? (
                  <Text type="tertiary" size="small">
                    {selectedAlertEvent.acknowledgedByName || '-'} / {selectedAlertEvent.acknowledgedAt || '-'}
                  </Text>
                ) : (
                  <Text type="tertiary" size="small">未认领</Text>
                )}
              </div>
              {selectedAlertEvent.acknowledged ? (
                <Button
                  disabled={!selectedAlertEvent.dedupKey}
                  loading={acknowledgementLoading}
                  onClick={() => void unacknowledgeSelectedAlertEvent()}
                >
                  取消认领
                </Button>
              ) : (
                <Button
                  type="primary"
                  disabled={!selectedAlertEvent.dedupKey}
                  loading={acknowledgementLoading}
                  onClick={() => void acknowledgeSelectedAlertEvent()}
                >
                  认领事件
                </Button>
              )}
            </section>
            <section className="alert-event-detail-section">
              <div className="alert-event-detail-section-header">
                <Title heading={6}>事件字段</Title>
                <Button
                  icon={<IconCopy />}
                  size="small"
                  onClick={() => void copyAlertEventDetailJSON('事件字段', buildAlertEventDetailFields(selectedAlertEvent))}
                >
                  复制事件字段
                </Button>
              </div>
              <pre className="alert-event-detail-json">{JSON.stringify(buildAlertEventDetailFields(selectedAlertEvent), null, 2)}</pre>
            </section>
            <section className="alert-event-detail-section">
              <div className="alert-event-detail-section-header">
                <Title heading={6}>来源数据</Title>
                <Button
                  disabled={!selectedAlertEvent.rawStored}
                  icon={<IconCopy />}
                  size="small"
                  onClick={() => void copyAlertEventDetailJSON('来源数据', selectedAlertEvent.raw)}
                >
                  复制来源数据
                </Button>
              </div>
              {selectedAlertEvent.rawStored ? (
                <pre className="alert-event-detail-json">{JSON.stringify(selectedAlertEvent.raw, null, 2)}</pre>
              ) : (
                <Text type="tertiary">成功解析事件未保存来源数据</Text>
              )}
            </section>
          </div>
        ) : null}
      </SideSheet>
    </div>
  );
}

function roleLabel(role: ApiUserRole) {
  return role === 'admin' ? '管理员' : '只读用户';
}

function normalizeSelectNumberList(value: unknown): number[] {
  const values = Array.isArray(value) ? value : value === undefined || value === null || value === '' ? [] : [value];
  return values
    .map((item) => Number(item))
    .filter((item) => Number.isFinite(item) && item > 0);
}

function LoginPage(props: { onLoggedIn: (user: ApiUser) => void }) {
  const [form, setForm] = useState<LoginFormState>(defaultLoginForm);
  const [loading, setLoading] = useState(false);

  const updateForm = useCallback((field: keyof LoginFormState, value: string) => {
    setForm((current) => ({ ...current, [field]: value }));
  }, []);

  const handleLogin = useCallback(async () => {
    if (!form.username.trim() || !form.password) {
      Toast.warning({ content: '请输入用户名和密码', stack: true });
      return;
    }
    setLoading(true);
    try {
      const response = await login({ username: form.username.trim(), password: form.password });
      setAuthToken(response.token);
      props.onLoggedIn(response.user);
      Toast.success({ content: '登录成功', stack: true });
    } catch (error) {
      Toast.error({ content: `登录失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setLoading(false);
    }
  }, [form.password, form.username, props]);

  return (
    <Layout className="app-shell login-shell">
      <Content className="login-page">
        <div className="login-panel">
          <div className="login-brand">
            <span className="login-brand__mark">
              <IconBell />
            </span>
            <div>
              <Title heading={3} style={{ margin: 0 }}>
                AlertFlow
              </Title>
              <Text type="tertiary">告警接入与事件治理平台</Text>
            </div>
          </div>
          <form
            className="login-form"
            onSubmit={(event) => {
              event.preventDefault();
              void handleLogin();
            }}
          >
            <label className="form-field">
              <span className="form-label">用户名</span>
              <Input
                autoFocus
                prefix={<IconUser />}
                value={form.username}
                onChange={(value) => updateForm('username', value)}
              />
            </label>
            <label className="form-field">
              <span className="form-label">密码</span>
              <Input
                prefix={<IconLockStroked />}
                type="password"
                value={form.password}
                onChange={(value) => updateForm('password', value)}
              />
            </label>
            <Button block htmlType="submit" loading={loading} type="primary">
              登录
            </Button>
          </form>
        </div>
      </Content>
    </Layout>
  );
}

function UserManagementPanel(props: { currentUser: ApiUser }) {
  const isAdmin = props.currentUser.role === 'admin';
  const [identityLoading, setIdentityLoading] = useState(false);
  const [users, setUsers] = useState<ApiUser[]>([]);
  const [userGroups, setUserGroupRows] = useState<ApiUserGroup[]>([]);
  const [userModalVisible, setUserModalVisible] = useState(false);
  const [userSaving, setUserSaving] = useState(false);
  const [userForm, setUserForm] = useState<UserFormState>(defaultUserForm);
  const [editingGroupsUser, setEditingGroupsUser] = useState<ApiUser | null>(null);
  const [editingGroupIDs, setEditingGroupIDs] = useState<number[]>([]);
  const [resetPasswordUser, setResetPasswordUser] = useState<ApiUser | null>(null);
  const [resetPasswordValue, setResetPasswordValue] = useState('');
  const [groupModalVisible, setGroupModalVisible] = useState(false);
  const [editingGroup, setEditingGroup] = useState<ApiUserGroup | null>(null);
  const [groupForm, setGroupForm] = useState<UserGroupFormState>(defaultUserGroupForm);
  const [groupSaving, setGroupSaving] = useState(false);

  const loadIdentityData = useCallback(async () => {
    if (!isAdmin) {
      return;
    }
    setIdentityLoading(true);
    try {
      const [usersResponse, groupsResponse] = await Promise.all([listUsers(), listUserGroups()]);
      setUsers(usersResponse.items);
      setUserGroupRows(groupsResponse.items);
    } catch (error) {
      Toast.error({ content: `用户数据加载失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setIdentityLoading(false);
    }
  }, [isAdmin]);

  useEffect(() => {
    void loadIdentityData();
  }, [loadIdentityData]);

  const updateUserForm = useCallback((field: keyof UserFormState, value: UserFormState[keyof UserFormState]) => {
    setUserForm((current) => ({ ...current, [field]: value }));
  }, []);

  const updateGroupForm = useCallback((field: keyof UserGroupFormState, value: string) => {
    setGroupForm((current) => ({ ...current, [field]: value }));
  }, []);

  const openCreateUser = useCallback(() => {
    setUserForm(defaultUserForm);
    setUserModalVisible(true);
  }, []);

  const handleCreateUser = useCallback(async () => {
    if (!userForm.username.trim() || !userForm.password) {
      Toast.warning({ content: '用户名和密码不能为空', stack: true });
      return;
    }
    setUserSaving(true);
    try {
      await createUser({
        username: userForm.username.trim(),
        display_name: userForm.displayName.trim(),
        role: userForm.role,
        password: userForm.password,
        group_ids: userForm.groupIDs,
      });
      Toast.success({ content: '用户已创建', stack: true });
      setUserModalVisible(false);
      setUserForm(defaultUserForm);
      await loadIdentityData();
    } catch (error) {
      Toast.error({ content: `创建用户失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setUserSaving(false);
    }
  }, [loadIdentityData, userForm]);

  const handleSetUserEnabled = useCallback(async (user: ApiUser, enabled: boolean) => {
    try {
      const updated = await setUserEnabled(user.id, { enabled });
      setUsers((current) => current.map((item) => (item.id === updated.id ? updated : item)));
      Toast.success({ content: enabled ? '用户已启用' : '用户已停用', stack: true });
    } catch (error) {
      Toast.error({ content: `用户状态更新失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    }
  }, []);

  const handleSaveUserGroups = useCallback(async () => {
    if (!editingGroupsUser) {
      return;
    }
    setUserSaving(true);
    try {
      const updated = await setUserGroups(editingGroupsUser.id, { group_ids: editingGroupIDs });
      setUsers((current) => current.map((item) => (item.id === updated.id ? updated : item)));
      setEditingGroupsUser(null);
      setEditingGroupIDs([]);
      Toast.success({ content: '用户组已更新', stack: true });
    } catch (error) {
      Toast.error({ content: `用户组更新失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setUserSaving(false);
    }
  }, [editingGroupIDs, editingGroupsUser]);

  const handleResetPassword = useCallback(async () => {
    if (!resetPasswordUser || !resetPasswordValue) {
      Toast.warning({ content: '请输入新密码', stack: true });
      return;
    }
    setUserSaving(true);
    try {
      await resetUserPassword(resetPasswordUser.id, { password: resetPasswordValue });
      setResetPasswordUser(null);
      setResetPasswordValue('');
      Toast.success({ content: '密码已重置', stack: true });
    } catch (error) {
      Toast.error({ content: `重置密码失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setUserSaving(false);
    }
  }, [resetPasswordUser, resetPasswordValue]);

  const openCreateGroup = useCallback(() => {
    setEditingGroup(null);
    setGroupForm(defaultUserGroupForm);
    setGroupModalVisible(true);
  }, []);

  const openEditGroup = useCallback((group: ApiUserGroup) => {
    setEditingGroup(group);
    setGroupForm({
      name: group.name,
      displayName: group.display_name,
      description: group.description,
    });
    setGroupModalVisible(true);
  }, []);

  const handleSaveGroup = useCallback(async () => {
    if (!groupForm.name.trim()) {
      Toast.warning({ content: '用户组标识不能为空', stack: true });
      return;
    }
    setGroupSaving(true);
    try {
      const payload = {
        name: groupForm.name.trim(),
        display_name: groupForm.displayName.trim(),
        description: groupForm.description.trim(),
      };
      if (editingGroup) {
        await updateUserGroup(editingGroup.id, payload);
        Toast.success({ content: '用户组已更新', stack: true });
      } else {
        await createUserGroup(payload);
        Toast.success({ content: '用户组已创建', stack: true });
      }
      setGroupModalVisible(false);
      setEditingGroup(null);
      setGroupForm(defaultUserGroupForm);
      await loadIdentityData();
    } catch (error) {
      Toast.error({ content: `保存用户组失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setGroupSaving(false);
    }
  }, [editingGroup, groupForm, loadIdentityData]);

  const confirmDeleteGroup = useCallback((group: ApiUserGroup) => {
    Modal.confirm({
      title: `删除用户组 ${group.display_name || group.name}`,
      content: '删除后会从已关联用户中移除该用户组。',
      okText: '删除',
      cancelText: '取消',
      okButtonProps: { type: 'danger' },
      onOk: async () => {
        try {
          await deleteUserGroup(group.id);
          Toast.success({ content: '用户组已删除', stack: true });
          await loadIdentityData();
        } catch (error) {
          Toast.error({ content: `删除用户组失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
        }
      },
    });
  }, [loadIdentityData]);

  if (!isAdmin) {
    return (
      <Card title="用户管理" bordered>
        <Text type="tertiary">当前账号没有用户管理权限。</Text>
      </Card>
    );
  }

  const UserEnabledSwitch = Switch;
  const userColumns: Array<Record<string, unknown>> = [
    {
      title: '用户',
      dataIndex: 'username',
      render: (_: string, row: ApiUser) => (
        <Space vertical spacing={2} align="start">
          <Text strong>{row.display_name || row.username}</Text>
          <Text code size="small">{row.username}</Text>
        </Space>
      ),
    },
    {
      title: '角色',
      dataIndex: 'role',
      width: 112,
      render: (value: ApiUserRole) => <Tag color={value === 'admin' ? 'red' : 'blue'}>{roleLabel(value)}</Tag>,
    },
    {
      title: '状态',
      dataIndex: 'enabled',
      width: 96,
      render: (value: boolean) => <Tag color={value ? 'green' : 'grey'}>{value ? '启用中' : '已停用'}</Tag>,
    },
    {
      title: '用户组',
      dataIndex: 'groups',
      render: (_: ApiUserGroup[], row: ApiUser) => (
        <Space wrap spacing={4}>
          {row.groups.length > 0 ? row.groups.map((group) => (
            <Tag key={group.id} color="light-blue">{group.display_name || group.name}</Tag>
          )) : <Text type="tertiary">-</Text>}
        </Space>
      ),
    },
    {
      title: '操作',
      dataIndex: 'actions',
      width: 260,
      render: (_: string, row: ApiUser) => (
        <Space spacing={6}>
          <UserEnabledSwitch
            aria-label={`${row.username} ${row.enabled ? '停用' : '启用'}`}
            checked={row.enabled}
            disabled={row.id === props.currentUser.id}
            onChange={(enabled) => void handleSetUserEnabled(row, enabled)}
            size="small"
          />
          <Button
            size="small"
            theme="borderless"
            onClick={() => {
              setEditingGroupsUser(row);
              setEditingGroupIDs(row.groups.map((group) => group.id));
            }}
          >
            用户组
          </Button>
          <Button
            size="small"
            theme="borderless"
            onClick={() => {
              setResetPasswordUser(row);
              setResetPasswordValue('');
            }}
          >
            重置密码
          </Button>
        </Space>
      ),
    },
  ];

  const groupColumns: Array<Record<string, unknown>> = [
    {
      title: '用户组',
      dataIndex: 'display_name',
      render: (_: string, row: ApiUserGroup) => (
        <Space vertical spacing={2} align="start">
          <Text strong>{row.display_name || row.name}</Text>
          <Text code size="small">{row.name}</Text>
        </Space>
      ),
    },
    {
      title: '描述',
      dataIndex: 'description',
      render: (value: string) => <Text type={value ? 'primary' : 'tertiary'}>{value || '-'}</Text>,
    },
    {
      title: '操作',
      dataIndex: 'actions',
      width: 150,
      render: (_: string, row: ApiUserGroup) => (
        <Space spacing={6}>
          <Button size="small" theme="borderless" onClick={() => openEditGroup(row)}>编辑</Button>
          <Button size="small" theme="borderless" type="danger" onClick={() => confirmDeleteGroup(row)}>删除</Button>
        </Space>
      ),
    },
  ];

  return (
    <>
      <div className="identity-grid">
        <Card
          title="用户管理"
          headerExtraContent={(
            <Button icon={<IconUserAdd />} size="small" type="primary" onClick={openCreateUser}>
              新建用户
            </Button>
          )}
          bodyStyle={{ padding: 0 }}
          bordered
        >
          <Table columns={userColumns} dataSource={users} loading={identityLoading} pagination={false} rowKey="id" size="middle" />
        </Card>

        <Card
          title="用户组"
          headerExtraContent={(
            <Button icon={<IconUserGroup />} size="small" onClick={openCreateGroup}>
              新建用户组
            </Button>
          )}
          bodyStyle={{ padding: 0 }}
          bordered
        >
          <Table columns={groupColumns} dataSource={userGroups} loading={identityLoading} pagination={false} rowKey="id" size="middle" />
        </Card>
      </div>

      <Modal
        title="新建用户"
        visible={userModalVisible}
        onOk={() => void handleCreateUser()}
        onCancel={() => {
          if (!userSaving) {
            setUserModalVisible(false);
          }
        }}
        okText="创建"
        cancelText="取消"
        confirmLoading={userSaving}
        maskClosable={false}
        width={720}
      >
        <div className="identity-form form-grid">
          <label className="form-field">
            <span className="form-label">用户名</span>
            <Input value={userForm.username} onChange={(value) => updateUserForm('username', value)} />
          </label>
          <label className="form-field">
            <span className="form-label">显示名称</span>
            <Input value={userForm.displayName} onChange={(value) => updateUserForm('displayName', value)} />
          </label>
          <label className="form-field">
            <span className="form-label">角色</span>
            <Select value={userForm.role} onChange={(value) => updateUserForm('role', value as ApiUserRole)}>
              <Select.Option value="viewer">只读用户</Select.Option>
              <Select.Option value="admin">管理员</Select.Option>
            </Select>
          </label>
          <label className="form-field">
            <span className="form-label">初始密码</span>
            <Input type="password" value={userForm.password} onChange={(value) => updateUserForm('password', value)} />
          </label>
          <label className="form-field form-field--wide">
            <span className="form-label">用户组</span>
            <Select
              multiple
              placeholder="选择用户组"
              value={userForm.groupIDs}
              onChange={(value) => updateUserForm('groupIDs', normalizeSelectNumberList(value))}
            >
              {userGroups.map((group) => (
                <Select.Option key={group.id} value={group.id}>
                  {group.display_name || group.name}
                </Select.Option>
              ))}
            </Select>
          </label>
        </div>
      </Modal>

      <Modal
        title={editingGroupsUser ? `编辑 ${editingGroupsUser.display_name || editingGroupsUser.username} 的用户组` : '编辑用户组'}
        visible={Boolean(editingGroupsUser)}
        onOk={() => void handleSaveUserGroups()}
        onCancel={() => {
          if (!userSaving) {
            setEditingGroupsUser(null);
            setEditingGroupIDs([]);
          }
        }}
        okText="保存"
        cancelText="取消"
        confirmLoading={userSaving}
        width={560}
      >
        <label className="form-field">
          <span className="form-label">用户组</span>
          <Select
            multiple
            placeholder="选择用户组"
            value={editingGroupIDs}
            onChange={(value) => setEditingGroupIDs(normalizeSelectNumberList(value))}
          >
            {userGroups.map((group) => (
              <Select.Option key={group.id} value={group.id}>
                {group.display_name || group.name}
              </Select.Option>
            ))}
          </Select>
        </label>
      </Modal>

      <Modal
        title={resetPasswordUser ? `重置 ${resetPasswordUser.display_name || resetPasswordUser.username} 的密码` : '重置密码'}
        visible={Boolean(resetPasswordUser)}
        onOk={() => void handleResetPassword()}
        onCancel={() => {
          if (!userSaving) {
            setResetPasswordUser(null);
            setResetPasswordValue('');
          }
        }}
        okText="保存"
        cancelText="取消"
        confirmLoading={userSaving}
        width={520}
      >
        <label className="form-field">
          <span className="form-label">新密码</span>
          <Input type="password" value={resetPasswordValue} onChange={setResetPasswordValue} />
        </label>
      </Modal>

      <Modal
        title={editingGroup ? '编辑用户组' : '新建用户组'}
        visible={groupModalVisible}
        onOk={() => void handleSaveGroup()}
        onCancel={() => {
          if (!groupSaving) {
            setGroupModalVisible(false);
            setEditingGroup(null);
          }
        }}
        okText={editingGroup ? '保存' : '创建'}
        cancelText="取消"
        confirmLoading={groupSaving}
        width={640}
      >
        <div className="identity-form form-grid">
          <label className="form-field">
            <span className="form-label">标识</span>
            <Input
              disabled={Boolean(editingGroup)}
              value={groupForm.name}
              onChange={(value) => updateGroupForm('name', value)}
            />
          </label>
          <label className="form-field">
            <span className="form-label">显示名称</span>
            <Input value={groupForm.displayName} onChange={(value) => updateGroupForm('displayName', value)} />
          </label>
          <label className="form-field form-field--wide">
            <span className="form-label">描述</span>
            <TextArea
              autosize={{ minRows: 3, maxRows: 5 }}
              value={groupForm.description}
              onChange={(value) => updateGroupForm('description', value)}
            />
          </label>
        </div>
      </Modal>
    </>
  );
}

export function App() {
  const [authReady, setAuthReady] = useState(false);
  const [currentUser, setCurrentUser] = useState<ApiUser | null>(null);
  const [routeState, setRouteState] = useState<RouteState>(() =>
    typeof window === 'undefined' ? defaultRouteState : parseRouteHash(window.location.hash),
  );
  const [namespaceRows, setNamespaceRows] = useState<NamespaceRow[]>([]);
  const [namespacesLoading, setNamespacesLoading] = useState(false);
  const [standardFields, setStandardFields] = useState<StandardField[]>([]);
  const [standardFieldsLoading, setStandardFieldsLoading] = useState(false);
  const [standardFieldVisible, setStandardFieldVisible] = useState(false);
  const [standardFieldSaving, setStandardFieldSaving] = useState(false);
  const [standardFieldForm, setStandardFieldForm] = useState<CreateStandardFieldRequest>({ key: '', display_name: '', data_type: 'string', required: false, description: '' });
  const [editingStandardFieldKey, setEditingStandardFieldKey] = useState<string | null>(null);
  const [editStandardFieldForm, setEditStandardFieldForm] = useState<UpdateStandardFieldRequest>({ display_name: '', data_type: 'string', required: false, description: '' });
  const [deletingStandardFieldKey, setDeletingStandardFieldKey] = useState<string | null>(null);
  const [createVisible, setCreateVisible] = useState(false);
  const [createLoading, setCreateLoading] = useState(false);
  const [editingNamespaceKey, setEditingNamespaceKey] = useState<string | null>(null);
  const [deletingNamespaceKey, setDeletingNamespaceKey] = useState<string | null>(null);
  const [updatingNamespaceEnabledKey, setUpdatingNamespaceEnabledKey] = useState<string | null>(null);
  const [alertEventsInitialSeed, setAlertEventsInitialSeed] = useState<AlertEventsSeed | null>(null);
  const [namespaceForm, setNamespaceForm] = useState<NamespaceFormState>(defaultNamespaceForm);
  const [eventBuildRuleCheckIntervalSeconds, setEventBuildRuleCheckIntervalSeconds] = useState(() => {
    const stored = Number(window.localStorage.getItem('alertflow.eventBuildRuleCheckIntervalSeconds'));
    return Number.isFinite(stored) && stored > 0 ? stored : 60;
  });
  const activeNavKey = routeState.activeNavKey;
  const selectedNamespaceKey = routeState.selectedNamespaceKey;
  const namespacePage = routeState.namespacePage;
  const shouldAutoRefreshNamespaces = activeNavKey !== 'rules';
  const currentRouteHash = useMemo(() => buildRouteHash({ activeNavKey, selectedNamespaceKey, namespacePage }), [activeNavKey, namespacePage, selectedNamespaceKey]);

  const handleSessionExpired = useCallback((error: unknown) => {
    const message = error instanceof Error ? error.message : '';
    if (message.includes('未登录') || message.includes('登录已过期') || message.includes('401')) {
      clearAuthToken();
      setCurrentUser(null);
      setNamespaceRows([]);
      setStandardFields([]);
      return true;
    }
    return false;
  }, []);

  const setActiveNavKey = useCallback((activeNavKey: NavKey) => {
    setRouteState((current) => ({ ...current, activeNavKey, namespacePage: 'detail' }));
  }, []);

  const setSelectedNamespaceKey = useCallback((selectedNamespaceKey: string | null) => {
    setRouteState((current) => ({ ...current, selectedNamespaceKey, namespacePage: 'detail' }));
  }, []);

  const setNamespacePage = useCallback((namespacePage: RouteState['namespacePage']) => {
    setRouteState((current) => ({ ...current, namespacePage }));
  }, []);

  const loadNamespaceRows = useCallback(async (options?: { silent?: boolean }) => {
    const silent = options?.silent ?? false;
    if (!currentUser) {
      return;
    }
    if (!silent) {
      setNamespacesLoading(true);
    }
    try {
      const response = await listNamespaces();
      setNamespaceRows(response.items.map(namespaceToRow));
    } catch (error) {
      if (handleSessionExpired(error)) {
        return;
      }
      if (!silent) {
        Toast.error({ content: `Namespace 加载失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
      }
    } finally {
      if (!silent) {
        setNamespacesLoading(false);
      }
    }
  }, [currentUser, handleSessionExpired]);

  const loadStandardFieldRows = useCallback(async () => {
    if (!currentUser) {
      return;
    }
    setStandardFieldsLoading(true);
    try {
      const response = await listStandardFields();
      setStandardFields(response.items);
    } catch (error) {
      if (handleSessionExpired(error)) {
        return;
      }
      Toast.error({ content: `标准字库加载失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setStandardFieldsLoading(false);
    }
  }, [currentUser, handleSessionExpired]);

  const handleCreateStandardField = useCallback(async () => {
    setStandardFieldSaving(true);
    try {
      await createStandardField(standardFieldForm);
      setStandardFieldVisible(false);
      setStandardFieldForm({ key: '', display_name: '', data_type: 'string', required: false, description: '' });
      Toast.success({ content: '标准字段创建成功' });
      void loadStandardFieldRows();
    } catch (error) {
      if (handleSessionExpired(error)) {
        return;
      }
      Toast.error({ content: `创建失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setStandardFieldSaving(false);
    }
  }, [standardFieldForm, handleSessionExpired, loadStandardFieldRows]);

  const updateStandardFieldForm = useCallback((field: keyof CreateStandardFieldRequest, value: string | boolean | number) => {
    setStandardFieldForm((current) => ({ ...current, [field]: value }));
  }, []);

  const updateEditForm = useCallback((field: keyof UpdateStandardFieldRequest, value: string | boolean | number) => {
    setEditStandardFieldForm((current) => ({ ...current, [field]: value }));
  }, []);

  const openEditStandardField = useCallback((field: StandardField) => {
    setEditingStandardFieldKey(field.key);
    setEditStandardFieldForm({ display_name: field.display_name, data_type: field.data_type, required: field.required, description: field.description });
  }, []);

  const handleUpdateStandardField = useCallback(async () => {
    if (!editingStandardFieldKey) {
      return;
    }
    setStandardFieldSaving(true);
    try {
      await updateStandardField(editingStandardFieldKey, editStandardFieldForm);
      setEditingStandardFieldKey(null);
      Toast.success({ content: '标准字段更新成功' });
      void loadStandardFieldRows();
    } catch (error) {
      if (handleSessionExpired(error)) {
        return;
      }
      Toast.error({ content: `更新失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setStandardFieldSaving(false);
    }
  }, [editingStandardFieldKey, editStandardFieldForm, handleSessionExpired, loadStandardFieldRows]);

  const handleDeleteStandardField = useCallback(async (fieldKey: string) => {
    setDeletingStandardFieldKey(fieldKey);
    try {
      await deleteStandardField(fieldKey);
      setDeletingStandardFieldKey(null);
      Toast.success({ content: '标准字段已删除' });
      void loadStandardFieldRows();
    } catch (error) {
      setDeletingStandardFieldKey(null);
      if (handleSessionExpired(error)) {
        return;
      }
      Toast.error({ content: `删除失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    }
  }, [handleSessionExpired, loadStandardFieldRows]);

  useEffect(() => {
    const token = getAuthToken();
    if (!token) {
      setAuthReady(true);
      return;
    }
    void getCurrentUser()
      .then((response) => {
        setCurrentUser(response.user);
      })
      .catch(() => {
        clearAuthToken();
        setCurrentUser(null);
      })
      .finally(() => {
        setAuthReady(true);
      });
  }, []);

  useEffect(() => {
    if (!authReady || !currentUser) {
      return;
    }
    void loadNamespaceRows();
  }, [authReady, currentUser, loadNamespaceRows]);

  useEffect(() => {
    if (!authReady || !currentUser) {
      return;
    }
    void loadStandardFieldRows();
  }, [authReady, currentUser, loadStandardFieldRows]);

  useEffect(() => {
    if (!shouldAutoRefreshNamespaces) {
      return undefined;
    }
    if (!authReady || !currentUser) {
      return undefined;
    }
    const intervalId = window.setInterval(() => {
      void loadNamespaceRows({ silent: true });
    }, 5000);

    return () => window.clearInterval(intervalId);
  }, [authReady, currentUser, loadNamespaceRows, shouldAutoRefreshNamespaces]);

  useEffect(() => {
    window.localStorage.setItem('alertflow.eventBuildRuleCheckIntervalSeconds', String(eventBuildRuleCheckIntervalSeconds));
  }, [eventBuildRuleCheckIntervalSeconds]);

  useEffect(() => {
    const handleHashChange = () => {
      setRouteState(parseRouteHash(window.location.hash));
    };

    window.addEventListener('hashchange', handleHashChange);
    return () => window.removeEventListener('hashchange', handleHashChange);
  }, []);

  useEffect(() => {
    if (window.location.hash !== currentRouteHash) {
      window.history.replaceState(null, '', `${window.location.pathname}${window.location.search}${currentRouteHash}`);
    }
  }, [currentRouteHash]);

  const selectedNamespace = useMemo(
    () => namespaceRows.find((item) => item.key === selectedNamespaceKey) ?? null,
    [namespaceRows, selectedNamespaceKey],
  );
  const standardFieldColumns = useMemo(() => buildStandardFieldColumns(openEditStandardField, handleDeleteStandardField, deletingStandardFieldKey), [openEditStandardField, handleDeleteStandardField, deletingStandardFieldKey]);

  const activePageMeta = pageMeta[activeNavKey];
  const pageTransitionKey = `${activeNavKey}:${selectedNamespaceKey ?? 'list'}:${namespacePage}`;

  const activateNavKey = useCallback((itemKey: unknown) => {
    const nextKey = String(itemKey) as NavKey;
    if (!pageMeta[nextKey]) {
      return;
    }
    setActiveNavKey(nextKey);
    setSelectedNamespaceKey(null);
  }, []);

  const handleNavSelect = useCallback(
    (data: OnSelectedData) => {
      activateNavKey(data.itemKey);
    },
    [activateNavKey],
  );

  const openCreateNamespace = useCallback(() => {
    setActiveNavKey('namespaces');
    setSelectedNamespaceKey(null);
    setEditingNamespaceKey(null);
    setNamespaceForm(defaultNamespaceForm);
    setCreateVisible(true);
  }, []);

  const openEditNamespace = useCallback((row: NamespaceRow) => {
    setActiveNavKey('namespaces');
    setNamespaceForm({
      displayName: row.displayName,
      key: row.key,
      description: row.description,
    });
    setEditingNamespaceKey(row.key);
    setCreateVisible(true);
  }, []);

  const copyWebhookRoute = useCallback(async (route: string) => {
    const fullURL = buildWebhookURL(route);
    const copied = await copyTextToClipboard(fullURL);
    if (copied) {
      Toast.success({ content: 'Webhook 地址已复制', stack: true });
    } else {
      Toast.error({ content: '复制失败，请手动复制路由', stack: true });
    }
  }, []);

  const handleNamespaceUpdated = useCallback((item: ApiNamespace) => {
    const updated = namespaceToRow(item);
    setNamespaceRows((current) => current.map((row) => (row.key === updated.key ? updated : row)));
  }, []);

  useEffect(() => {
    if (!shouldAutoRefreshNamespaces || eventBuildRuleCheckIntervalSeconds <= 0 || namespaceRows.length === 0) {
      return undefined;
    }
    if (!authReady || !currentUser) {
      return undefined;
    }
    const intervalId = window.setInterval(() => {
      namespaceRows.forEach((row) => {
        void checkNamespaceMapping(row.key)
          .then(handleNamespaceUpdated)
          .catch(() => undefined);
      });
    }, eventBuildRuleCheckIntervalSeconds * 1000);

    return () => window.clearInterval(intervalId);
  }, [authReady, currentUser, eventBuildRuleCheckIntervalSeconds, handleNamespaceUpdated, namespaceRows, shouldAutoRefreshNamespaces]);

  const handleNamespaceEnabledChange = useCallback(async (row: NamespaceRow, enabled: boolean) => {
    setUpdatingNamespaceEnabledKey(row.key);
    try {
      const updated = await updateNamespaceEnabled(row.key, { enabled });
      handleNamespaceUpdated(updated);
      Toast.success({ content: enabled ? 'Namespace 已启用' : 'Namespace 已停用', stack: true });
    } catch (error) {
      Toast.error({ content: `Namespace 状态更新失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setUpdatingNamespaceEnabledKey(null);
    }
  }, [handleNamespaceUpdated]);

  const confirmDeleteNamespace = useCallback((row: NamespaceRow) => {
    Modal.confirm({
      title: `删除 ${row.displayName}`,
      content: (
        <Space vertical align="start" spacing={8}>
          <Text>删除后该 Namespace 不再接收 Webhook 消息。</Text>
          <Text type="tertiary">关联经过消息会按后端存储约束同步清理，key: {row.key}</Text>
        </Space>
      ),
      okText: '删除',
      cancelText: '取消',
      okButtonProps: { type: 'danger' },
      onOk: async () => {
        setDeletingNamespaceKey(row.key);
        try {
          await deleteNamespace(row.key);
          Toast.success({ content: 'Namespace 已删除', stack: true });
          setNamespaceRows((current) => current.filter((item) => item.key !== row.key));
          if (selectedNamespaceKey === row.key) {
            setSelectedNamespaceKey(null);
          }
          await loadNamespaceRows({ silent: true });
        } catch (error) {
          Toast.error({ content: `Namespace 删除失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
        } finally {
          setDeletingNamespaceKey(null);
        }
      },
    });
  }, [loadNamespaceRows, selectedNamespaceKey, setSelectedNamespaceKey]);

  const updateNamespaceForm = useCallback((field: keyof NamespaceFormState, value: string) => {
    setNamespaceForm((current) => ({ ...current, [field]: value }));
  }, []);

  const handleSaveNamespace = useCallback(async () => {
    const validationError = validateNamespaceForm(namespaceForm);
    if (validationError) {
      Toast.warning({ content: validationError, stack: true });
      return;
    }

    setCreateLoading(true);
    try {
      if (editingNamespaceKey) {
        const updated = await updateNamespace(editingNamespaceKey, {
          display_name: namespaceForm.displayName.trim(),
          description: namespaceForm.description.trim(),
        });
        handleNamespaceUpdated(updated);
        Toast.success({ content: 'Namespace 已更新', stack: true });
      } else {
        await createNamespace(buildNamespacePayload(namespaceForm));
        Toast.success({ content: 'Namespace 已创建', stack: true });
        await loadNamespaceRows();
      }
      setCreateVisible(false);
      setEditingNamespaceKey(null);
      setNamespaceForm(defaultNamespaceForm);
      setActiveNavKey('namespaces');
    } catch (error) {
      const actionText = editingNamespaceKey ? '更新' : '创建';
      Toast.error({ content: `Namespace ${actionText}失败：${error instanceof Error ? error.message : '未知错误'}`, stack: true });
    } finally {
      setCreateLoading(false);
    }
  }, [editingNamespaceKey, handleNamespaceUpdated, loadNamespaceRows, namespaceForm]);

  const handleLogout = useCallback(async () => {
    try {
      await logout();
    } catch {
      // Local token cleanup is enough when the server session is already gone.
    } finally {
      clearAuthToken();
      setCurrentUser(null);
      setNamespaceRows([]);
      setStandardFields([]);
      setSelectedNamespaceKey(null);
    }
  }, [setSelectedNamespaceKey]);

  const openMappingPage = useCallback(() => {
    setNamespacePage('mapping');
  }, [setNamespacePage]);

  function openAlertEvents(seed: AlertEventsSeed) {
    setAlertEventsInitialSeed(seed);
    setRouteState({ activeNavKey: 'alerts', selectedNamespaceKey: null, namespacePage: 'detail' });
  }

  const renderOverviewContent = () => (
    <CurrentAlertsPage
      namespaces={namespaceRows}
      onOpenAlertEvents={openAlertEvents}
    />
  );

  const renderNamespaceContent = () => {
    if (selectedNamespace) {
      if (namespacePage === 'mapping') {
        return (
          <NamespaceMappingPage
            namespace={selectedNamespace}
            standardFields={standardFields}
            onNamespaceUpdated={handleNamespaceUpdated}
          />
        );
      }
      return (
        <NamespaceDetail
          namespace={selectedNamespace}
          standardFields={standardFields}
          onCopy={(route) => void copyWebhookRoute(route)}
          onOpenAlertEvents={openAlertEvents}
          onOpenMappingPage={openMappingPage}
          onNamespaceUpdated={handleNamespaceUpdated}
        />
      );
    }

    return (
      <div className="namespace-page namespace-page--list">
        <div className="namespace-list">
          <div className="namespace-create-card">
            <div className="namespace-create-card__content">
              <div className="namespace-create-card__media" aria-hidden="true">
                <img className="namespace-create-card__image" src={namespaceCreateIllustration} alt="" width="360" height="168" />
              </div>
              <div className="namespace-create-card__main">
                <div className="namespace-create-card__copy">
                  <Text strong className="namespace-create-card__title">
                    创建新的 Namespace
                  </Text>
                  <Text type="tertiary" className="namespace-create-card__description">
                    为 webhook 接入创建独立空间，配置字段映射、接收路由和治理策略入口。
                  </Text>
                </div>
                <div className="namespace-create-card__actions">
                  <Button type="primary" onClick={openCreateNamespace} icon={<IconPlus />}>
                    新建 Namespace
                  </Button>
                </div>
              </div>
            </div>
          </div>
          {namespacesLoading ? (
            <Card bodyStyle={{ padding: 28 }} bordered>
              <Text type="tertiary">正在加载 Namespace…</Text>
            </Card>
          ) : null}
          {!namespacesLoading && namespaceRows.length === 0 ? (
            <Card bodyStyle={{ padding: 28 }} bordered>
              <Text type="tertiary">暂无 Namespace</Text>
            </Card>
          ) : null}
          {namespaceRows.map((row) => (
            <Card className="namespace-list-card" key={row.key} bodyStyle={{ padding: 0 }} bordered>
              <div className="namespace-list-card__content">
                <div className="namespace-list-card__main">
                  <div className="namespace-list-card__title">
                    <button
                      aria-label={`查看 ${row.displayName} 详情`}
                      className="namespace-list-card__name"
                      onClick={() => setSelectedNamespaceKey(row.key)}
                      type="button"
                    >
                      <Text strong>{row.displayName}</Text>
                    </button>
                    <Tag color={row.enabled ? 'green' : 'grey'}>{row.enabled ? '启用中' : '已停用'}</Tag>
                    <Tag color={row.mappingVersion === '未配置' ? 'grey' : 'light-blue'}>{row.mappingVersion}</Tag>
                  </div>
                  <Text type="tertiary" ellipsis={{ showTooltip: true }}>
                    {row.description || '未填写描述'}
                  </Text>
                  <div className="namespace-list-card__meta">
                    <Text type="tertiary" size="small">
                      key: {row.key}
                    </Text>
                    <Text code size="small" ellipsis={{ showTooltip: true }}>
                      {row.route}
                    </Text>
                  </div>
                </div>
                <div className="namespace-list-card__actions">
                  <Switch
                    aria-label={`${row.displayName} ${row.enabled ? '停用' : '启用'}`}
                    checked={row.enabled}
                    className="namespace-enabled-switch"
                    loading={updatingNamespaceEnabledKey === row.key}
                    onChange={(enabled) => void handleNamespaceEnabledChange(row, enabled)}
                    size="default"
                  />
                  <NamespaceActionMenu
                    isDeleting={deletingNamespaceKey === row.key}
                    row={row}
                    onCopy={copyWebhookRoute}
                    onDelete={confirmDeleteNamespace}
                    onEdit={openEditNamespace}
                    onView={setSelectedNamespaceKey}
                  />
                </div>
              </div>
            </Card>
          ))}
        </div>
      </div>
    );
  };

  const renderStandardFieldsContent = () => (
    <>
      <Card
        title="标准字库"
        headerExtraContent={
          <Space spacing={8}>
            <Tag color="blue">{standardFields.length} 字段</Tag>
            <Button size="small" type="primary" icon={<IconPlus />} onClick={() => setStandardFieldVisible(true)}>新增</Button>
          </Space>
        }
        bodyStyle={{ padding: 0 }}
        bordered
      >
        <Table
          columns={standardFieldColumns}
          dataSource={standardFields}
          loading={standardFieldsLoading}
          pagination={false}
          rowKey="key"
          size="middle"
        />
      </Card>
      <Modal
        title="新增标准字段"
        visible={standardFieldVisible}
        onOk={() => void handleCreateStandardField()}
        onCancel={() => {
          if (!standardFieldSaving) {
            setStandardFieldVisible(false);
            setStandardFieldForm({ key: '', display_name: '', data_type: 'string', required: false, description: '' });
          }
        }}
        okText="创建"
        cancelText="取消"
        confirmLoading={standardFieldSaving}
        maskClosable={false}
        width={560}
      >
        <div className="namespace-form">
          <div className="form-grid">
            <label className="form-field">
              <span className="form-label">字段 Key</span>
              <Input
                autoFocus
                placeholder="labels.region"
                value={standardFieldForm.key}
                onChange={(value) => updateStandardFieldForm('key', value)}
              />
            </label>
            <label className="form-field">
              <span className="form-label">显示名称</span>
              <Input
                placeholder="地域"
                value={standardFieldForm.display_name}
                onChange={(value) => updateStandardFieldForm('display_name', value)}
              />
            </label>
            <label className="form-field">
              <span className="form-label">数据类型</span>
              <Select
                value={standardFieldForm.data_type}
                onChange={(value) => updateStandardFieldForm('data_type', String(value))}
              >
                <Select.Option value="string">string</Select.Option>
                <Select.Option value="number">number</Select.Option>
                <Select.Option value="boolean">boolean</Select.Option>
                <Select.Option value="enum">enum</Select.Option>
                <Select.Option value="datetime">datetime</Select.Option>
                <Select.Option value="url">url</Select.Option>
              </Select>
            </label>
            <label className="form-field">
              <span className="form-label">必填</span>
              <Switch checked={standardFieldForm.required} onChange={(checked) => updateStandardFieldForm('required', checked)} />
            </label>
          </div>
        </div>
      </Modal>
      <Modal
        title="编辑标准字段"
        visible={Boolean(editingStandardFieldKey)}
        onOk={() => void handleUpdateStandardField()}
        onCancel={() => {
          if (!standardFieldSaving) {
            setEditingStandardFieldKey(null);
          }
        }}
        okText="保存"
        cancelText="取消"
        confirmLoading={standardFieldSaving}
        maskClosable={false}
        width={560}
      >
        <div className="namespace-form">
          <div className="form-grid">
            <label className="form-field">
              <span className="form-label">显示名称</span>
              <Input
                autoFocus
                placeholder="地域"
                value={editStandardFieldForm.display_name}
                onChange={(value) => updateEditForm('display_name', value)}
              />
            </label>
            <label className="form-field">
              <span className="form-label">数据类型</span>
              <Select
                value={editStandardFieldForm.data_type}
                onChange={(value) => updateEditForm('data_type', String(value))}
              >
                <Select.Option value="string">string</Select.Option>
                <Select.Option value="number">number</Select.Option>
                <Select.Option value="boolean">boolean</Select.Option>
                <Select.Option value="enum">enum</Select.Option>
                <Select.Option value="datetime">datetime</Select.Option>
                <Select.Option value="url">url</Select.Option>
              </Select>
            </label>
            <label className="form-field">
              <span className="form-label">必填</span>
              <Switch checked={editStandardFieldForm.required} onChange={(checked) => updateEditForm('required', checked)} />
            </label>
            <label className="form-field form-field--wide">
              <span className="form-label">描述</span>
              <TextArea
                placeholder="描述该字段的含义或来源…"
                value={editStandardFieldForm.description}
                onChange={(value) => updateEditForm('description', value)}
              />
            </label>
          </div>
        </div>
      </Modal>
    </>
  );

  const renderSettingsContent = () => (
    <div className="settings-page">
      <Card title="系统设置" bordered>
        <div className="settings-form">
          <label className="form-field">
            <span className="form-label">事件规则检查间隔</span>
            <Input
              suffix="秒"
              value={String(eventBuildRuleCheckIntervalSeconds)}
              onChange={(value) => {
                const nextValue = Number(value);
                if (Number.isFinite(nextValue) && nextValue > 0) {
                  setEventBuildRuleCheckIntervalSeconds(nextValue);
                }
              }}
            />
            <Text type="tertiary" size="small">
              平台会按这个间隔基于最近 raw payload 重新对比字段结构，发现变动后把映射状态标记为无效。
            </Text>
          </label>
        </div>
      </Card>
      {currentUser ? <UserManagementPanel currentUser={currentUser} /> : null}
    </div>
  );

  const renderPageContent = () => {
    switch (activeNavKey) {
      case 'overview':
        return renderOverviewContent();
      case 'namespaces':
        return renderNamespaceContent();
      case 'standard-fields':
        return renderStandardFieldsContent();
      case 'alerts':
        return (
          <AlertEventsPage
            namespaces={namespaceRows}
            initialSeed={alertEventsInitialSeed}
            onInitialSeedApplied={() => setAlertEventsInitialSeed(null)}
          />
        );
      case 'storm':
        return (
          <Card title="风暴桶" bodyStyle={{ padding: 0 }} bordered>
            <Table columns={stormColumns} dataSource={stormBuckets} pagination={false} rowKey="key" size="middle" />
          </Card>
        );
      case 'rules':
        return (
          <DedupPolicyPage
            namespaces={namespaceRows}
            standardFields={standardFields}
            onNamespaceUpdated={handleNamespaceUpdated}
          />
        );
      case 'settings':
        return renderSettingsContent();
      default:
        return (
          <div className="page-placeholder">
            <Title heading={5} style={{ margin: 0 }}>
              {activePageMeta.title}
            </Title>
            <Text type="tertiary">这个模块会在后续迭代接入真实策略和配置表单。</Text>
          </div>
        );
    }
  };

  const namespaceHeader = activeNavKey === 'namespaces' ? selectedNamespace : null;
  const namespaceStartRequiresRule = namespaceHeader ? !namespaceHeader.enabled && !hasEnabledValidEventBuildRule(namespaceHeader) : false;
  const headerTitle = namespaceHeader ? namespaceHeader.displayName : activePageMeta.title;
  const headerSubtitle = namespaceHeader ? '' : activePageMeta.subtitle;
  const showContentHeading = activeNavKey !== 'overview' && (activeNavKey !== 'namespaces' || Boolean(namespaceHeader));

  if (!authReady) {
    return (
      <Layout className="app-shell">
        <Content className="login-page">
          <Text type="tertiary">正在检查登录状态…</Text>
        </Content>
      </Layout>
    );
  }

  if (!currentUser) {
    return <LoginPage onLoggedIn={setCurrentUser} />;
  }

  return (
    <Layout className="app-shell">
      <Header className="top-header">
        <div className="top-brand">
          <span className="top-brand__mark">
            <IconBell />
          </span>
          <Text strong>AlertFlow</Text>
        </div>
        <Nav
          className="top-nav"
          mode="horizontal"
          selectedKeys={[activeNavKey]}
          onClick={(data) => activateNavKey(data.itemKey)}
          onSelect={handleNavSelect}
          items={navItems}
        />
        <Space className="top-actions">
          {namespaceHeader ? (
            <Button
              className="namespace-return-button"
              icon={<IconArrowLeft />}
              onClick={() => setSelectedNamespaceKey(null)}
            >
              返回
            </Button>
          ) : null}
          <Tag color={currentUser.role === 'admin' ? 'red' : 'blue'}>{currentUser.display_name || currentUser.username}</Tag>
          <Button icon={<IconExit />} size="small" theme="borderless" onClick={() => void handleLogout()}>
            退出
          </Button>
        </Space>
      </Header>

      <Content className="app-content">
        <div key={pageTransitionKey} className="page-transition" data-page-transition={pageTransitionKey}>
          {showContentHeading ? (
            <div className="content-heading">
              <div className="content-heading__row">
                <div className="content-heading__title">
                  <Space spacing={10} align="center">
                    {namespaceHeader ? (
                      <button
                        type="button"
                        className="namespace-detail-title-button"
                        aria-label={`编辑 ${namespaceHeader.displayName}`}
                        onClick={() => openEditNamespace(namespaceHeader)}
                      >
                        <Title heading={4} style={{ margin: 0 }}>
                          {headerTitle}
                        </Title>
                      </button>
                    ) : (
                      <Title heading={4} style={{ margin: 0 }}>
                        {headerTitle}
                      </Title>
                    )}
                    {namespaceHeader ? <Tag color={namespaceHeader.enabled ? 'green' : 'grey'}>{namespaceHeader.enabled ? '启用中' : '已停用'}</Tag> : null}
                  </Space>
                  {headerSubtitle ? <Text type="tertiary">{headerSubtitle}</Text> : null}
                </div>
                {namespaceHeader ? (
                  <div className="content-heading__actions">
                    {namespaceStartRequiresRule ? (
                      <Text className="namespace-start-rule-hint" type="warning" size="small">
                        需先启用一条有效规则
                      </Text>
                    ) : null}
                    <Button
                      key={namespaceHeader.enabled ? 'close' : 'start'}
                      className={`namespace-power-button namespace-power-button--${namespaceHeader.enabled ? 'close' : 'start'}`}
                      disabled={updatingNamespaceEnabledKey === namespaceHeader.key}
                      icon={namespaceHeader.enabled ? <IconStop /> : <IconPlay />}
                      loading={updatingNamespaceEnabledKey === namespaceHeader.key}
                      type={namespaceHeader.enabled ? 'danger' : 'primary'}
                      onClick={() => void handleNamespaceEnabledChange(namespaceHeader, !namespaceHeader.enabled)}
                    >
                      {namespaceHeader.enabled ? '关闭' : '启动'}
                    </Button>
                  </div>
                ) : null}
              </div>
            </div>
          ) : null}
          {renderPageContent()}
        </div>
      </Content>

      <Modal
        title={editingNamespaceKey ? '编辑 Namespace' : '新建 Namespace'}
        visible={createVisible}
        onOk={() => void handleSaveNamespace()}
        onCancel={() => {
          if (!createLoading) {
            setCreateVisible(false);
            setEditingNamespaceKey(null);
            setNamespaceForm(defaultNamespaceForm);
          }
        }}
        okText={editingNamespaceKey ? '保存' : '创建'}
        cancelText="取消"
        confirmLoading={createLoading}
        maskClosable={false}
        width={760}
      >
        <div className="namespace-form">
          <div className="form-grid">
            <label className="form-field">
              <span className="form-label">显示名称</span>
              <Input
                autoFocus
                placeholder="支付生产"
                value={namespaceForm.displayName}
                onChange={(value) => updateNamespaceForm('displayName', value)}
              />
            </label>
            <label className="form-field">
              <span className="form-label">Key</span>
              <Input
                disabled={Boolean(editingNamespaceKey)}
                placeholder="payment-prod"
                value={namespaceForm.key}
                onChange={(value) => updateNamespaceForm('key', value)}
              />
            </label>
            <label className="form-field form-field--wide">
              <span className="form-label">描述</span>
              <TextArea
                autosize={{ minRows: 3, maxRows: 5 }}
                placeholder="说明这个 Namespace 接入的告警来源、业务范围或值班归属"
                value={namespaceForm.description}
                onChange={(value) => updateNamespaceForm('description', value)}
              />
            </label>
          </div>
        </div>
      </Modal>
    </Layout>
  );
}
