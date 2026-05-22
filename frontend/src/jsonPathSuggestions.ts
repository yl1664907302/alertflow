export interface JsonPathSuggestion {
  value: string;
  label: string;
  kind: string;
  sample?: string;
}

interface CompletionInput {
  parent: string;
  prefix: string;
}

export function buildJSONPathSuggestions(raw?: Record<string, unknown>): JsonPathSuggestion[] {
  if (!raw) {
    return [];
  }
  const suggestions: JsonPathSuggestion[] = [];
  const seen = new Set<string>();
  const add = (path: string, value: unknown) => {
    if (path === '$' || seen.has(path)) {
      return;
    }
    seen.add(path);
    suggestions.push({
      value: path,
      label: path,
      kind: getJSONValueKind(value),
      sample: getJSONValueSample(value),
    });
  };
  const walk = (value: unknown, path: string, depth: number) => {
    if (depth > 8) {
      return;
    }
    add(path, value);
    if (Array.isArray(value)) {
      if (value.length > 0) {
        walk(value[0], `${path}[0]`, depth + 1);
      }
      return;
    }
    if (!isJSONObject(value)) {
      return;
    }
    Object.keys(value)
      .filter((key) => /^[A-Za-z_][A-Za-z0-9_]*$/.test(key))
      .sort((left, right) => left.localeCompare(right))
      .forEach((key) => {
        walk(value[key], `${path}.${key}`, depth + 1);
      });
  };
  walk(raw, '$', 0);
  return suggestions;
}

export function filterJSONPathSuggestions(suggestions: JsonPathSuggestion[], input: string): JsonPathSuggestion[] {
  const completion = parseCompletionInput(input);
  if (!completion) {
    return [];
  }
  const prefix = completion.prefix.toLowerCase();
  return suggestions
    .filter((item) => getParentPath(item.value) === completion.parent)
    .filter((item) => getPathTail(item.value).toLowerCase().startsWith(prefix))
    .slice(0, 40);
}

export function buildRootJSONPathSuggestions(raw?: Record<string, unknown>): JsonPathSuggestion[] {
  return buildJSONPathSuggestions(raw).filter((item) => !item.value.includes('['));
}

export function buildArrayPathSuggestions(raw?: Record<string, unknown>): JsonPathSuggestion[] {
  return buildJSONPathSuggestions(raw).filter((item) => item.kind === 'array');
}

export function buildArrayItemJSONPathSuggestions(raw: Record<string, unknown> | undefined, arrayPath: string): JsonPathSuggestion[] {
  const value = getJSONValueAtPath(raw, arrayPath);
  if (!Array.isArray(value) || value.length === 0 || !isJSONObject(value[0])) {
    if (raw && isJSONObject(raw)) {
      return buildJSONPathSuggestions(raw);
    }
    return [];
  }
  return buildJSONPathSuggestions(value[0]);
}

export function getJSONValueAtPath(raw: Record<string, unknown> | undefined, path: string): unknown {
  if (!raw || !path.startsWith('$.')) {
    return undefined;
  }
  const parts = path.slice(2).split('.');
  let current: unknown = raw;
  for (const part of parts) {
    current = getJSONPathSegment(current, part);
    if (current === undefined) {
      return undefined;
    }
  }
  return current;
}

function getJSONPathSegment(value: unknown, part: string): unknown {
  const open = part.lastIndexOf('[');
  const hasIndex = part.endsWith(']') && open >= 0;
  const key = hasIndex ? part.slice(0, open) : part;
  let current = value;
  if (key) {
    if (!isJSONObject(current)) {
      return undefined;
    }
    current = current[key];
  }
  if (!hasIndex) {
    return current;
  }
  const index = Number(part.slice(open + 1, -1));
  if (!Number.isInteger(index) || index < 0 || !Array.isArray(current) || index >= current.length) {
    return undefined;
  }
  return current[index];
}

function parseCompletionInput(input: string): CompletionInput | null {
  const value = input.trim();
  if (!value) {
    return null;
  }
  if (!value.startsWith('$')) {
    return { parent: '$', prefix: value };
  }
  if (value === '$') {
    return { parent: '$', prefix: '' };
  }
  if (value === '$.') {
    return { parent: '$', prefix: '' };
  }
  if (value.endsWith('.')) {
    return { parent: value.slice(0, -1), prefix: '' };
  }
  return {
    parent: getParentPath(value),
    prefix: getPathTail(value),
  };
}

function getParentPath(path: string): string {
  if (path.endsWith(']')) {
    const open = path.lastIndexOf('[');
    if (open > 0) {
      return path.slice(0, open);
    }
  }
  const dot = path.lastIndexOf('.');
  if (dot <= 0) {
    return '$';
  }
  return path.slice(0, dot);
}

function getPathTail(path: string): string {
  if (path.endsWith(']')) {
    const open = path.lastIndexOf('[');
    if (open > 0) {
      return path.slice(open);
    }
  }
  const dot = path.lastIndexOf('.');
  if (dot < 0) {
    return path;
  }
  return path.slice(dot + 1);
}

function isJSONObject(value: unknown): value is Record<string, unknown> {
  return Boolean(value) && typeof value === 'object' && !Array.isArray(value);
}

function getJSONValueKind(value: unknown): string {
  if (Array.isArray(value)) {
    return 'array';
  }
  if (value === null) {
    return 'null';
  }
  if (typeof value === 'object') {
    return 'object';
  }
  return typeof value;
}

function getJSONValueSample(value: unknown): string | undefined {
  if (typeof value === 'string') {
    return value.length > 48 ? `${value.slice(0, 48)}…` : value;
  }
  if (typeof value === 'number' || typeof value === 'boolean') {
    return String(value);
  }
  if (Array.isArray(value)) {
    return `${value.length} 项`;
  }
  return undefined;
}
