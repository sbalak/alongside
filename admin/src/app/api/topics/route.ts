import { NextRequest, NextResponse } from 'next/server';

import { listTopics } from '@/lib/topics';

export const runtime = 'nodejs';

export async function GET(request: NextRequest) {
  try {
    const { searchParams } = request.nextUrl;
    const topics = await listTopics({
      ageWindow: searchParams.get('ageWindow') ?? undefined,
      status: searchParams.get('status') ?? undefined,
      learningWorld: searchParams.get('learningWorld') ?? undefined,
      q: searchParams.get('q') ?? undefined,
      limit: Number(searchParams.get('limit') ?? 200),
    });
    return NextResponse.json({ topics });
  } catch (error) {
    return NextResponse.json(
      { error: error instanceof Error ? error.message : 'Failed to list topics' },
      { status: 500 },
    );
  }
}
