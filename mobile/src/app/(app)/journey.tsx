import { Feather } from '@expo/vector-icons';
import { useFocusEffect, useRouter } from 'expo-router';
import { useCallback, useMemo, useState } from 'react';
import { Platform, Pressable, Share, StyleSheet, Text, View } from 'react-native';

import { FadeIn } from '@/components/fade-in';
import { Button, TextButton } from '@/components/form';
import { Screen } from '@/components/screen';
import { EmptyState, ErrorState, LoadingState } from '@/components/status';
import { brand } from '@/lib/brand';
import { type JourneyData, useFamily } from '@/lib/family';
import { useTheme } from '@/lib/theme/provider';

const WORLD_LABELS: Record<string, string> = {
  'the-human-world': 'The Human World',
  'the-world-of-machines': 'The World of Machines',
  'the-world-of-stories-and-history': 'The World of Stories & History',
  'the-world-of-numbers': 'The World of Numbers',
  'the-world-around-us': 'The World Around Us',
  'the-human-society': 'The Human Society',
};

const WORLD_SHORT: Record<string, string> = {
  'the-human-world': 'Human',
  'the-world-of-machines': 'Machines',
  'the-world-of-stories-and-history': 'Stories',
  'the-world-of-numbers': 'Numbers',
  'the-world-around-us': 'Around us',
  'the-human-society': 'Society',
};

/** Compact two-line labels for the 3×2 stamp grid. */
const WORLD_STAMP_LABEL: Record<string, string> = {
  'the-human-world': 'Human\nworld',
  'the-world-of-machines': 'Machines',
  'the-world-of-stories-and-history': 'Stories &\nhistory',
  'the-world-of-numbers': 'Numbers',
  'the-world-around-us': 'Around\nus',
  'the-human-society': 'Society',
};

const WORLD_MARK: Record<string, string> = {
  'the-human-world': '●',
  'the-world-of-machines': '◆',
  'the-world-of-stories-and-history': '✦',
  'the-world-of-numbers': '■',
  'the-world-around-us': '▲',
  'the-human-society': '○',
};

type TimelineItem =
  | {
      kind: 'memory';
      key: string;
      sortAt: string;
      dateRaw: string;
      dateLabel: string;
      title: string;
      preview?: string;
      href: string;
    }
  | {
      kind: 'explored';
      key: string;
      sortAt: string;
      dateRaw: string;
      dateLabel: string;
      title: string;
      world: string;
      worldLabel: string;
      href: string;
    };

type MonthChapter = {
  key: string;
  heading: string;
  items: TimelineItem[];
};

function formatDay(isoDate: string): string {
  const d = new Date(`${isoDate}T12:00:00`);
  if (Number.isNaN(d.getTime())) {
    return isoDate;
  }
  return d.toLocaleDateString(undefined, { day: 'numeric', month: 'short' });
}

function monthKey(isoDate: string): string {
  const d = new Date(`${isoDate}T12:00:00`);
  if (Number.isNaN(d.getTime())) {
    return isoDate.slice(0, 7) || 'unknown';
  }
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`;
}

function monthHeading(key: string): string {
  const [y, m] = key.split('-').map(Number);
  if (!y || !m) {
    return key;
  }
  const d = new Date(y, m - 1, 1);
  return d.toLocaleDateString(undefined, { month: 'long', year: 'numeric' });
}

function buildTimeline(data: JourneyData): TimelineItem[] {
  const memories: TimelineItem[] = data.entries.map((entry) => ({
    kind: 'memory',
    key: `memory-${entry.id}`,
    sortAt: `${entry.sessionDate}T${entry.updatedAt || entry.createdAt}`,
    dateRaw: entry.sessionDate,
    dateLabel: formatDay(entry.sessionDate),
    title: entry.title || entry.topicTitle || 'Memory',
    preview: entry.interestingMoment || entry.parentReflection || entry.discovery || undefined,
    href: `/journal/${entry.id}`,
  }));

  const explored: TimelineItem[] = data.exploredTopics.map((item) => ({
    kind: 'explored',
    key: `explored-${item.topicId}-${item.localDate}`,
    sortAt: item.exploredAt || item.localDate,
    dateRaw: item.localDate,
    dateLabel: formatDay(item.localDate),
    title: item.title,
    world: item.learningWorld,
    worldLabel: WORLD_LABELS[item.learningWorld] ?? item.learningWorld,
    href: `/lessons/${item.topicId}`,
  }));

  return [...memories, ...explored].sort((a, b) => (a.sortAt < b.sortAt ? 1 : a.sortAt > b.sortAt ? -1 : 0));
}

function groupByMonth(items: TimelineItem[]): MonthChapter[] {
  const chapters: MonthChapter[] = [];
  const index = new Map<string, MonthChapter>();
  for (const item of items) {
    const key = monthKey(item.dateRaw);
    let chapter = index.get(key);
    if (!chapter) {
      chapter = { key, heading: monthHeading(key), items: [] };
      index.set(key, chapter);
      chapters.push(chapter);
    }
    chapter.items.push(item);
  }
  return chapters;
}

function keepsakeBlurb(items: TimelineItem[], childName: string): string | null {
  const now = new Date();
  const month = now.getMonth();
  const year = now.getFullYear();
  const inMonth = items.filter((item) => {
    const d = new Date(`${item.dateRaw}T12:00:00`);
    return !Number.isNaN(d.getTime()) && d.getMonth() === month && d.getFullYear() === year;
  });
  if (inMonth.length === 0) {
    return null;
  }

  const wondered = inMonth.filter((i) => i.kind === 'explored');
  const memories = inMonth.filter((i) => i.kind === 'memory');
  const monthName = now.toLocaleDateString(undefined, { month: 'long' });
  const titles = wondered.slice(0, 3).map((i) => `“${i.title}”`);

  const parts: string[] = [];
  if (wondered.length === 1) {
    parts.push(`This ${monthName}, you and ${childName} wondered about ${titles[0]}.`);
  } else if (wondered.length === 2) {
    parts.push(`This ${monthName}, you and ${childName} wondered about ${titles[0]} and ${titles[1]}.`);
  } else if (wondered.length >= 3) {
    parts.push(
      `This ${monthName}, you and ${childName} wondered about ${titles[0]}, ${titles[1]}, and ${titles[2]}${wondered.length > 3 ? ', among others' : ''}.`,
    );
  } else {
    parts.push(`This ${monthName}, you kept a quiet record with ${childName}.`);
  }

  if (memories.length === 1) {
    parts.push('One memory was written down to keep.');
  } else if (memories.length > 1) {
    parts.push(`${memories.length} memories were written down to keep.`);
  }

  return parts.join(' ');
}

function keepsakeShareText(childName: string, blurb: string, stampsFilled: number): string {
  return [
    `A keepsake from ${brand.shortName} — ${childName}`,
    '',
    blurb,
    '',
    stampsFilled > 0 ? `Worlds touched so far: ${stampsFilled} of 6.` : '',
    '',
    'Not a report card — just questions you shared.',
  ]
    .filter((line, i, arr) => !(line === '' && arr[i - 1] === ''))
    .join('\n')
    .trim();
}

export default function JourneyScreen() {
  const router = useRouter();
  const family = useFamily();
  const { colors, type } = useTheme();
  const child = family.selected;

  const [data, setData] = useState<JourneyData | null>(null);
  const [loading, setLoading] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);
  const [shareNotice, setShareNotice] = useState<string | null>(null);

  const load = useCallback(
    async (mode: 'load' | 'refresh' = 'load') => {
      if (!child) {
        setData(null);
        return;
      }
      if (mode === 'refresh') {
        setRefreshing(true);
      } else {
        setLoading(true);
      }
      setProblem(null);
      try {
        setData(await family.journey(child.id));
      } catch (error: unknown) {
        setProblem(error instanceof Error ? error.message : 'Could not load journey.');
      } finally {
        setLoading(false);
        setRefreshing(false);
      }
    },
    [child, family],
  );

  useFocusEffect(
    useCallback(() => {
      void load('load');
    }, [load]),
  );

  const timeline = useMemo(() => (data ? buildTimeline(data) : []), [data]);
  const chapters = useMemo(() => groupByMonth(timeline), [timeline]);
  const blurb = useMemo(
    () => (child && timeline.length ? keepsakeBlurb(timeline, child.name) : null),
    [child, timeline],
  );
  const worldStamps = useMemo(() => {
    const seen = new Set(timeline.filter((i) => i.kind === 'explored').map((i) => i.world));
    return Object.keys(WORLD_LABELS).map((slug) => ({
      slug,
      label: WORLD_LABELS[slug],
      short: WORLD_SHORT[slug] ?? slug,
      stampLabel: WORLD_STAMP_LABEL[slug] ?? WORLD_SHORT[slug] ?? slug,
      mark: WORLD_MARK[slug] ?? '·',
      filled: seen.has(slug),
    }));
  }, [timeline]);
  const stampsFilled = worldStamps.filter((s) => s.filled).length;

  const shareKeepsake = async () => {
    if (!child || !blurb) {
      return;
    }
    const message = keepsakeShareText(child.name, blurb, stampsFilled);
    try {
      if (Platform.OS === 'web' && typeof navigator !== 'undefined' && navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(message);
        setShareNotice('Keepsake note copied — paste it into a letter or notebook.');
        return;
      }
      await Share.share({ message, title: `${child.name}’s journey` });
      setShareNotice(null);
    } catch {
      setShareNotice('Could not share just now. You can still read the note above.');
    }
  };

  return (
    <Screen
      kicker="Keepsake"
      title="Journey"
      notice={child ? `A quiet record of questions shared with ${child.name}.` : undefined}
      refreshing={refreshing}
      onRefresh={child ? () => void load('refresh') : undefined}
    >
      {!child ? (
        <EmptyState
          title="Add a child to begin"
          detail="Their journey gathers explored questions and written memories."
        />
      ) : (
        <View style={styles.stack}>
          <TextButton
            label="Record a memory"
            icon="edit-3"
            onPress={() => router.push('/journal/new' as never)}
          />

          {loading && !data ? (
            <LoadingState
              title={`Opening ${child.name}’s journey`}
              lines={['Gathering keepsakes…', 'Laying out the ribbon…', 'Almost ready…']}
            />
          ) : problem ? (
            <ErrorState message={problem} onRetry={() => void load('load')} />
          ) : data ? (
            <FadeIn>
              <View style={[styles.dedication, { borderColor: colors.accent }]}>
                <Text style={type.bodyItalic}>
                  Not a score. Not a streak. Only the trail of wonder you walked with {child.name}.
                </Text>
              </View>

              {blurb ? (
                <View style={[styles.blurb, { borderColor: colors.divider, backgroundColor: colors.field }]}>
                  <Text style={type.label}>This month’s keepsake</Text>
                  <Text style={type.body}>{blurb}</Text>
                  <Button label="Copy keepsake note" icon="copy" onPress={() => void shareKeepsake()} />
                  {shareNotice ? (
                    <Text style={type.meta}>{shareNotice}</Text>
                  ) : null}
                </View>
              ) : (
                <View style={styles.section}>
                  <Text style={type.meta}>
                    When you explore a question or jot a memory, a short keepsake note for this month will appear here.
                  </Text>
                </View>
              )}

              <View style={styles.section}>
                <Text style={type.label}>Worlds touched</Text>
                <View style={styles.stampGrid}>
                  {worldStamps.map((stamp) => (
                    <View
                      key={stamp.slug}
                      style={styles.stamp}
                      accessibilityLabel={`${stamp.label}${stamp.filled ? ', touched' : ', not yet'}`}
                    >
                      <Text
                        style={[
                          styles.stampMark,
                          {
                            color: stamp.filled ? colors.text : colors.textMuted,
                            opacity: stamp.filled ? 1 : 0.32,
                          },
                        ]}
                      >
                        {stamp.mark}
                      </Text>
                      <Text
                        style={[
                          type.meta,
                          styles.stampLabel,
                          {
                            color: stamp.filled ? colors.text : colors.textMuted,
                            opacity: stamp.filled ? 1 : 0.45,
                          },
                        ]}
                        numberOfLines={2}
                      >
                        {stamp.stampLabel}
                      </Text>
                    </View>
                  ))}
                </View>
                <Text style={type.meta}>
                  {stampsFilled === 0
                    ? 'Marks fill gently as curiosity travels — never a race.'
                    : stampsFilled === 6
                      ? 'Every world has been touched at least once. The ribbon still grows.'
                      : `${stampsFilled} of 6 worlds touched — the rest wait without pressure.`}
                </Text>
              </View>

              <View style={styles.section}>
                <Text style={type.label}>The ribbon</Text>
                {chapters.length === 0 ? (
                  <EmptyState
                    title="The ribbon is waiting"
                    detail={`Explored questions and written memories will gather here as chapters in ${child.name}’s journey.`}
                  />
                ) : (
                  chapters.map((chapter, chapterIndex) => (
                    <FadeIn key={chapter.key} delay={chapterIndex * 50}>
                      <View style={styles.chapter}>
                        <Text style={[type.emphasis, styles.chapterHeading]}>{chapter.heading}</Text>
                        {chapter.items.map((item, index) => (
                          <Pressable
                            key={item.key}
                            onPress={() => router.push(item.href as never)}
                            style={[styles.timelineRow, { borderColor: colors.divider }]}
                          >
                            <View style={styles.rail}>
                              <View
                                style={[
                                  styles.railDot,
                                  {
                                    backgroundColor: item.kind === 'memory' ? colors.accent : colors.textMuted,
                                  },
                                ]}
                              />
                              {index < chapter.items.length - 1 ? (
                                <View style={[styles.railLine, { backgroundColor: colors.divider }]} />
                              ) : null}
                            </View>
                            <View style={styles.timelineBody}>
                              <Text style={type.meta}>
                                {item.dateLabel}
                                {item.kind === 'explored'
                                  ? ` · ${item.worldLabel} ${WORLD_MARK[item.world] ?? ''}`
                                  : ' · Kept memory'}
                              </Text>
                              <Text style={type.emphasis}>{item.title}</Text>
                              {item.kind === 'memory' && item.preview ? (
                                <Text style={type.meta} numberOfLines={2}>
                                  {item.preview}
                                </Text>
                              ) : null}
                            </View>
                            <Feather name="chevron-right" size={16} color={colors.textMuted} />
                          </Pressable>
                        ))}
                      </View>
                    </FadeIn>
                  ))
                )}
              </View>
            </FadeIn>
          ) : null}
        </View>
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  stack: {
    gap: 24,
  },
  section: {
    gap: 12,
  },
  dedication: {
    borderLeftWidth: 2,
    paddingLeft: 14,
    paddingVertical: 4,
  },
  blurb: {
    borderWidth: 1,
    borderRadius: 10,
    padding: 16,
    gap: 12,
  },
  stampGrid: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    columnGap: 8,
    rowGap: 14,
  },
  stamp: {
    width: '31%',
    flexGrow: 1,
    maxWidth: '33.33%',
    alignItems: 'center',
    gap: 4,
    paddingHorizontal: 2,
  },
  stampMark: {
    fontSize: 16,
    lineHeight: 22,
  },
  stampLabel: {
    textAlign: 'center',
    fontSize: 13,
    lineHeight: 17,
  },
  chapter: {
    gap: 4,
    marginBottom: 8,
  },
  chapterHeading: {
    marginBottom: 8,
    marginTop: 4,
  },
  timelineRow: {
    flexDirection: 'row',
    alignItems: 'flex-start',
    gap: 12,
    borderBottomWidth: StyleSheet.hairlineWidth,
    paddingBottom: 14,
    marginBottom: 2,
  },
  rail: {
    width: 12,
    alignItems: 'center',
    paddingTop: 6,
    minHeight: 48,
  },
  railDot: {
    width: 8,
    height: 8,
    borderRadius: 4,
  },
  railLine: {
    width: 1,
    flex: 1,
    marginTop: 4,
    minHeight: 24,
  },
  timelineBody: {
    flex: 1,
    gap: 4,
    paddingTop: 2,
  },
});
