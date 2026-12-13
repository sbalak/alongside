import sql from 'mssql';

import { assertDashboardAccess } from '@/lib/env';

let pool: sql.ConnectionPool | null = null;

function required(name: string): string {
  const value = process.env[name]?.trim();
  if (!value) {
    throw new Error(`Missing ${name} in .env (dashboard talks to SQL directly, not the public API)`);
  }
  return value;
}

/**
 * Local-only DB access for the catalogue dashboard.
 * Credentials stay in this app's .env — nothing is added to the public alongside-server HTTP API.
 */
export async function getPool(access: 'read' | 'write' = 'read'): Promise<sql.ConnectionPool> {
  assertDashboardAccess(access);
  if (pool?.connected) {
    return pool;
  }

  const encrypt = (process.env.SQLSERVER_ENCRYPT ?? 'true').toLowerCase() !== 'false';
  pool = await new sql.ConnectionPool({
    server: required('SQLSERVER_HOST'),
    port: Number(process.env.SQLSERVER_PORT ?? 1433),
    database: required('SQLSERVER_DATABASE'),
    user: required('SQLSERVER_USER'),
    password: required('SQLSERVER_PASSWORD'),
    options: {
      encrypt,
      trustServerCertificate: !encrypt,
    },
    pool: { max: 5, min: 0, idleTimeoutMillis: 30000 },
  }).connect();
  return pool;
}

export { sql };
