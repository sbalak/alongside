import { randomUUID } from 'crypto';

import { bridge, usingBridge } from '@/lib/bridge';
import { getPool, sql } from '@/lib/db';
import { slugify } from '@/lib/similarity';
import type { TopicStatus } from '@/lib/worlds';

export type TopicRow = {
  id: string;
  slug: string;
  ageWindow: string;
  learningWorld: string;
  subject: string;
  title: string;
  summary: string;
  whyReal: string | null;
  whatToNotice: string | null;
  isActive: boolean;
  status: TopicStatus;
  generationProvider: string | null;
  generationModel: string | null;
  generatedAtUtc: string | null;
  createdAtUtc: string;
  updatedAtUtc: string;
};

export type TopicStats = {
  total: number;
  byAge: Record<string, number>;
  byStatus: Record<string, number>;
  byWorld: Record<string, number>;
  liveApproved: number;
  draft: number;
  withModel: number;
};

export async function listTopics(filters: {
  ageWindow?: string;
  status?: string;
  learningWorld?: string;
  q?: string;
  limit?: number;
}): Promise<TopicRow[]> {
  if (usingBridge()) {
    const params = new URLSearchParams();
    if (filters.ageWindow) params.set('ageWindow', filters.ageWindow);
    if (filters.status) params.set('status', filters.status);
    if (filters.learningWorld) params.set('learningWorld', filters.learningWorld);
    if (filters.q) params.set('q', filters.q);
    if (filters.limit) params.set('limit', String(filters.limit));
    const data = await bridge.topics(params.toString());
    return data.topics as TopicRow[];
  }

  const pool = await getPool();
  const req = pool.request();
  const where: string[] = ['1=1'];
  if (filters.ageWindow) {
    req.input('age', sql.NVarChar(20), filters.ageWindow);
    where.push('AgeWindow = @age');
  }
  if (filters.status) {
    req.input('status', sql.NVarChar(20), filters.status);
    where.push('Status = @status');
  }
  if (filters.learningWorld) {
    req.input('world', sql.NVarChar(50), filters.learningWorld);
    where.push('LearningWorld = @world');
  }
  if (filters.q?.trim()) {
    req.input('q', sql.NVarChar(200), `%${filters.q.trim()}%`);
    where.push('(Title LIKE @q OR Subject LIKE @q OR Summary LIKE @q)');
  }
  const limit = Math.min(Math.max(filters.limit ?? 200, 1), 1000);
  req.input('limit', sql.Int, limit);

  const result = await req.query(`
    SELECT TOP (@limit)
      CONVERT(varchar(36), Id) AS id,
      Slug AS slug,
      AgeWindow AS ageWindow,
      LearningWorld AS learningWorld,
      Subject AS subject,
      Title AS title,
      Summary AS summary,
      WhyReal AS whyReal,
      WhatToNotice AS whatToNotice,
      IsActive AS isActive,
      Status AS status,
      GenerationProvider AS generationProvider,
      GenerationModel AS generationModel,
      CONVERT(varchar(33), GeneratedAtUtc, 127) AS generatedAtUtc,
      CONVERT(varchar(33), CreatedAtUtc, 127) AS createdAtUtc,
      CONVERT(varchar(33), UpdatedAtUtc, 127) AS updatedAtUtc
    FROM Topics
    WHERE ${where.join(' AND ')}
    ORDER BY UpdatedAtUtc DESC`);

  return result.recordset as TopicRow[];
}

export async function getStats(): Promise<TopicStats> {
  if (usingBridge()) {
    const data = (await bridge.stats()) as TopicStats;
    return {
      total: Number(data.total ?? 0),
      liveApproved: Number(data.liveApproved ?? 0),
      draft: Number(data.draft ?? 0),
      withModel: Number(data.withModel ?? 0),
      byAge: (data.byAge as Record<string, number>) ?? {},
      byStatus: (data.byStatus as Record<string, number>) ?? {},
      byWorld: (data.byWorld as Record<string, number>) ?? {},
    };
  }

  const pool = await getPool();
  const summaryResult = await pool.request().query(`
    SELECT
      COUNT(*) AS total,
      SUM(CASE WHEN Status = 'approved' AND IsActive = 1 THEN 1 ELSE 0 END) AS liveApproved,
      SUM(CASE WHEN Status = 'draft' THEN 1 ELSE 0 END) AS draft,
      SUM(CASE WHEN GenerationModel IS NOT NULL AND GenerationModel <> '' THEN 1 ELSE 0 END) AS withModel
    FROM Topics`);
  const summary = summaryResult.recordset[0] as {
    total: number;
    liveApproved: number;
    draft: number;
    withModel: number;
  };

  const ageResult = await pool
    .request()
    .query(`SELECT AgeWindow AS ageWindow, COUNT(*) AS count FROM Topics GROUP BY AgeWindow`);
  const statusResult = await pool
    .request()
    .query(`SELECT Status AS status, COUNT(*) AS count FROM Topics GROUP BY Status`);
  const worldResult = await pool
    .request()
    .query(`SELECT LearningWorld AS learningWorld, COUNT(*) AS count FROM Topics GROUP BY LearningWorld`);

  const byAge: Record<string, number> = {};
  for (const row of ageResult.recordset as Array<{ ageWindow: string; count: number }>) {
    byAge[row.ageWindow] = row.count;
  }
  const byStatus: Record<string, number> = {};
  for (const row of statusResult.recordset as Array<{ status: string; count: number }>) {
    byStatus[row.status] = row.count;
  }
  const byWorld: Record<string, number> = {};
  for (const row of worldResult.recordset as Array<{ learningWorld: string; count: number }>) {
    byWorld[row.learningWorld] = row.count;
  }

  return {
    total: Number(summary.total ?? 0),
    liveApproved: Number(summary.liveApproved ?? 0),
    draft: Number(summary.draft ?? 0),
    withModel: Number(summary.withModel ?? 0),
    byAge,
    byStatus,
    byWorld,
  };
}

export async function listAllTitles(): Promise<string[]> {
  if (usingBridge()) {
    const data = await bridge.titles();
    return data.titles;
  }
  const pool = await getPool();
  const result = await pool.request().query(`SELECT Title AS title FROM Topics`);
  return (result.recordset as Array<{ title: string }>).map((row) => row.title);
}

export async function countByWorld(ageWindow: string): Promise<Record<string, number>> {
  if (usingBridge()) {
    return bridge.worlds(ageWindow);
  }
  const pool = await getPool();
  const result = await pool
    .request()
    .input('age', sql.NVarChar(20), ageWindow)
    .query(
      `SELECT LearningWorld AS learningWorld, COUNT(*) AS count
       FROM Topics WHERE AgeWindow = @age AND Status <> 'rejected'
       GROUP BY LearningWorld`,
    );
  const out: Record<string, number> = {};
  for (const row of result.recordset as Array<{ learningWorld: string; count: number }>) {
    out[row.learningWorld] = row.count;
  }
  return out;
}

export async function insertDraftTopic(input: {
  ageWindow: string;
  learningWorld: string;
  subject: string;
  title: string;
  summary: string;
  whyReal: string;
  whatToNotice: string;
  provider: string;
  model: string;
}): Promise<{ id: string; slug: string }> {
  const slug = slugify(input.title, input.ageWindow);
  if (usingBridge()) {
    return bridge.insertDraft({ ...input, slug });
  }

  const pool = await getPool('write');
  const id = randomUUID();
  const now = new Date();
  await pool
    .request()
    .input('id', sql.UniqueIdentifier, id)
    .input('slug', sql.NVarChar(200), slug)
    .input('window', sql.NVarChar(20), input.ageWindow)
    .input('world', sql.NVarChar(50), input.learningWorld)
    .input('subject', sql.NVarChar(100), input.subject.slice(0, 100))
    .input('title', sql.NVarChar(200), input.title.slice(0, 200))
    .input('summary', sql.NVarChar(500), input.summary.slice(0, 500))
    .input('whyReal', sql.NVarChar(500), input.whyReal.slice(0, 500) || null)
    .input('whatToNotice', sql.NVarChar(500), input.whatToNotice.slice(0, 500) || null)
    .input('provider', sql.NVarChar(50), input.provider)
    .input('model', sql.NVarChar(100), input.model)
    .input('generatedAt', sql.DateTime2, now)
    .input('now', sql.DateTime2, now)
    .query(`
      INSERT INTO Topics (
        Id, Slug, AgeWindow, LearningWorld, Subject, Title, Summary, WhyReal, WhatToNotice,
        IsActive, Status, GenerationProvider, GenerationModel, GeneratedAtUtc, CreatedAtUtc, UpdatedAtUtc
      ) VALUES (
        @id, @slug, @window, @world, @subject, @title, @summary, @whyReal, @whatToNotice,
        0, 'draft', @provider, @model, @generatedAt, @now, @now
      )`);
  return { id, slug };
}

export async function setTopicStatus(id: string, status: TopicStatus): Promise<void> {
  if (usingBridge()) {
    await bridge.setStatus(id, status);
    return;
  }
  const pool = await getPool('write');
  const isActive = status === 'approved';
  await pool
    .request()
    .input('id', sql.UniqueIdentifier, id)
    .input('status', sql.NVarChar(20), status)
    .input('active', sql.Bit, isActive)
    .input('now', sql.DateTime2, new Date())
    .query(`
      UPDATE Topics
      SET Status = @status, IsActive = @active, UpdatedAtUtc = @now
      WHERE Id = @id`);
}

export async function createGenerationRun(input: {
  ageWindow: string;
  targetCount: number;
  provider: string;
  model: string;
}): Promise<string> {
  if (usingBridge()) {
    const data = await bridge.createRun(input);
    return data.id;
  }
  const pool = await getPool('write');
  const id = randomUUID();
  await pool
    .request()
    .input('id', sql.UniqueIdentifier, id)
    .input('age', sql.NVarChar(20), input.ageWindow)
    .input('target', sql.Int, input.targetCount)
    .input('provider', sql.NVarChar(50), input.provider)
    .input('model', sql.NVarChar(100), input.model)
    .input('now', sql.DateTime2, new Date())
    .query(`
      INSERT INTO TopicGenerationRuns (
        Id, AgeWindow, TargetCount, CreatedCount, SkippedSimilar, Provider, Model,
        PromptTokens, CompletionTokens, TotalTokens, Status, CreatedAtUtc
      ) VALUES (
        @id, @age, @target, 0, 0, @provider, @model, 0, 0, 0, 'running', @now
      )`);
  return id;
}

export async function finishGenerationRun(input: {
  id: string;
  createdCount: number;
  skippedSimilar: number;
  promptTokens: number;
  completionTokens: number;
  totalTokens: number;
  status: 'completed' | 'failed';
  errorMessage?: string;
}): Promise<void> {
  if (usingBridge()) {
    await bridge.finishRun(input.id, {
      createdCount: input.createdCount,
      skippedSimilar: input.skippedSimilar,
      promptTokens: input.promptTokens,
      completionTokens: input.completionTokens,
      totalTokens: input.totalTokens,
      status: input.status,
      errorMessage: input.errorMessage ?? null,
    });
    return;
  }
  const pool = await getPool('write');
  await pool
    .request()
    .input('id', sql.UniqueIdentifier, input.id)
    .input('created', sql.Int, input.createdCount)
    .input('skipped', sql.Int, input.skippedSimilar)
    .input('prompt', sql.Int, input.promptTokens)
    .input('completion', sql.Int, input.completionTokens)
    .input('total', sql.Int, input.totalTokens)
    .input('status', sql.NVarChar(20), input.status)
    .input('error', sql.NVarChar(1000), input.errorMessage ?? null)
    .input('now', sql.DateTime2, new Date())
    .query(`
      UPDATE TopicGenerationRuns
      SET CreatedCount = @created,
          SkippedSimilar = @skipped,
          PromptTokens = @prompt,
          CompletionTokens = @completion,
          TotalTokens = @total,
          Status = @status,
          ErrorMessage = @error,
          CompletedAtUtc = @now
      WHERE Id = @id`);
}

export async function listGenerationRuns(limit = 20) {
  if (usingBridge()) {
    const data = await bridge.listRuns(limit);
    return data.runs;
  }
  const pool = await getPool();
  const result = await pool
    .request()
    .input('limit', sql.Int, limit)
    .query(`
      SELECT TOP (@limit)
        CONVERT(varchar(36), Id) AS id,
        AgeWindow AS ageWindow,
        TargetCount AS targetCount,
        CreatedCount AS createdCount,
        SkippedSimilar AS skippedSimilar,
        Provider AS provider,
        Model AS model,
        PromptTokens AS promptTokens,
        CompletionTokens AS completionTokens,
        TotalTokens AS totalTokens,
        Status AS status,
        ErrorMessage AS errorMessage,
        CONVERT(varchar(33), CreatedAtUtc, 127) AS createdAtUtc,
        CONVERT(varchar(33), CompletedAtUtc, 127) AS completedAtUtc
      FROM TopicGenerationRuns
      ORDER BY CreatedAtUtc DESC`);
  return result.recordset;
}
