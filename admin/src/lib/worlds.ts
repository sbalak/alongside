export const LEARNING_WORLDS = [
  'the-human-world',
  'the-world-of-machines',
  'the-world-of-stories-and-history',
  'the-world-of-numbers',
  'the-world-around-us',
  'the-human-society',
] as const;

export type LearningWorld = (typeof LEARNING_WORLDS)[number];

export const WORLD_LABELS: Record<LearningWorld, string> = {
  'the-human-world': 'The Human World',
  'the-world-of-machines': 'The World of Machines',
  'the-world-of-stories-and-history': 'Stories & History',
  'the-world-of-numbers': 'The World of Numbers',
  'the-world-around-us': 'The World Around Us',
  'the-human-society': 'The Human Society',
};

/** Age windows for completed years 3–10 → bands 3-4 … 10-11 (8 × 365 ≈ 2920). */
export const AGE_WINDOWS_3_TO_10 = [
  '3-4',
  '4-5',
  '5-6',
  '6-7',
  '7-8',
  '8-9',
  '9-10',
  '10-11',
] as const;

/** @deprecated Use AGE_WINDOWS_3_TO_10 */
export const AGE_WINDOWS_4_TO_10 = AGE_WINDOWS_3_TO_10;

export const ALL_AGE_WINDOWS = [
  '3-4',
  '4-5',
  '5-6',
  '6-7',
  '7-8',
  '8-9',
  '9-10',
  '10-11',
  '11-12',
  '12-13',
  '13-14',
  '14-15',
  '15-16',
  '16-17',
  '17-18',
] as const;

export const TOPIC_STATUSES = ['draft', 'approved', 'rejected'] as const;
export type TopicStatus = (typeof TOPIC_STATUSES)[number];

export const TARGET_PER_AGE = 365;
