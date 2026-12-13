import { NextResponse } from 'next/server';

import { listGenerationRuns } from '@/lib/topics';

export const runtime = 'nodejs';

export async function GET() {
  try {
    const runs = await listGenerationRuns(30);
    return NextResponse.json({ runs });
  } catch (error) {
    return NextResponse.json(
      { error: error instanceof Error ? error.message : 'Failed to list runs' },
      { status: 500 },
    );
  }
}
