export type NavKey = 'overview' | 'namespaces' | 'standard-fields' | 'alerts' | 'storm' | 'rules' | 'settings';
export type NamespacePage = 'detail' | 'mapping';

export interface RouteState {
  activeNavKey: NavKey;
  selectedNamespaceKey: string | null;
  namespacePage: NamespacePage;
}

export const defaultRouteState: RouteState = {
  activeNavKey: 'overview',
  selectedNamespaceKey: null,
  namespacePage: 'detail',
};

const navKeys = new Set<NavKey>(['overview', 'namespaces', 'standard-fields', 'alerts', 'storm', 'rules', 'settings']);

function decodeHashSegment(value: string): string {
  try {
    return decodeURIComponent(value);
  } catch {
    return value;
  }
}

export function parseRouteHash(hash: string): RouteState {
  const path = hash.replace(/^#\/?/, '');
  const segments = path.split('/').filter(Boolean).map(decodeHashSegment);
  const activeNavKey = segments[0];

  if (!navKeys.has(activeNavKey as NavKey)) {
    return defaultRouteState;
  }

  if (activeNavKey === 'namespaces') {
    return {
      activeNavKey,
      selectedNamespaceKey: segments[1] ?? null,
      namespacePage: segments[2] === 'mapping' ? 'mapping' : 'detail',
    };
  }

  return {
    activeNavKey: activeNavKey as NavKey,
    selectedNamespaceKey: null,
    namespacePage: 'detail',
  };
}

export function buildRouteHash(routeState: RouteState): string {
  if (routeState.activeNavKey === 'namespaces' && routeState.selectedNamespaceKey) {
    if (routeState.namespacePage === 'mapping') {
      return `#/namespaces/${encodeURIComponent(routeState.selectedNamespaceKey)}/mapping`;
    }
    return `#/namespaces/${encodeURIComponent(routeState.selectedNamespaceKey)}`;
  }

  return `#/${routeState.activeNavKey}`;
}
