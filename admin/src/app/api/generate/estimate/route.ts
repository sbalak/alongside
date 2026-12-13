import { NextRequest, NextResponse } from 'next/server';

import { estimateTokens } from '@/lib/azure';
import { getStats } from '@/lib/topics';
import { TARGET_PER_AGE } from '@/lib/worlds';

export const runtime = 'nodejs';

export async function GET(request: NextRequest) {
  try {
    const ageWindow = request.nextUrl.searchParams.get('ageWindow') ?? '4-5';
    // "count" = how many NEW drafts to create this run (legacy "target" still accepted).
    const requested = Number(
      request.nextUrl.searchParams.get('count') ??
        request.nextUrl.searchParams.get('target') ??
        25,
    );
    const count = Math.min(Math.max(Number.isFinite(requested) ? requested : 25, 1), TARGET_PER_AGE);
    const stats = await getStats();
    const existing = stats.byAge[ageWindow] ?? 0;
    const remainingToCatalogue = Math.max(TARGET_PER_AGE - existing, 0);
    const willGenerate = Math.min(count, remainingToCatalogue);
    const estimate = estimateTokens({
      ageWindow,
      targetCount: willGenerate || count,
      existingTitleCount: stats.total,
    });
    return NextResponse.json({
      existingInWindow: existing,
      remainingToCatalogue,
      catalogueTarget: TARGET_PER_AGE,
      requestCount: count,
      willGenerate,
      // legacy fields for older UI
      remainingToTarget: willGenerate,
      target: count,
      estimate,
    });
  } catch (error) {
    return NextResponse.json(
      { error: error instanceof Error ? error.message : 'Failed to estimate' },
      { status: 500 },
    );
  }
}
