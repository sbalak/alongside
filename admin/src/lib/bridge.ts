/**
 * Local catalogue SQL bridge (Go → LocalDB). Used when CATALOGUE_BRIDGE_URL is set.
 * Keeps Azure SQL out of local DEV; never exposed publicly.
 */

function bridgeBase(): string | null {
  const url = process.env.CATALOGUE_BRIDGE_URL?.trim();
  return url ? url.replace(/\/$/, '') : null;
}

export function usingBridge(): boolean {
  return Boolean(bridgeBase());
}

async function bridgeFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const base = bridgeBase();
  if (!base) {
    throw new Error('CATALOGUE_BRIDGE_URL is not set');
  }
  const res = await fetch(`${base}${path}`, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers ?? {}),
    },
    cache: 'no-store',
  });
  const json = (await res.json()) as T & { error?: string };
  if (!res.ok) {
    throw new Error(json.error || `Bridge ${path} failed (${res.status})`);
  }
  return json;
}

export const bridge = {
  stats: () => bridgeFetch<Record<string, unknown>>('/stats'),
  topics: (qs: string) => bridgeFetch<{ topics: unknown[] }>(`/topics?${qs}`),
  titles: () => bridgeFetch<{ titles: string[] }>('/titles'),
  worlds: (ageWindow: string) =>
    bridgeFetch<Record<string, number>>(`/worlds?ageWindow=${encodeURIComponent(ageWindow)}`),
  insertDraft: (body: unknown) =>
    bridgeFetch<{ id: string; slug: string }>('/topics/draft', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  setStatus: (id: string, status: string) =>
    bridgeFetch<{ ok: boolean }>(`/topics/${id}/status`, {
      method: 'PATCH',
      body: JSON.stringify({ status }),
    }),
  createRun: (body: unknown) =>
    bridgeFetch<{ id: string }>('/runs', { method: 'POST', body: JSON.stringify(body) }),
  finishRun: (id: string, body: unknown) =>
    bridgeFetch<{ ok: boolean }>(`/runs/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  listRuns: (limit: number) => bridgeFetch<{ runs: unknown[] }>(`/runs?limit=${limit}`),
  health: () => bridgeFetch<{ ok: boolean; database: string; host: string }>('/health'),
};
