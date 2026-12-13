export type AiUsage = {
  promptTokens: number;
  completionTokens: number;
  totalTokens: number;
};

export type GeneratedTopicDraft = {
  learningWorld: string;
  subject: string;
  title: string;
  summary: string;
  whyReal: string;
  whatToNotice: string;
};

function required(name: string): string {
  const value = process.env[name]?.trim();
  if (!value) {
    throw new Error(`Missing ${name} in .env`);
  }
  return value;
}

export function aiConfig() {
  return {
    provider: process.env.AI_PROVIDER?.trim() || 'azure_openai',
    apiKey: required('AI_API_KEY'),
    model: required('AI_MODEL'),
    baseUrl: required('AI_BASE_URL').replace(/\/$/, ''),
  };
}

export function estimateTokens(params: {
  ageWindow: string;
  targetCount: number;
  existingTitleCount: number;
  batchSize?: number;
}) {
  const batchSize = params.batchSize ?? 30;
  const batches = Math.ceil(params.targetCount / batchSize);
  // Prompt carries instructions + a capped title list + world balance notes.
  const promptPerBatch = 1800 + Math.min(params.existingTitleCount, 400) * 12 + 400;
  const completionPerBatch = batchSize * 140;
  const promptTokens = batches * promptPerBatch;
  const completionTokens = batches * completionPerBatch;
  const totalTokens = promptTokens + completionTokens;
  const inputRate = Number(process.env.AI_ESTIMATE_INPUT_PER_M ?? 2.5);
  const outputRate = Number(process.env.AI_ESTIMATE_OUTPUT_PER_M ?? 10);
  const estimatedUsd =
    (promptTokens / 1_000_000) * inputRate + (completionTokens / 1_000_000) * outputRate;
  return {
    ageWindow: params.ageWindow,
    targetCount: params.targetCount,
    batchSize,
    batches,
    promptTokens,
    completionTokens,
    totalTokens,
    estimatedUsd: Number(estimatedUsd.toFixed(2)),
    model: process.env.AI_MODEL ?? '(set AI_MODEL)',
    provider: process.env.AI_PROVIDER ?? 'azure_openai',
    note: 'Estimate only — actual usage depends on how many similar drafts are skipped and retried.',
  };
}

function topicSystemPrompt(ageWindow: string): string {
  return `You write unique discovery topics for The World with Me (With Me), a parent–child curiosity catalogue.

Rules:
- Age window ${ageWindow}: topics must fit that year of life (birthday year band).
- Each topic is one real thing a parent and child can wonder about together.
- Spread across six learning worlds evenly when possible.
- Worlds (use these exact slugs): the-human-world, the-world-of-machines, the-world-of-stories-and-history, the-world-of-numbers, the-world-around-us, the-human-society.
- Titles are short curiosity questions (Why / How / What…).
- Summary ≤ 280 chars. whyReal and whatToNotice ≤ 400 chars each.
- No medical diagnosis, unsafe activities, or fantasy stated as fact.
- Do NOT repeat or paraphrase any title in the avoid list — same idea in different words counts as a duplicate.
- Return JSON only: { "topics": [ { "learningWorld", "subject", "title", "summary", "whyReal", "whatToNotice" } ] }`;
}

function extractUsage(raw: unknown): AiUsage {
  const usage = (raw as { usage?: Record<string, number> })?.usage ?? {};
  const promptTokens = Number(usage.input_tokens ?? usage.prompt_tokens ?? 0);
  const completionTokens = Number(usage.output_tokens ?? usage.completion_tokens ?? 0);
  return {
    promptTokens,
    completionTokens,
    totalTokens: Number(usage.total_tokens ?? promptTokens + completionTokens),
  };
}

function extractOutputText(raw: unknown): string {
  const parsed = raw as {
    status?: string;
    output?: Array<{ content?: Array<{ type?: string; text?: string }> }>;
    output_text?: string;
  };
  if (typeof parsed.output_text === 'string' && parsed.output_text.trim()) {
    return parsed.output_text;
  }
  const parts: string[] = [];
  for (const item of parsed.output ?? []) {
    for (const block of item.content ?? []) {
      if (block.type === 'output_text' && block.text) {
        parts.push(block.text);
      }
    }
  }
  const text = parts.join('\n').trim();
  if (!text) {
    throw new Error('Azure response had no output text');
  }
  return text;
}

export async function generateTopicBatch(params: {
  ageWindow: string;
  count: number;
  avoidTitles: string[];
  worldCounts: Record<string, number>;
}): Promise<{ topics: GeneratedTopicDraft[]; usage: AiUsage; model: string; provider: string }> {
  const { apiKey, model, baseUrl, provider } = aiConfig();
  const avoid = params.avoidTitles.slice(0, 350);
  const balance = Object.entries(params.worldCounts)
    .map(([world, count]) => `${world}: ${count}`)
    .join(', ');

  const userPrompt = `Create ${params.count} new unique topics for age window ${params.ageWindow}.

Current world counts in this window (prefer worlds with fewer): ${balance || 'none yet'}

Avoid these existing titles (do not rewrite them):
${avoid.map((title) => `- ${title}`).join('\n') || '(none)'}

Return JSON with a "topics" array of exactly ${params.count} items when possible.`;

  const payload = {
    model,
    instructions: topicSystemPrompt(params.ageWindow),
    input: userPrompt,
    max_output_tokens: 8000,
    text: { format: { type: 'json_object' } },
  };

  const response = await fetch(`${baseUrl}/responses`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'api-key': apiKey,
    },
    body: JSON.stringify(payload),
  });

  const rawText = await response.text();
  if (!response.ok) {
    throw new Error(`Azure OpenAI status ${response.status}: ${rawText.slice(0, 400)}`);
  }

  const envelope = JSON.parse(rawText) as unknown;
  const usage = extractUsage(envelope);
  const jsonText = extractOutputText(envelope);
  const parsed = JSON.parse(jsonText) as { topics?: GeneratedTopicDraft[] };
  const topics = Array.isArray(parsed.topics) ? parsed.topics : [];
  return { topics, usage, model, provider };
}
