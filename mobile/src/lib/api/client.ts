import { apiBaseUrl } from '@/lib/api/base-url';
import { getApiToken } from '@/lib/session';

type Envelope<T> = {
  data: T;
  error: { code: string; message: string } | null;
};

export class ApiError extends Error {
  readonly status: number;
  readonly code: string | null;

  constructor(status: number, message: string, code: string | null = null) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

export async function api<T>(path: string, options?: { method?: string; body?: unknown }): Promise<T> {
  const base = apiBaseUrl.replace(/\/$/, '');
  const token = getApiToken();
  let response: Response;
  try {
    response = await fetch(`${base}${path}`, {
      method: options?.method ?? 'GET',
      credentials: 'omit',
      headers: {
        Accept: 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...(options?.body === undefined ? {} : { 'Content-Type': 'application/json' }),
      },
      body: options?.body === undefined ? undefined : JSON.stringify(options.body),
    });
  } catch {
    throw new ApiError(0, 'The server did not answer. Check that the API is running, then try again.');
  }

  let payload: Envelope<T> | null = null;
  try {
    payload = (await response.json()) as Envelope<T>;
  } catch {
    throw new ApiError(response.status, 'The server sent a response this app could not read.');
  }
  if (!response.ok || payload.error) {
    throw new ApiError(
      response.status,
      payload.error?.message ?? 'Something went wrong. Please try again.',
      payload.error?.code ?? null,
    );
  }
  return payload.data;
}
