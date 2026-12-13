/** Normalize a title for near-duplicate detection across the catalogue. */
export function normalizeTitle(title: string): string {
  return title
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s]/gu, ' ')
    .replace(/\b(why|what|how|do|does|did|is|are|the|a|an|our|we|to|of|in|on|for|with)\b/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();
}

function tokens(title: string): Set<string> {
  return new Set(
    normalizeTitle(title)
      .split(' ')
      .filter((part) => part.length >= 3),
  );
}

/** Jaccard similarity on significant title tokens. */
export function titleSimilarity(a: string, b: string): number {
  const left = tokens(a);
  const right = tokens(b);
  if (left.size === 0 || right.size === 0) {
    return 0;
  }
  let overlap = 0;
  for (const token of left) {
    if (right.has(token)) {
      overlap += 1;
    }
  }
  return overlap / (left.size + right.size - overlap);
}

export function isSimilarToExisting(title: string, existingTitles: string[], threshold = 0.72): boolean {
  const normalized = normalizeTitle(title);
  for (const other of existingTitles) {
    if (normalizeTitle(other) === normalized) {
      return true;
    }
    if (titleSimilarity(title, other) >= threshold) {
      return true;
    }
  }
  return false;
}

export function slugify(title: string, ageWindow: string): string {
  const base = title
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 140);
  return `${base}-${ageWindow}`;
}
