export interface FieldRule {
  type: 'path' | 'const' | 'system';
  path?: string;
  value?: string;
  transform?: string;
}

export type EventBuildRuleStatus = 'valid' | 'invalid' | 'disabled';

export interface EventBuildRule {
  id: string;
  name: string;
  enabled: boolean;
  status: EventBuildRuleStatus;
  array_path: string;
  rules: Record<string, FieldRule>;
  key_templates?: {
    dedup_key?: string;
    group_key?: string;
    storm_key?: string;
  };
  field_snapshot_hash?: string;
  last_checked_at?: string;
}

export interface DedupPolicy {
  enabled: boolean;
  window_seconds: number;
  reset_on_resolved: boolean;
}

export interface ApiNamespace {
  key: string;
  name: string;
  display_name: string;
  description: string;
  provider: string;
  enabled: boolean;
  array_path: string;
  mapping?: Record<string, string>;
  event_build_rules: EventBuildRule[];
  value_maps?: {
    status?: Record<string, string>;
    severity?: Record<string, string>;
  };
  key_templates?: {
    dedup_key?: string;
    group_key?: string;
    storm_key?: string;
  };
  dedup_policy?: DedupPolicy;
  webhook_route: string;
  received_today?: number;
  failed_today?: number;
}

export interface ListNamespacesResponse {
  items: ApiNamespace[];
}

export interface CreateStandardFieldRequest {
  key: string;
  display_name: string;
  data_type: string;
  required: boolean;
  description: string;
}

export interface UpdateStandardFieldRequest {
  display_name: string;
  data_type: string;
  required: boolean;
  description: string;
}

export interface CreateNamespaceRequest {
  key: string;
  display_name: string;
  description: string;
}

export interface UpdateNamespaceRequest {
  display_name: string;
  description: string;
}

export interface StandardField {
  key: string;
  display_name: string;
  data_type: string;
  required: boolean;
  builtin: boolean;
  system: boolean;
  description: string;
  sort_order: number;
}

export interface ListStandardFieldsResponse {
  items: StandardField[];
}

export type NamespaceMessageTimeField = 'received_at' | 'triggered_at' | 'ended_at';
export type EventDedupStatus = 'first' | 'duplicate' | 'resolved';

export interface ApiNamespaceMessage {
  id: number;
  namespace: string;
  provider: string;
  parse_status: 'success' | 'failed';
  error_message?: string;
  event_build_rule_id?: string;
  event_build_rule_name?: string;
  dedup_key?: string;
  group_key?: string;
  storm_key?: string;
  dedup_status?: EventDedupStatus;
  duplicate_count?: number;
  standard_values: Record<string, string>;
  raw: Record<string, unknown>;
  received_at: string;
  triggered_at?: string;
  ended_at?: string;
}

export interface ListNamespaceMessagesResponse {
  items: ApiNamespaceMessage[];
}

export interface ApiAlertEvent {
  timestamp: string;
  id?: string;
  received_at?: string;
  namespace: string;
  provider: string;
  parse_status: string;
  error_message?: string;
  event_build_rule_id?: string;
  event_build_rule_name?: string;
  dedup_key?: string;
  group_key?: string;
  storm_key?: string;
  dedup_status?: EventDedupStatus;
  duplicate_count?: number;
  alert_name: string;
  status: string;
  severity: string;
  instance?: string;
  summary?: string;
  fields: Record<string, string>;
  raw_stored: boolean;
  raw: Record<string, unknown>;
  acknowledged: boolean;
  acknowledged_by_user_id?: number;
  acknowledged_by_name?: string;
  acknowledged_at?: string;
}

export interface ListAlertEventsResponse {
  items: ApiAlertEvent[];
}

export interface ApiCurrentAlert {
  namespace: string;
  dedup_key: string;
  status: string;
  acknowledged: boolean;
  acknowledged_by_user_id?: number;
  acknowledged_by_name?: string;
  acknowledged_at?: string;
  last_event_at: string;
  provider?: string;
  parse_status?: string;
  event_build_rule_id?: string;
  event_build_rule_name?: string;
  group_key?: string;
  storm_key?: string;
  dedup_status?: EventDedupStatus;
  duplicate_count?: number;
  alert_name: string;
  alert_status: string;
  severity: string;
  instance?: string;
  summary?: string;
  fields: Record<string, string>;
}

export interface ListCurrentAlertsResponse {
  items: ApiCurrentAlert[];
}

export interface ApiCurrentAlertNamespaceSummary {
  namespace: string;
  total: number;
  success: number;
  failed: number;
  firing: number;
  resolved: number;
  last_received_at?: string;
}

export interface ApiCurrentAlertSummary {
  total: number;
  success: number;
  failed: number;
  firing: number;
  resolved: number;
  namespaces: ApiCurrentAlertNamespaceSummary[];
}

export interface ApiAlertState {
  namespace: string;
  dedup_key: string;
  status: string;
  acknowledged: boolean;
  acknowledged_by_user_id?: number;
  acknowledged_by_name?: string;
  acknowledged_at?: string;
}

export interface AlertAcknowledgementRequest {
  namespace: string;
  dedup_key: string;
}

export interface ListAlertEventsParams {
  query?: string;
  namespace?: string;
  status?: string;
  severity?: string;
  parse_status?: string;
  start?: string;
  end?: string;
  limit?: number;
}

export interface ListCurrentAlertsParams {
  namespace?: string;
  status?: string;
  acknowledged?: boolean;
  limit?: number;
}

export interface ListCurrentAlertSummaryParams {
  namespace?: string;
}

export interface ListAlertEventSuggestionsParams {
  kind?: 'label' | 'label_value';
  label?: string;
  prefix?: string;
  start?: string;
  end?: string;
  limit?: number;
}

export interface ListAlertEventSuggestionsResponse {
  items: string[];
}

export type ApiUserRole = 'admin' | 'viewer';

export interface ApiUserGroup {
  id: number;
  name: string;
  display_name: string;
  description: string;
  created_at: string;
  updated_at: string;
}

export interface ApiUser {
  id: number;
  username: string;
  display_name: string;
  role: ApiUserRole;
  enabled: boolean;
  groups: ApiUserGroup[];
  created_at: string;
  updated_at: string;
}

export interface LoginRequest {
  username: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  user: ApiUser;
  expires_at: string;
}

export interface CurrentUserResponse {
  user: ApiUser;
}

export interface ListUsersResponse {
  items: ApiUser[];
}

export interface CreateUserRequest {
  username: string;
  display_name: string;
  role: ApiUserRole;
  password: string;
  group_ids: number[];
}

export interface UpdateUserEnabledRequest {
  enabled: boolean;
}

export interface ResetUserPasswordRequest {
  password: string;
}

export interface UpdateUserGroupsRequest {
  group_ids: number[];
}

export interface ListUserGroupsResponse {
  items: ApiUserGroup[];
}

export interface SaveUserGroupRequest {
  name: string;
  display_name: string;
  description: string;
}

export interface UpdateNamespaceMappingRequest {
  array_path: string;
  mapping: Record<string, string>;
  event_build_rules?: EventBuildRule[];
}

export interface UpdateNamespaceEnabledRequest {
  enabled: boolean;
}

export interface UpdateNamespaceDedupPolicyRequest {
  enabled: boolean;
  window_seconds: number;
  reset_on_resolved: boolean;
  rule_id?: string;
  dedup_key: string;
}

const authTokenStorageKey = 'alertflow.authToken';

export function getAuthToken(): string {
  if (typeof window === 'undefined') {
    return '';
  }
  return window.localStorage.getItem(authTokenStorageKey) ?? '';
}

export function setAuthToken(token: string): void {
  if (typeof window === 'undefined') {
    return;
  }
  window.localStorage.setItem(authTokenStorageKey, token);
}

export function clearAuthToken(): void {
  if (typeof window === 'undefined') {
    return;
  }
  window.localStorage.removeItem(authTokenStorageKey);
}

export async function login(payload: LoginRequest): Promise<LoginResponse> {
  return requestJSON<LoginResponse>('/api/v1/auth/login', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  }, { skipAuth: true });
}

export async function getCurrentUser(): Promise<CurrentUserResponse> {
  return requestJSON<CurrentUserResponse>('/api/v1/auth/me');
}

export async function logout(): Promise<void> {
  return requestEmpty('/api/v1/auth/logout', {
    method: 'POST',
  });
}

export async function listUsers(): Promise<ListUsersResponse> {
  return requestJSON<ListUsersResponse>('/api/v1/users');
}

export async function createUser(payload: CreateUserRequest): Promise<ApiUser> {
  return requestJSON<ApiUser>('/api/v1/users', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  });
}

export async function setUserEnabled(userID: number, payload: UpdateUserEnabledRequest): Promise<ApiUser> {
  return requestJSON<ApiUser>(`/api/v1/users/${encodeURIComponent(String(userID))}/enabled`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  });
}

export async function resetUserPassword(userID: number, payload: ResetUserPasswordRequest): Promise<void> {
  return requestEmpty(`/api/v1/users/${encodeURIComponent(String(userID))}/password`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  });
}

export async function setUserGroups(userID: number, payload: UpdateUserGroupsRequest): Promise<ApiUser> {
  return requestJSON<ApiUser>(`/api/v1/users/${encodeURIComponent(String(userID))}/groups`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  });
}

export async function listUserGroups(): Promise<ListUserGroupsResponse> {
  return requestJSON<ListUserGroupsResponse>('/api/v1/user-groups');
}

export async function createUserGroup(payload: SaveUserGroupRequest): Promise<ApiUserGroup> {
  return requestJSON<ApiUserGroup>('/api/v1/user-groups', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  });
}

export async function updateUserGroup(groupID: number, payload: SaveUserGroupRequest): Promise<ApiUserGroup> {
  return requestJSON<ApiUserGroup>(`/api/v1/user-groups/${encodeURIComponent(String(groupID))}`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  });
}

export async function deleteUserGroup(groupID: number): Promise<void> {
  return requestEmpty(`/api/v1/user-groups/${encodeURIComponent(String(groupID))}`, {
    method: 'DELETE',
  });
}

export async function listNamespaces(): Promise<ListNamespacesResponse> {
  return requestJSON<ListNamespacesResponse>('/api/v1/namespaces');
}

export async function listStandardFields(): Promise<ListStandardFieldsResponse> {
  return requestJSON<ListStandardFieldsResponse>('/api/v1/standard-fields');
}

export async function createStandardField(payload: CreateStandardFieldRequest): Promise<StandardField> {
  return requestJSON<StandardField>('/api/v1/standard-fields', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  });
}

export async function updateStandardField(key: string, payload: UpdateStandardFieldRequest): Promise<StandardField> {
  return requestJSON<StandardField>(`/api/v1/standard-fields/${encodeURIComponent(key)}`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  });
}

export async function deleteStandardField(key: string): Promise<void> {
  return requestEmpty(`/api/v1/standard-fields/${encodeURIComponent(key)}`, {
    method: 'DELETE',
  });
}

export async function createNamespace(payload: CreateNamespaceRequest): Promise<ApiNamespace> {
  return requestJSON<ApiNamespace>('/api/v1/namespaces', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  });
}

export async function updateNamespace(namespaceKey: string, payload: UpdateNamespaceRequest): Promise<ApiNamespace> {
  return requestJSON<ApiNamespace>(`/api/v1/namespaces/${encodeURIComponent(namespaceKey)}`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  });
}

export async function deleteNamespace(namespaceKey: string): Promise<void> {
  return requestEmpty(`/api/v1/namespaces/${encodeURIComponent(namespaceKey)}`, {
    method: 'DELETE',
  });
}

export async function listNamespaceMessages(
  namespaceKey: string,
  limit = 5,
  timeField: NamespaceMessageTimeField = 'received_at',
): Promise<ListNamespaceMessagesResponse> {
  return requestJSON<ListNamespaceMessagesResponse>(
    `/api/v1/namespaces/${encodeURIComponent(namespaceKey)}/messages?limit=${encodeURIComponent(String(limit))}&time_field=${encodeURIComponent(timeField)}`,
  );
}

export async function listAlertEvents(params: ListAlertEventsParams = {}): Promise<ListAlertEventsResponse> {
  const search = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== '') {
      search.set(key, String(value));
    }
  });
  return requestJSON<ListAlertEventsResponse>(`/api/v1/alert-events?${search.toString()}`);
}

export async function listCurrentAlerts(params: ListCurrentAlertsParams = {}): Promise<ListCurrentAlertsResponse> {
  const search = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== '') {
      search.set(key, String(value));
    }
  });
  return requestJSON<ListCurrentAlertsResponse>(`/api/v1/current-alerts?${search.toString()}`);
}

export async function listCurrentAlertSummary(params: ListCurrentAlertSummaryParams = {}): Promise<ApiCurrentAlertSummary> {
  const search = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== '') {
      search.set(key, String(value));
    }
  });
  const suffix = search.toString();
  return requestJSON<ApiCurrentAlertSummary>(`/api/v1/current-alerts/summary${suffix ? `?${suffix}` : ''}`);
}

export async function listAlertEventSuggestions(params: ListAlertEventSuggestionsParams = {}): Promise<ListAlertEventSuggestionsResponse> {
  const search = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== '') {
      search.set(key, String(value));
    }
  });
  return requestJSON<ListAlertEventSuggestionsResponse>(`/api/v1/alert-events/suggestions?${search.toString()}`);
}

export async function acknowledgeAlertEvent(payload: AlertAcknowledgementRequest): Promise<ApiAlertState> {
  return requestJSON<ApiAlertState>('/api/v1/alert-events/acknowledgement', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  });
}

export async function unacknowledgeAlertEvent(payload: AlertAcknowledgementRequest): Promise<ApiAlertState> {
  return requestJSON<ApiAlertState>('/api/v1/alert-events/acknowledgement', {
    method: 'DELETE',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  });
}

export async function updateNamespaceMapping(namespaceKey: string, payload: UpdateNamespaceMappingRequest): Promise<ApiNamespace> {
  return requestJSON<ApiNamespace>(`/api/v1/namespaces/${encodeURIComponent(namespaceKey)}/mapping`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  });
}

export async function checkNamespaceMapping(namespaceKey: string): Promise<ApiNamespace> {
  return requestJSON<ApiNamespace>(`/api/v1/namespaces/${encodeURIComponent(namespaceKey)}/mapping/check`, {
    method: 'POST',
  });
}

export async function updateNamespaceEnabled(namespaceKey: string, payload: UpdateNamespaceEnabledRequest): Promise<ApiNamespace> {
  return requestJSON<ApiNamespace>(`/api/v1/namespaces/${encodeURIComponent(namespaceKey)}/enabled`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  });
}

export async function updateNamespaceDedupPolicy(
  namespaceKey: string,
  payload: UpdateNamespaceDedupPolicyRequest,
): Promise<ApiNamespace> {
  return requestJSON<ApiNamespace>(`/api/v1/namespaces/${encodeURIComponent(namespaceKey)}/dedup-policy`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  });
}

async function requestJSON<T>(path: string, init?: RequestInit, options?: { skipAuth?: boolean }): Promise<T> {
  const response = await fetch(path, withAuth(init, options));
  await assertOK(response);
  return (await response.json()) as T;
}

async function requestEmpty(path: string, init?: RequestInit, options?: { skipAuth?: boolean }): Promise<void> {
  const response = await fetch(path, withAuth(init, options));
  await assertOK(response);
}

function withAuth(init?: RequestInit, options?: { skipAuth?: boolean }): RequestInit | undefined {
  if (options?.skipAuth) {
    return init;
  }
  const token = getAuthToken();
  if (!token) {
    return init;
  }
  const headers = new Headers(init?.headers);
  headers.set('Authorization', `Bearer ${token}`);
  return {
    ...init,
    headers,
  };
}

async function assertOK(response: Response): Promise<void> {
  if (!response.ok) {
    let message = `${response.status} ${response.statusText}`;
    try {
      const body = (await response.json()) as { error?: string };
      if (body.error) {
        message = body.error;
      }
    } catch {
      // Keep the HTTP status text when the response is not JSON.
    }
    throw new Error(message);
  }
}
