/**
 * Product naming — short mark for chrome; long line only where the full product needs saying.
 */
export const brand = {
  shortName: 'With Me',
  longName: 'The World with Me',
  tagline: 'A quiet place for shared questions and memories.',
  description:
    'The World with Me helps parents explore curiosity with their children through daily questions, shared lessons, and keepsake memories.',
} as const;

export function documentTitle(page?: string | null) {
  if (!page || page === brand.shortName || page === 'Welcome') {
    return brand.shortName;
  }
  return `${page} · ${brand.shortName}`;
}
