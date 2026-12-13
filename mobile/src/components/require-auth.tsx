import { Redirect } from 'expo-router';
import type { ReactNode } from 'react';

import { SplashGate } from '@/components/splash-gate';
import { useAuth } from '@/lib/auth';

/** Keeps lesson and journal screens signed-in without putting them inside the tab navigator. */
export function RequireAuth({ children }: { children: ReactNode }) {
  const auth = useAuth();
  if (auth.status === 'loading') {
    return <SplashGate notice="Opening" />;
  }
  if (auth.status !== 'ready') {
    return <Redirect href="/" />;
  }
  return <>{children}</>;
}
