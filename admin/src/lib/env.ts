/**
 * Catalogue dashboard environment gate.
 * Default target is DEV. PROD writes require an explicit allow flag.
 */
export type AlongsideEnv = 'dev' | 'prod';

export function alongsideEnv(): AlongsideEnv {
  const raw = (process.env.ALONGSIDE_ENV ?? 'dev').trim().toLowerCase();
  return raw === 'prod' || raw === 'production' ? 'prod' : 'dev';
}

export function assertDashboardAccess(action: 'read' | 'write'): void {
  const env = alongsideEnv();
  if (env === 'dev') {
    return;
  }
  if (action === 'read') {
    return;
  }
  if ((process.env.ALLOW_PROD_WRITE ?? '').trim().toLowerCase() !== 'true') {
    throw new Error(
      'PROD writes blocked. Set ALONGSIDE_ENV=dev for normal catalogue work, or ALLOW_PROD_WRITE=true for a controlled PROD change.',
    );
  }
}

export function envBanner(): {
  env: AlongsideEnv;
  label: string;
  host: string;
  database: string;
  via: string;
} {
  const bridge = process.env.CATALOGUE_BRIDGE_URL?.trim();
  return {
    env: alongsideEnv(),
    label: alongsideEnv() === 'prod' ? 'PROD' : 'DEV',
    host: bridge ? 'LocalDB via bridge' : process.env.SQLSERVER_HOST?.trim() || '(unset)',
    database: bridge ? 'alongside-db' : process.env.SQLSERVER_DATABASE?.trim() || '(unset)',
    via: bridge ? bridge : 'direct-sql',
  };
}
