import { Feather } from '@expo/vector-icons';
import { useFocusEffect, useRouter } from 'expo-router';
import { useCallback, useState } from 'react';
import { Platform, Pressable, StyleSheet, Text, View } from 'react-native';

import { AgeLines } from '@/components/age-lines';
import { FadeIn } from '@/components/fade-in';
import { Button, TextButton } from '@/components/form';
import { Screen } from '@/components/screen';
import { EmptyState, ErrorState, LoadingState } from '@/components/status';
import {
  type DailySuggestion,
  type Interest,
  type Topic,
  type TopicActionType,
  useFamily,
} from '@/lib/family';
import { useTheme } from '@/lib/theme/provider';

const WORLD_LABELS: Record<string, string> = {
  'the-human-world': 'The Human World',
  'the-world-of-machines': 'The World of Machines',
  'the-world-of-stories-and-history': 'The World of Stories & History',
  'the-world-of-numbers': 'The World of Numbers',
  'the-world-around-us': 'The World Around Us',
  'the-human-society': 'The Human Society',
};

const WORLD_ORDER = Object.keys(WORLD_LABELS);

export default function TodayScreen() {
  const router = useRouter();
  const family = useFamily();
  const { colors, type } = useTheme();
  const dateLabel = new Date().toLocaleDateString(undefined, {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
  });
  const child = family.selected;

  const [suggestion, setSuggestion] = useState<DailySuggestion | null>(null);
  const [loading, setLoading] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);
  const [skipOpen, setSkipOpen] = useState(false);
  const [pickOpen, setPickOpen] = useState(false);
  const [interests, setInterests] = useState<Interest[]>([]);
  const [pickInterest, setPickInterest] = useState<string | null>(null);
  const [pickWorld, setPickWorld] = useState<string | null>(null);
  const [candidates, setCandidates] = useState<Topic[]>([]);
  const [candidatesLoading, setCandidatesLoading] = useState(false);
  const [candidatesProblem, setCandidatesProblem] = useState<string | null>(null);

  const resetPick = useCallback(() => {
    setPickOpen(false);
    setPickInterest(null);
    setPickWorld(null);
    setCandidates([]);
    setCandidatesProblem(null);
    setCandidatesLoading(false);
  }, []);

  const loadToday = useCallback(
    async (mode: 'load' | 'refresh' = 'load') => {
      if (!child) {
        setSuggestion(null);
        return;
      }
      if (mode === 'refresh') {
        setRefreshing(true);
      } else {
        setLoading(true);
      }
      setProblem(null);
      setSkipOpen(false);
      resetPick();
      try {
        setSuggestion(await family.today(child.id));
      } catch (error: unknown) {
        setProblem(error instanceof Error ? error.message : 'Something went wrong. Please try again.');
      } finally {
        setLoading(false);
        setRefreshing(false);
      }
    },
    [child, family, resetPick],
  );

  useFocusEffect(
    useCallback(() => {
      void loadToday('load');
    }, [loadToday]),
  );

  const sendAction = async (action: TopicActionType, showAnother: boolean) => {
    if (!child || !suggestion?.topic || busy) {
      return;
    }
    setBusy(true);
    setProblem(null);
    try {
      const next = await family.topicAction(child.id, {
        topicId: suggestion.topic.id,
        action,
        showAnother,
      });
      setSuggestion(next);
      setSkipOpen(false);
      resetPick();
    } catch (error: unknown) {
      setProblem(error instanceof Error ? error.message : 'Something went wrong. Please try again.');
    } finally {
      setBusy(false);
    }
  };

  const askAnother = async () => {
    if (!child || busy) {
      return;
    }
    setBusy(true);
    setProblem(null);
    try {
      const next = await family.anotherTopic(child.id);
      setSuggestion(next);
      setSkipOpen(false);
      resetPick();
    } catch (error: unknown) {
      setProblem(error instanceof Error ? error.message : 'Something went wrong. Please try again.');
    } finally {
      setBusy(false);
    }
  };

  const openCuriosityPicker = async () => {
    if (!child || busy) {
      return;
    }
    setPickOpen(true);
    setPickInterest(null);
    setPickWorld(null);
    setCandidates([]);
    setCandidatesProblem(null);
    try {
      const list = await family.interests(child.id);
      setInterests(list.filter((item) => item.isActive));
    } catch (error: unknown) {
      setInterests([]);
      setCandidatesProblem(error instanceof Error ? error.message : 'Could not load curiosities.');
    }
  };

  const loadCandidates = async (opts: { interest?: string; learningWorld?: string }) => {
    if (!child) {
      return;
    }
    setCandidatesLoading(true);
    setCandidatesProblem(null);
    setPickInterest(opts.interest ?? null);
    setPickWorld(opts.learningWorld ?? null);
    try {
      setCandidates(await family.todayCandidates(child.id, opts));
    } catch (error: unknown) {
      setCandidates([]);
      setCandidatesProblem(error instanceof Error ? error.message : 'Could not find matching questions.');
    } finally {
      setCandidatesLoading(false);
    }
  };

  const chooseTopic = async (topicId: string) => {
    if (!child || busy) {
      return;
    }
    setBusy(true);
    setProblem(null);
    try {
      const next = await family.chooseTodayTopic(child.id, topicId);
      setSuggestion(next);
      setSkipOpen(false);
      resetPick();
    } catch (error: unknown) {
      setProblem(error instanceof Error ? error.message : 'Could not set that question for today.');
    } finally {
      setBusy(false);
    }
  };

  const topic = suggestion?.topic ?? null;
  const worldLabel = topic ? (WORLD_LABELS[topic.learningWorld] ?? topic.learningWorld) : '';
  const activeInterests = interests;

  return (
    <Screen
      kicker={dateLabel}
      title="Today"
      notice={child ? <AgeLines child={child} /> : family.problem ?? undefined}
      refreshing={refreshing}
      onRefresh={child ? () => void loadToday('refresh') : undefined}
    >
      {!child ? (
        <EmptyState
          title="Add a child to begin"
          detail="Today’s question appears once someone is in your family."
        />
      ) : loading && !suggestion ? (
        <LoadingState
          title={`Finding a question for ${child.name}`}
          lines={[
            'Looking through their worlds…',
            'Choosing something worth sharing…',
            'Almost ready…',
          ]}
          detail="Pull down anytime to refresh."
        />
      ) : problem && !topic ? (
        <ErrorState message={problem} onRetry={() => void loadToday('load')} />
      ) : !child.ageWindow ? (
        <EmptyState
          title="Not quite yet"
          detail="Questions here run from the fourth birthday until the eighteenth."
        />
      ) : suggestion?.deferredToday ? (
        <FadeIn>
          <EmptyState
            title="Resting for today"
            detail="No rush and nothing missed. A fresh question waits tomorrow."
            action={
              <TextButton
                label={busy ? 'Finding another…' : 'Show another question'}
                icon="refresh-cw"
                onPress={() => void askAnother()}
              />
            }
          />
        </FadeIn>
      ) : suggestion?.exhausted || !topic ? (
        <EmptyState
          title={`Nothing ready for ${child.ageWindow} yet`}
          detail="Once topics for this age year are approved and seeded, one question will appear here each day."
        />
      ) : suggestion?.explored ? (
        <FadeIn>
          <View style={styles.block}>
            <Text style={type.label}>Explored today</Text>
            <Text style={type.quote}>{topic.title}</Text>
            <Text style={type.body}>
              A quiet mark for {child.name} — not a test, just something you wondered about together.
            </Text>
            <View style={[styles.accentRule, { backgroundColor: colors.accent }]} />
            <Button
              label="Reopen lesson"
              icon="book-open"
              disabled={busy}
              onPress={() => router.push(`/lessons/${topic.id}` as never)}
            />
            <TextButton label="Record a memory" icon="edit-3" onPress={() => router.push('/journal/new' as never)} />
            <TextButton
              label={busy ? 'Finding another…' : 'Show another question'}
              icon="shuffle"
              onPress={() => void askAnother()}
            />
            <TextButton label="Open journey" icon="map" onPress={() => router.push('/journey' as never)} />
          </View>
        </FadeIn>
      ) : (
        <FadeIn>
          <View style={styles.block}>
            <Text style={type.label}>
              {worldLabel} · {topic.subject}
            </Text>
            <Text style={type.quote}>{topic.title}</Text>
            <Text style={type.body}>{topic.summary}</Text>
            <View style={[styles.accentRule, { backgroundColor: colors.accent }]} />

            <Button
              label="Explore together"
              icon="book-open"
              disabled={busy}
              onPress={() => router.push(`/lessons/${topic.id}` as never)}
            />

            <TextButton
              label={skipOpen ? 'Keep this question' : 'Skip or try another'}
              icon={skipOpen ? 'chevron-up' : 'shuffle'}
              onPress={() => {
                setSkipOpen((open) => {
                  const next = !open;
                  if (!next) {
                    resetPick();
                  }
                  return next;
                });
              }}
            />

            {skipOpen ? (
              <FadeIn delay={40}>
                <View style={[styles.skipBox, { borderColor: colors.divider, backgroundColor: colors.field }]}>
                  <Text style={type.meta}>
                    Match {child.name} for today — pick a curiosity, or leave a quick note so future questions fit
                    better. This topic will not repeat for {child.name}.
                  </Text>

                  <SkipOption
                    label={`Choose from ${child.name}’s curiosities`}
                    disabled={busy}
                    emphasized
                    onPress={() => void openCuriosityPicker()}
                  />

                  {pickOpen ? (
                    <View style={styles.pickPanel}>
                      {activeInterests.length > 0 ? (
                        <>
                          <Text style={type.label}>Curiosities</Text>
                          <View style={styles.chipRow}>
                            {activeInterests.map((item) => {
                              const selected = pickInterest === item.name;
                              return (
                                <Pressable
                                  key={item.id}
                                  accessibilityRole="button"
                                  disabled={busy || candidatesLoading}
                                  onPress={() => void loadCandidates({ interest: item.name })}
                                  style={({ pressed }) => [
                                    styles.chip,
                                    {
                                      borderColor: selected ? colors.accent : colors.divider,
                                      backgroundColor: selected ? colors.accent : colors.background,
                                      opacity: pressed ? 0.8 : 1,
                                    },
                                  ]}
                                >
                                  <Text
                                    style={[
                                      type.meta,
                                      { color: selected ? colors.accentText : colors.text },
                                    ]}
                                  >
                                    {item.name}
                                  </Text>
                                </Pressable>
                              );
                            })}
                          </View>
                        </>
                      ) : (
                        <Text style={type.meta}>
                          No active curiosities yet — pick a world below, or add interests under Children.
                        </Text>
                      )}

                      <Text style={type.label}>Or a world</Text>
                      <View style={styles.chipRow}>
                        {WORLD_ORDER.map((slug) => {
                          const selected = pickWorld === slug;
                          const label = WORLD_LABELS[slug];
                          return (
                            <Pressable
                              key={slug}
                              accessibilityRole="button"
                              disabled={busy || candidatesLoading}
                              onPress={() => void loadCandidates({ learningWorld: slug })}
                              style={({ pressed }) => [
                                styles.chip,
                                {
                                  borderColor: selected ? colors.accent : colors.divider,
                                  backgroundColor: selected ? colors.accent : colors.background,
                                  opacity: pressed ? 0.8 : 1,
                                },
                              ]}
                            >
                              <Text
                                style={[type.meta, { color: selected ? colors.accentText : colors.text }]}
                              >
                                {label.replace(/^The /, '')}
                              </Text>
                            </Pressable>
                          );
                        })}
                      </View>

                      {candidatesLoading ? (
                        <Text style={type.meta}>Finding matching questions…</Text>
                      ) : null}
                      {candidatesProblem ? <Text style={type.meta}>{candidatesProblem}</Text> : null}
                      {!candidatesLoading && (pickInterest || pickWorld) && candidates.length === 0 ? (
                        <Text style={type.meta}>
                          Nothing unused matches that yet. Try another curiosity or world.
                        </Text>
                      ) : null}
                      {candidates.length > 0 ? (
                        <View style={styles.candidateList}>
                          <Text style={type.label}>Pick a question</Text>
                          {candidates.map((item) => (
                            <Pressable
                              key={item.id}
                              accessibilityRole="button"
                              disabled={busy}
                              onPress={() => void chooseTopic(item.id)}
                              style={({ pressed }) => [
                                styles.candidate,
                                {
                                  borderColor: colors.divider,
                                  backgroundColor: colors.background,
                                  opacity: busy ? 0.5 : pressed ? 0.75 : 1,
                                },
                              ]}
                            >
                              <View style={styles.candidateText}>
                                <Text style={type.body}>{item.title}</Text>
                                <Text style={type.meta}>
                                  {(WORLD_LABELS[item.learningWorld] ?? item.learningWorld).replace(/^The /, '')}
                                  {' · '}
                                  {item.subject}
                                </Text>
                              </View>
                              <Feather name="check" size={16} color={colors.accent} />
                            </Pressable>
                          ))}
                        </View>
                      ) : null}
                    </View>
                  ) : null}

                  <SkipOption
                    label={`Not really ${child.name}’s thing`}
                    disabled={busy}
                    onPress={() => void sendAction('not_interested', true)}
                  />
                  <SkipOption
                    label={`Too advanced for ${child.name} right now`}
                    disabled={busy}
                    onPress={() => void sendAction('too_advanced', true)}
                  />
                  <SkipOption
                    label={`Too easy for ${child.name} right now`}
                    disabled={busy}
                    onPress={() => void sendAction('too_easy', true)}
                  />
                  <SkipOption
                    label={`${child.name} already knows this`}
                    disabled={busy}
                    onPress={() => void sendAction('already_knows', true)}
                  />
                  <SkipOption label="Not today" disabled={busy} onPress={() => void sendAction('deferred', false)} />
                </View>
              </FadeIn>
            ) : null}

            {problem ? <Text style={type.meta}>{problem}</Text> : null}
          </View>
        </FadeIn>
      )}
    </Screen>
  );
}

function SkipOption({
  label,
  disabled,
  onPress,
  emphasized,
}: {
  label: string;
  disabled?: boolean;
  onPress: () => void;
  emphasized?: boolean;
}) {
  const { colors, type } = useTheme();
  return (
    <Pressable
      accessibilityRole="button"
      disabled={disabled}
      onPress={onPress}
      style={({ pressed }) => [
        styles.skipOption,
        {
          borderColor: emphasized ? colors.accent : colors.divider,
          backgroundColor: colors.background,
          opacity: disabled ? 0.5 : pressed ? 0.75 : 1,
        },
      ]}
    >
      <Text style={[emphasized ? type.emphasis : type.body, styles.skipOptionText]}>{label}</Text>
      <Feather name={emphasized ? 'list' : 'chevron-right'} size={16} color={colors.textMuted} />
    </Pressable>
  );
}

const styles = StyleSheet.create({
  block: {
    gap: 16,
  },
  accentRule: {
    width: 28,
    height: 3,
    borderRadius: 1,
    marginVertical: 2,
  },
  skipBox: {
    borderWidth: 1,
    borderRadius: 12,
    padding: 14,
    gap: 8,
  },
  skipOption: {
    minHeight: 44,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    borderWidth: 1,
    borderRadius: 10,
    paddingHorizontal: 14,
    paddingVertical: 10,
    gap: 10,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  skipOptionText: {
    flexShrink: 1,
  },
  pickPanel: {
    gap: 10,
    paddingVertical: 4,
  },
  chipRow: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    gap: 8,
  },
  chip: {
    borderWidth: 1,
    borderRadius: 999,
    paddingHorizontal: 12,
    paddingVertical: 7,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  candidateList: {
    gap: 8,
    marginTop: 4,
  },
  candidate: {
    minHeight: 52,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: 10,
    borderWidth: 1,
    borderRadius: 10,
    paddingHorizontal: 12,
    paddingVertical: 10,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  candidateText: {
    flex: 1,
    gap: 2,
  },
});
