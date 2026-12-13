import type { LessonContent } from '@/lib/family';

/**
 * Parent reading aloud to a child is slower than silent reading.
 * Calibrated against mock + typical Azure lessons (~6–14 shared minutes).
 */
const WORDS_PER_MINUTE = 115;
/** Back-and-forth on each conversation prompt (ask + listen + follow-up). */
const MINUTES_PER_QUESTION = 0.85;
/** Tiny activity: setup + one or two shared steps. */
const MINUTES_PER_ACTIVITY_STEP = 0.45;
const MAX_ACTIVITY_MINUTES = 3.5;
/** Floor / ceiling so the UI never shows absurd extremes. */
const MIN_MINUTES = 4;
const MAX_MINUTES = 18;

function wordCount(text: string): number {
  return text
    .trim()
    .split(/\s+/)
    .filter(Boolean).length;
}

function weightedWords(parts: { text: string; weight: number }[]): number {
  return parts.reduce((sum, part) => sum + wordCount(part.text ?? '') * part.weight, 0);
}

/**
 * Spoken / attended words for a shared session.
 * Full weight on what is said aloud; lighter weight on glanceable parent scaffolding.
 */
export function lessonSpokenWordCount(content: LessonContent): number {
  const parts: { text: string; weight: number }[] = [
    { text: content.opening_question, weight: 1 },
    { text: content.prediction_prompt, weight: 0.6 },
    { text: content.narration, weight: 1 },
    { text: content.everyday_connection, weight: 0.5 },
    { text: content.journal_prompt, weight: 0.35 },
    { text: content.activity.what_to_notice, weight: 0.4 },
  ];

  for (const section of content.sections ?? []) {
    parts.push(
      { text: section.heading, weight: 0.3 },
      { text: section.body, weight: 0.55 },
      ...section.bullets.map((b) => ({ text: b, weight: 0.4 })),
    );
  }

  for (const q of content.conversation_questions) {
    parts.push({ text: q.question, weight: 1 });
    // Parent-only scaffolding — skimmed, not spoken.
    parts.push({ text: q.parent_explanation ?? '', weight: 0.15 });
    for (const response of q.possible_child_responses) {
      parts.push({ text: response, weight: 0.1 });
    }
  }

  // Materials are labels, not narration.
  for (const step of content.activity.steps) {
    parts.push({ text: step, weight: 0.35 });
  }

  return Math.round(weightedWords(parts));
}

/**
 * Estimate shared session length from content volume — not a fixed “15 minutes”.
 * Combines read-aloud time with short buffers for talk and the tiny activity.
 */
export function estimateLessonMinutes(content: LessonContent): number {
  const words = lessonSpokenWordCount(content);
  const readMinutes = words / WORDS_PER_MINUTE;
  const talkMinutes = content.conversation_questions.length * MINUTES_PER_QUESTION;
  const activityMinutes = Math.min(
    MAX_ACTIVITY_MINUTES,
    content.activity.steps.length * MINUTES_PER_ACTIVITY_STEP,
  );
  const total = Math.round(readMinutes + talkMinutes + activityMinutes);
  return Math.max(MIN_MINUTES, Math.min(MAX_MINUTES, total));
}

export function formatLessonDuration(minutes: number): string {
  if (minutes <= 6) {
    return `About ${minutes} minutes · a short shared read`;
  }
  if (minutes <= 12) {
    return `About ${minutes} minutes together`;
  }
  return `About ${minutes} minutes · unhurried`;
}
