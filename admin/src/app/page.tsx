'use client';

import { useEffect, useState } from 'react';

import { AGE_WINDOWS_3_TO_10, TARGET_PER_AGE, WORLD_LABELS } from '@/lib/worlds';

type StatsPayload = {
  stats: {
    total: number;
    liveApproved: number;
    draft: number;
    withModel: number;
    byAge: Record<string, number>;
    byStatus: Record<string, number>;
    byWorld: Record<string, number>;
  };
  coverage: Array<{ ageWindow: string; count: number; target: number; remaining: number }>;
};

export default function OverviewPage() {
  const [data, setData] = useState<StatsPayload | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    void fetch('/api/topics/stats')
      .then(async (res) => {
        const json = await res.json();
        if (!res.ok) {
          throw new Error(json.error || 'Failed to load stats');
        }
        setData(json);
      })
      .catch((err: unknown) => setError(err instanceof Error ? err.message : 'Failed to load'));
  }, []);

  return (
    <div>
      <h1>Catalogue overview</h1>
      <p className="muted">
        Local catalogue admin against the <strong>DEV</strong> database. Target for ages 3–10:{' '}
        {AGE_WINDOWS_3_TO_10.length} × {TARGET_PER_AGE} = {AGE_WINDOWS_3_TO_10.length * TARGET_PER_AGE} topics.
        Drafts stay off Today until approved.
      </p>

      {error ? (
        <div className="notice">
          <strong>Database not connected.</strong>
          <div style={{ marginTop: 8 }}>{error}</div>
          <div className="muted" style={{ marginTop: 10 }}>
            Prefer local DEV via <code>Repositories\alongside.bat</code> (LocalDB + catalogue bridge). Ensure{' '}
            <code>CATALOGUE_BRIDGE_URL=http://127.0.0.1:8090</code> is in the dashboard <code>.env</code>, with AI keys
            for Generate.
          </div>
        </div>
      ) : null}
      {!data && !error ? <p className="muted">Loading stats…</p> : null}

      {data ? (
        <>
          <div className="grid">
            <div className="stat">
              <span className="muted">Total in DB</span>
              <strong>{data.stats.total}</strong>
            </div>
            <div className="stat">
              <span className="muted">Live (approved)</span>
              <strong>{data.stats.liveApproved}</strong>
            </div>
            <div className="stat">
              <span className="muted">Drafts</span>
              <strong>{data.stats.draft}</strong>
            </div>
            <div className="stat">
              <span className="muted">With model tag</span>
              <strong>{data.stats.withModel}</strong>
            </div>
          </div>

          <div className="card">
            <h2>Coverage 3–10</h2>
            <table>
              <thead>
                <tr>
                  <th>Age</th>
                  <th>Count</th>
                  <th>Target</th>
                  <th>Remaining</th>
                </tr>
              </thead>
              <tbody>
                {data.coverage.map((row) => (
                  <tr key={row.ageWindow}>
                    <td>{row.ageWindow}</td>
                    <td>{row.count}</td>
                    <td>{row.target}</td>
                    <td>{row.remaining}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <div className="card">
            <h2>By world</h2>
            <table>
              <thead>
                <tr>
                  <th>World</th>
                  <th>Count</th>
                </tr>
              </thead>
              <tbody>
                {Object.entries(data.stats.byWorld)
                  .sort((a, b) => b[1] - a[1])
                  .map(([world, count]) => (
                    <tr key={world}>
                      <td>{WORLD_LABELS[world as keyof typeof WORLD_LABELS] ?? world}</td>
                      <td>{count}</td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </div>
        </>
      ) : null}
    </div>
  );
}
