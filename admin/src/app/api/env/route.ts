import { NextResponse } from 'next/server';

import { envBanner } from '@/lib/env';

export const runtime = 'nodejs';

export async function GET() {
  return NextResponse.json(envBanner());
}
