'use client';

import { useEffect, useState } from 'react';

import { AGE_WINDOWS_3_TO_10, TARGET_PER_AGE } from '@/lib/worlds';

type EstimatePayload = {
  existingInWindow: number;
  remainingToCatalogue: number;
  catalogueTarget: number;
  requestCount: number;
  willGenerate: number;
  estimate: {
    batches: number;
    batchSize: number;
    promptTokens: number;
    completionTokens: number;
    totalTokens: number;
    estimatedUsd: number;
    model: string;
    provider: string;
    note: string;
  };
};

export default function GeneratePage() {
  const [ageWindow, setAgeWindow] = useState<string>(AGE_WINDOWS_3_TO_10[0]);
  const [count, setCount] = useState(25);
  const [estimate, setEstimate] = useState<EstimatePayload | null>(null);
  const [log, setLog] = useState<string>('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const refreshEstimate = async (age = ageWindow, nextCount = count) => {
    setError(null);
    const res = await fetch(
      `/api/generate/estimate?ageWindow=${encodeURIComponent(age)}&count=${nextCount}`,
    );
    const json = await res.json();
    if (!res.ok) {
      throw new Error(json.error || 'Estimate failed');
    }
    setEstimate(json);
  };

  useEffect(() => {
    void refreshEstimate().catch((err: unknown) => setError(err instanceof Error ? err.message : 'Estimate failed'));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ageWindow, count]);

  const runGenerate = async () => {
    setBusy(true);
    setError(null);
    setLog(`Starting generation of up to ${count} new drafts for ${ageWindow}…\n`);
    try {
      const res = await fetch('/api/generate', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ageWindow, count, batchSize: 25 }),
      });
      const json = await res.json();
      setLog((prev) => `${prev}${JSON.stringify(json, null, 2)}\n`);
      if (!res.ok) {
        throw new Error(json.error || 'Generation failed');
      }
      await refreshEstimate();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Generation failed');
    } finally {
      setBusy(false);
    }
  };

  return (
    <div>
      <h1>Generate catalogue</h1>
      <p className="muted">
        Creates <strong>new draft</strong> topics for one age window (up to {TARGET_PER_AGE} total). Similar titles
        already in the database are skipped. Review drafts on Topics before approving them live.
      </p>

      <div className="filters">
        <label className="muted">
          Age
          <select value={ageWindow} onChange={(e) => setAgeWindow(e.target.value)} disabled={busy}>
            {AGE_WINDOWS_3_TO_10.map((age) => (
              <option key={age} value={age}>
                {age}
              </option>
            ))}
          </select>
        </label>
        <label className="muted">
          New drafts this run
          <input
            type="number"
            min={1}
            max={TARGET_PER_AGE}
            value={count}
            disabled={busy}
            onChange={(e) => setCount(Math.min(Math.max(Number(e.target.value) || 1, 1), TARGET_PER_AGE))}
          />
        </label>
        <button type="button" className="secondary" disabled={busy} onClick={() => void refreshEstimate()}>
          Refresh estimate
        </button>
        <button
          type="button"
          disabled={busy || (estimate != null && estimate.willGenerate === 0)}
          onClick={() => void runGenerate()}
        >
          {busy ? 'Generating…' : `Generate ${estimate?.willGenerate ?? count} drafts for ${ageWindow}`}
        </button>
      </div>

      {error ? <div className="notice">{error}</div> : null}

      {estimate ? (
        <div className="card">
          <h2>Token & cost guidance</h2>
          <div className="grid">
            <div className="stat">
              <span className="muted">Already in window</span>
              <strong>{estimate.existingInWindow}</strong>
            </div>
            <div className="stat">
              <span className="muted">Room left to {estimate.catalogueTarget}</span>
              <strong>{estimate.remainingToCatalogue}</strong>
            </div>
            <div className="stat">
              <span className="muted">This run will create</span>
              <strong>{estimate.willGenerate}</strong>
            </div>
            <div className="stat">
              <span className="muted">Est. USD</span>
              <strong>${estimate.estimate.estimatedUsd.toFixed(2)}</strong>
            </div>
          </div>
          {estimate.willGenerate === 0 ? (
            <div className="notice" style={{ marginTop: 12 }}>
              Nothing to generate — {ageWindow} already has {estimate.existingInWindow} topics
              {estimate.remainingToCatalogue === 0
                ? ` (catalogue full at ${estimate.catalogueTarget}).`
                : '.'}
            </div>
          ) : null}
          <p className="muted" style={{ marginTop: 12 }}>
            Model: <strong>{estimate.estimate.model}</strong> · Provider: <strong>{estimate.estimate.provider}</strong> ·
            Est. tokens: {estimate.estimate.totalTokens.toLocaleString()} · Batches: {estimate.estimate.batches} × ~
            {estimate.estimate.batchSize}
          </p>
          <p className="muted">{estimate.estimate.note}</p>
        </div>
      ) : null}

      {log ? <pre className="log">{log}</pre> : null}
    </div>
  );
}
