'use client';

import { useCallback, useEffect, useState } from 'react';

import {
  ALL_AGE_WINDOWS,
  LEARNING_WORLDS,
  TOPIC_STATUSES,
  WORLD_LABELS,
  type TopicStatus,
} from '@/lib/worlds';

type Topic = {
  id: string;
  title: string;
  subject: string;
  ageWindow: string;
  learningWorld: string;
  summary: string;
  status: TopicStatus;
  isActive: boolean;
  generationModel: string | null;
  generationProvider: string | null;
};

export default function TopicsPage() {
  const [topics, setTopics] = useState<Topic[]>([]);
  const [ageWindow, setAgeWindow] = useState('');
  const [status, setStatus] = useState('draft');
  const [learningWorld, setLearningWorld] = useState('');
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [busyId, setBusyId] = useState<string | null>(null);

  const load = useCallback(async () => {
    setError(null);
    const params = new URLSearchParams();
    if (ageWindow) params.set('ageWindow', ageWindow);
    if (status) params.set('status', status);
    if (learningWorld) params.set('learningWorld', learningWorld);
    if (q.trim()) params.set('q', q.trim());
    params.set('limit', '300');
    const res = await fetch(`/api/topics?${params}`);
    const json = await res.json();
    if (!res.ok) {
      throw new Error(json.error || 'Failed to load topics');
    }
    setTopics(json.topics);
  }, [ageWindow, status, learningWorld, q]);

  useEffect(() => {
    void load().catch((err: unknown) => setError(err instanceof Error ? err.message : 'Failed'));
  }, [load]);

  const setTopicStatus = async (id: string, next: TopicStatus) => {
    setBusyId(id);
    setError(null);
    try {
      const res = await fetch(`/api/topics/${id}/status`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ status: next }),
      });
      const json = await res.json();
      if (!res.ok) {
        throw new Error(json.error || 'Update failed');
      }
      await load();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Update failed');
    } finally {
      setBusyId(null);
    }
  };

  return (
    <div>
      <h1>Topics</h1>
      <p className="muted">List, filter, and approve drafts so they become live for Today.</p>

      <div className="filters">
        <select value={ageWindow} onChange={(e) => setAgeWindow(e.target.value)}>
          <option value="">All ages</option>
          {ALL_AGE_WINDOWS.map((age) => (
            <option key={age} value={age}>
              {age}
            </option>
          ))}
        </select>
        <select value={status} onChange={(e) => setStatus(e.target.value)}>
          <option value="">All statuses</option>
          {TOPIC_STATUSES.map((item) => (
            <option key={item} value={item}>
              {item}
            </option>
          ))}
        </select>
        <select value={learningWorld} onChange={(e) => setLearningWorld(e.target.value)}>
          <option value="">All worlds</option>
          {LEARNING_WORLDS.map((world) => (
            <option key={world} value={world}>
              {WORLD_LABELS[world]}
            </option>
          ))}
        </select>
        <input
          type="text"
          placeholder="Search title / subject"
          value={q}
          onChange={(e) => setQ(e.target.value)}
        />
        <button type="button" className="secondary" onClick={() => void load()}>
          Refresh
        </button>
      </div>

      {error ? <div className="notice">{error}</div> : null}

      <div className="card">
        <table>
          <thead>
            <tr>
              <th>Title</th>
              <th>Age</th>
              <th>World</th>
              <th>Status</th>
              <th>Model</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {topics.map((topic) => (
              <tr key={topic.id}>
                <td>
                  <div>{topic.title}</div>
                  <div className="muted">{topic.subject}</div>
                </td>
                <td>{topic.ageWindow}</td>
                <td>{WORLD_LABELS[topic.learningWorld as keyof typeof WORLD_LABELS] ?? topic.learningWorld}</td>
                <td>
                  <span className={`badge ${topic.status}`}>{topic.status}</span>
                </td>
                <td className="muted">{topic.generationModel ?? '—'}</td>
                <td>
                  <div className="row-actions">
                    {topic.status !== 'approved' ? (
                      <button
                        type="button"
                        disabled={busyId === topic.id}
                        onClick={() => void setTopicStatus(topic.id, 'approved')}
                      >
                        Approve
                      </button>
                    ) : null}
                    {topic.status !== 'rejected' ? (
                      <button
                        type="button"
                        className="danger"
                        disabled={busyId === topic.id}
                        onClick={() => void setTopicStatus(topic.id, 'rejected')}
                      >
                        Reject
                      </button>
                    ) : null}
                    {topic.status !== 'draft' ? (
                      <button
                        type="button"
                        className="secondary"
                        disabled={busyId === topic.id}
                        onClick={() => void setTopicStatus(topic.id, 'draft')}
                      >
                        Back to draft
                      </button>
                    ) : null}
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {topics.length === 0 ? <p className="muted">No topics match these filters.</p> : null}
      </div>
    </div>
  );
}
