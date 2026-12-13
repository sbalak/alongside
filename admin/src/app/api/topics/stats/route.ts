import { NextResponse } from 'next/server';

import { getStats } from '@/lib/topics';
import { AGE_WINDOWS_3_TO_10, TARGET_PER_AGE } from '@/lib/worlds';

export const runtime = 'nodejs';

export async function GET() {
  try {
    const stats = await getStats();
    const coverage = AGE_WINDOWS_3_TO_10.map((age) => ({
      ageWindow: age,
      count: stats.byAge[age] ?? 0,
      target: TARGET_PER_AGE,
      remaining: Math.max(TARGET_PER_AGE - (stats.byAge[age] ?? 0), 0),
    }));
    return NextResponse.json({ stats, coverage, targetPerAge: TARGET_PER_AGE });
  } catch (error) {
    return NextResponse.json(
      { error: error instanceof Error ? error.message : 'Failed to load stats' },
      { status: 500 },
    );
  }
}
