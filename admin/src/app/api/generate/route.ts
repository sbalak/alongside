import { NextRequest, NextResponse } from 'next/server';

import { generateTopicBatch } from '@/lib/azure';
import { isSimilarToExisting } from '@/lib/similarity';
import {
  countByWorld,
  createGenerationRun,
  finishGenerationRun,
  insertDraftTopic,
  listAllTitles,
} from '@/lib/topics';
import { LEARNING_WORLDS, TARGET_PER_AGE } from '@/lib/worlds';

export const runtime = 'nodejs';
export const maxDuration = 300;

export async function POST(request: NextRequest) {
  const body = (await request.json()) as {
    ageWindow?: string;
    /** How many NEW drafts to create this run (preferred). */
    count?: number;
    /** Legacy: treated the same as count. */
    target?: number;
    batchSize?: number;
    dryRun?: boolean;
  };

  const ageWindow = body.ageWindow?.trim();
  if (!ageWindow) {
    return NextResponse.json({ error: 'ageWindow is required' }, { status: 400 });
  }

  const requestedRaw = body.count ?? body.target ?? 25;
  const requested = Math.min(Math.max(requestedRaw, 1), TARGET_PER_AGE);
  const batchSize = Math.min(Math.max(body.batchSize ?? 25, 5), 40);
  const dryRun = Boolean(body.dryRun);

  const existingTitles = await listAllTitles();
  const worldCounts = await countByWorld(ageWindow);
  for (const world of LEARNING_WORLDS) {
    worldCounts[world] = worldCounts[world] ?? 0;
  }

  const alreadyInWindow = Object.values(worldCounts).reduce((sum, n) => sum + n, 0);
  const roomLeft = Math.max(TARGET_PER_AGE - alreadyInWindow, 0);
  const need = Math.min(requested, roomLeft);
  if (need === 0) {
    return NextResponse.json({
      ok: true,
      message:
        roomLeft === 0
          ? `${ageWindow} already has ${alreadyInWindow} topics (catalogue full at ${TARGET_PER_AGE}).`
          : `${ageWindow} has ${alreadyInWindow} topics; nothing to create for requested ${requested}.`,
      created: 0,
      skippedSimilar: 0,
      alreadyInWindow,
      roomLeft,
      usage: { promptTokens: 0, completionTokens: 0, totalTokens: 0 },
    });
  }

  if (dryRun) {
    return NextResponse.json({
      ok: true,
      dryRun: true,
      ageWindow,
      need,
      alreadyInWindow,
      existingCatalogueTitles: existingTitles.length,
    });
  }

  const provider = process.env.AI_PROVIDER?.trim() || 'azure_openai';
  const model = process.env.AI_MODEL?.trim() || '';
  const runId = await createGenerationRun({
    ageWindow,
    targetCount: need,
    provider,
    model,
  });

  let created = 0;
  let skippedSimilar = 0;
  let promptTokens = 0;
  let completionTokens = 0;
  const workingTitles = [...existingTitles];
  const createdSamples: Array<{ title: string; learningWorld: string }> = [];

  try {
    let guard = 0;
    while (created < need && guard < 40) {
      guard += 1;
      const remaining = need - created;
      const ask = Math.min(batchSize, remaining + 5);
      const { topics, usage } = await generateTopicBatch({
        ageWindow,
        count: ask,
        avoidTitles: workingTitles,
        worldCounts,
      });
      promptTokens += usage.promptTokens;
      completionTokens += usage.completionTokens;

      for (const draft of topics) {
        if (created >= need) {
          break;
        }
        const title = draft.title?.trim();
        const world = draft.learningWorld?.trim();
        if (!title || !world || !LEARNING_WORLDS.includes(world as (typeof LEARNING_WORLDS)[number])) {
          skippedSimilar += 1;
          continue;
        }
        if (isSimilarToExisting(title, workingTitles)) {
          skippedSimilar += 1;
          continue;
        }
        try {
          await insertDraftTopic({
            ageWindow,
            learningWorld: world,
            subject: (draft.subject || 'Curiosity').trim(),
            title,
            summary: (draft.summary || title).trim(),
            whyReal: (draft.whyReal || '').trim(),
            whatToNotice: (draft.whatToNotice || '').trim(),
            provider,
            model,
          });
          workingTitles.push(title);
          worldCounts[world] = (worldCounts[world] ?? 0) + 1;
          created += 1;
          if (createdSamples.length < 8) {
            createdSamples.push({ title, learningWorld: world });
          }
        } catch {
          skippedSimilar += 1;
        }
      }
    }

    await finishGenerationRun({
      id: runId,
      createdCount: created,
      skippedSimilar,
      promptTokens,
      completionTokens,
      totalTokens: promptTokens + completionTokens,
      status: 'completed',
    });

    return NextResponse.json({
      ok: true,
      runId,
      ageWindow,
      created,
      skippedSimilar,
      need,
      model,
      provider,
      usage: {
        promptTokens,
        completionTokens,
        totalTokens: promptTokens + completionTokens,
      },
      samples: createdSamples,
      note: 'Drafts are saved with Status=draft and IsActive=0. Approve them to go live.',
    });
  } catch (error) {
    await finishGenerationRun({
      id: runId,
      createdCount: created,
      skippedSimilar,
      promptTokens,
      completionTokens,
      totalTokens: promptTokens + completionTokens,
      status: 'failed',
      errorMessage: error instanceof Error ? error.message : 'Generation failed',
    });
    return NextResponse.json(
      {
        error: error instanceof Error ? error.message : 'Generation failed',
        runId,
        created,
        skippedSimilar,
        usage: { promptTokens, completionTokens, totalTokens: promptTokens + completionTokens },
      },
      { status: 500 },
    );
  }
}
