import * as SecureStore from 'expo-secure-store';
import { Platform } from 'react-native';

const SESSION_KEY = 'alongside.session';

export type StoredSession = {
  email: string;
  token: string;
};

let apiToken: string | null = null;

export function getApiToken() {
  return apiToken;
}

export function setApiToken(token: string | null) {
  apiToken = token && token.trim() ? token.trim() : null;
}

function canUseSecureStore() {
  return Platform.OS !== 'web';
}

function webGet(key: string) {
  if (typeof localStorage === 'undefined') {
    return null;
  }
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function webSet(key: string, value: string) {
  if (typeof localStorage === 'undefined') {
    return;
  }
  try {
    localStorage.setItem(key, value);
  } catch {
    // Ignore quota / private-mode failures; in-memory token still works for the tab.
  }
}

function webRemove(key: string) {
  if (typeof localStorage === 'undefined') {
    return;
  }
  try {
    localStorage.removeItem(key);
  } catch {
    // Ignore.
  }
}

function parseSession(raw: string | null): StoredSession | null {
  if (!raw) {
    return null;
  }
  try {
    const parsed = JSON.parse(raw) as { email?: unknown; token?: unknown };
    const email = typeof parsed.email === 'string' ? parsed.email.trim().toLowerCase() : '';
    const token = typeof parsed.token === 'string' ? parsed.token.trim() : '';
    if (!email || !token || !email.includes('@')) {
      return null;
    }
    return { email, token };
  } catch {
    return null;
  }
}

export async function loadSession(): Promise<StoredSession | null> {
  const raw = canUseSecureStore()
    ? await SecureStore.getItemAsync(SESSION_KEY).catch(() => null)
    : webGet(SESSION_KEY);
  const session = parseSession(raw);
  setApiToken(session?.token ?? null);
  return session;
}

export async function saveSession(session: StoredSession): Promise<void> {
  setApiToken(session.token);
  const payload = JSON.stringify({ email: session.email, token: session.token });
  if (canUseSecureStore()) {
    await SecureStore.setItemAsync(SESSION_KEY, payload);
    return;
  }
  webSet(SESSION_KEY, payload);
}

export async function clearSession(): Promise<void> {
  setApiToken(null);
  if (canUseSecureStore()) {
    await SecureStore.deleteItemAsync(SESSION_KEY).catch(() => undefined);
    return;
  }
  webRemove(SESSION_KEY);
}
