'use client';

import { useEffect, useState } from 'react';

type Run = {
  id: string;
  ageWindow: string;
  targetCount: number;
  createdCount: number;
  skippedSimilar: number;
  provider: string;
  model: string;
  promptTokens: number;
  completionTokens: number;
  totalTokens: number;
  status: string;
  errorMessage: string | null;
  createdAtUtc: string;
  completedAtUtc: string | null;
};

export default function RunsPage() {
  const [runs, setRuns] = useState<Run[]>([]);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    void fetch('/api/generate/runs')
      .then(async (res) => {
        const json = await res.json();
        if (!res.ok) {
          throw new Error(json.error || 'Failed to load runs');
        }
        setRuns(json.runs);
      })
      .catch((err: unknown) => setError(err instanceof Error ? err.message : 'Failed'));
  }, []);

  return (
    <div>
      <h1>Generation runs</h1>
      <p className="muted">Each batch job records model, tokens, created drafts, and near-duplicates skipped.</p>
      {error ? <div className="notice">{error}</div> : null}
      <div className="card">
        <table>
          <thead>
            <tr>
              <th>When</th>
              <th>Age</th>
              <th>Created</th>
              <th>Skipped</th>
              <th>Tokens</th>
              <th>Model</th>
              <th>Status</th>
            </tr>
          </thead>
          <tbody>
            {runs.map((run) => (
              <tr key={run.id}>
                <td className="muted">{run.createdAtUtc}</td>
                <td>{run.ageWindow}</td>
                <td>
                  {run.createdCount}/{run.targetCount}
                </td>
                <td>{run.skippedSimilar}</td>
                <td>{run.totalTokens.toLocaleString()}</td>
                <td className="muted">
                  {run.provider}/{run.model}
                </td>
                <td>
                  <span className={`badge ${run.status === 'completed' ? 'approved' : 'draft'}`}>{run.status}</span>
                  {run.errorMessage ? <div className="muted">{run.errorMessage}</div> : null}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {runs.length === 0 ? <p className="muted">No runs yet.</p> : null}
      </div>
    </div>
  );
}
