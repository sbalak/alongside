import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';

import { api, ApiError } from '@/lib/api/client';
import { clearSession, loadSession, saveSession } from '@/lib/session';

export type Parent = {
  id: string;
  email: string;
  displayName: string | null;
  role?: string;
};

export type FamilyMember = {
  userId: string;
  email: string;
  displayName: string | null;
  role: string;
};

export type ParentInvite = {
  id: string;
  email: string;
  role: string;
  status: 'pending' | 'accepted' | 'expired' | string;
  createdAt: string;
  expiresAt: string;
  acceptedAt?: string | null;
};

export type FamilyRecord = {
  id: string;
  name: string | null;
  timeZone: string;
};

type Account = {
  parent: Parent;
  family: FamilyRecord;
  token?: string;
};

type AuthStatus = 'loading' | 'anonymous' | 'ready' | 'error';

type AuthValue = {
  status: AuthStatus;
  parent: Parent | null;
  family: FamilyRecord | null;
  problem: string | null;
  register: (email: string, password: string) => Promise<void>;
  login: (email: string, password: string) => Promise<void>;
  signOut: () => Promise<void>;
  refresh: () => Promise<void>;
  saveFamily: (timeZone: string, name?: string) => Promise<void>;
};

const AuthContext = createContext<AuthValue | null>(null);

function deviceTimeZone() {
  return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [status, setStatus] = useState<AuthStatus>('loading');
  const [parent, setParent] = useState<Parent | null>(null);
  const [family, setFamily] = useState<FamilyRecord | null>(null);
  const [problem, setProblem] = useState<string | null>(null);

  const apply = useCallback(async (account: Account, persistToken?: string) => {
    setParent(account.parent);
    setFamily(account.family);
    setProblem(null);
    setStatus('ready');
    const token = persistToken ?? account.token;
    if (token) {
      await saveSession({ email: account.parent.email, token });
    }
  }, []);

  const refresh = useCallback(async () => {
    try {
      const stored = await loadSession();
      if (!stored) {
        setParent(null);
        setFamily(null);
        setProblem(null);
        setStatus('anonymous');
        return;
      }
      await apply(await api<Account>('/me'));
    } catch (error) {
      setParent(null);
      setFamily(null);
      if (error instanceof ApiError && error.status === 401) {
        await clearSession();
        setProblem(null);
        setStatus('anonymous');
        return;
      }
      setProblem(error instanceof Error ? error.message : 'Something went wrong. Please try again.');
      setStatus('error');
    }
  }, [apply]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  useEffect(() => {
    if (status !== 'ready' || !family) {
      return;
    }
    const deviceZone = deviceTimeZone();
    if (!deviceZone || deviceZone === family.timeZone) {
      return;
    }
    api<{ family: FamilyRecord }>('/family', {
      method: 'PATCH',
      body: { timeZone: deviceZone },
    })
      .then((data) => setFamily(data.family))
      .catch(() => undefined);
  }, [status, family]);

  const value = useMemo<AuthValue>(
    () => ({
      status,
      parent,
      family,
      problem,
      refresh,
      async register(email: string, password: string) {
        const account = await api<Account>('/auth/register', {
          method: 'POST',
          body: { email, password, timeZone: deviceTimeZone() },
        });
        await apply(account, account.token);
      },
      async login(email: string, password: string) {
        const account = await api<Account>('/auth/login', {
          method: 'POST',
          body: { email, password, timeZone: deviceTimeZone() },
        });
        await apply(account, account.token);
      },
      async signOut() {
        try {
          await api('/auth/logout', { method: 'POST' });
        } catch {
          // Best-effort server logout.
        }
        await clearSession();
        setParent(null);
        setFamily(null);
        setProblem(null);
        setStatus('anonymous');
      },
      async saveFamily(timeZone: string, name?: string) {
        const data = await api<{ family: FamilyRecord }>('/family', {
          method: 'PATCH',
          body: name === undefined ? { timeZone } : { timeZone, name },
        });
        setFamily(data.family);
      },
    }),
    [status, parent, family, problem, refresh, apply],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const value = useContext(AuthContext);
  if (!value) {
    throw new Error('useAuth must be used inside AuthProvider');
  }
  return value;
}
