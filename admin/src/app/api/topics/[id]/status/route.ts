import { NextRequest, NextResponse } from 'next/server';

import { setTopicStatus } from '@/lib/topics';
import { TOPIC_STATUSES, type TopicStatus } from '@/lib/worlds';

export const runtime = 'nodejs';

export async function POST(request: NextRequest, context: { params: Promise<{ id: string }> }) {
  try {
    const { id } = await context.params;
    const body = (await request.json()) as { status?: string };
    if (!body.status || !TOPIC_STATUSES.includes(body.status as TopicStatus)) {
      return NextResponse.json({ error: 'status must be draft, approved, or rejected' }, { status: 400 });
    }
    await setTopicStatus(id, body.status as TopicStatus);
    return NextResponse.json({ ok: true, id, status: body.status });
  } catch (error) {
    return NextResponse.json(
      { error: error instanceof Error ? error.message : 'Failed to update status' },
      { status: 500 },
    );
  }
}
