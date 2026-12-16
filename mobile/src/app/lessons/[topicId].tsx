import { Feather } from '@expo/vector-icons';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Image, Pressable, StyleSheet, Text, View } from 'react-native';

import { Button, TextButton } from '@/components/form';
import { RequireAuth } from '@/components/require-auth';
import { Screen } from '@/components/screen';
import { ErrorState, LoadingState } from '@/components/status';
import { type TopicActionType, type TopicLesson, useFamily } from '@/lib/family';
import { estimateLessonMinutes, formatLessonDuration } from '@/lib/lesson-read-time';
import { useTheme } from '@/lib/theme/provider';

const LOADING_LINES = [
  'Gathering a calm reading guide…',
  'Sketching a quiet ink drawing…',
  'Choosing words you can say aloud…',
  'Shaping questions worth wondering…',
  'Almost ready — still writing quietly…',
];

const WORLD_LABELS: Record<string, string> = {
  'the-human-world': 'The Human World',
  'the-world-of-machines': 'The World of Machines',
  'the-world-of-stories-and-history': 'The World of Stories & History',
  'the-world-of-numbers': 'The World of Numbers',
  'the-world-around-us': 'The World Around Us',
  'the-human-society': 'The Human Society',
};

const PARENT_REFLECTIONS: { action: TopicActionType; label: string; hint: string }[] = [
  {
    action: 'response_engaged',
    label: 'Curious with me',
    hint: 'They stayed with the question and wondered aloud.',
  },
  {
    action: 'response_restless',
    label: 'A little restless',
    hint: 'Attention drifted, but we still shared a moment.',
  },
  {
    action: 'response_unmoved',
    label: 'Not drawn in',
    hint: 'This one did not catch them today — useful to know.',
  },
];

export default function LessonReaderScreen() {
  return (
    <RequireAuth>
      <LessonReaderBody />
    </RequireAuth>
  );
}

function LessonReaderBody() {
  const { topicId } = useLocalSearchParams<{ topicId: string }>();
  const router = useRouter();
  const family = useFamily();
  const { colors, type } = useTheme();
  const child = family.selected;

  const [lesson, setLesson] = useState<TopicLesson | null>(null);
  const [loading, setLoading] = useState(true);
  const [problem, setProblem] = useState<string | null>(null);
  const [guideOpen, setGuideOpen] = useState(false);
  const [readMore, setReadMore] = useState(false);
  const [preferCurrent, setPreferCurrent] = useState(false);
  const [noted, setNoted] = useState(false);
  const [noting, setNoting] = useState(false);
  const [marked, setMarked] = useState(false);
  const [marking, setMarking] = useState(false);
  const [awaitingReflection, setAwaitingReflection] = useState(false);
  const [savingReflection, setSavingReflection] = useState(false);
  const [pendingReflection, setPendingReflection] = useState<TopicActionType | null>(null);
  const [savedReflection, setSavedReflection] = useState<TopicActionType | null>(null);
  const [reflectionSaved, setReflectionSaved] = useState(false);

  const startedKey = useRef<string | null>(null);
  const requestKey = `${topicId ?? ''}:${child?.id ?? ''}:${preferCurrent ? '1' : '0'}`;

  const load = useCallback(async () => {
    if (!topicId) return;
    setLoading(true);
    setProblem(null);
    try {
      const data = await family.lesson(topicId, child?.id, preferCurrent ? { current: true } : undefined);
      setLesson(data);
    } catch (error: unknown) {
      setProblem(error instanceof Error ? error.message : 'We could not prepare this lesson right now.');
    } finally {
      setLoading(false);
    }
  }, [child, family, preferCurrent, topicId]);

  useEffect(() => {
    let cancelled = false;
    void Promise.resolve().then(() => {
      if (cancelled || startedKey.current === requestKey) {
        return;
      }
      startedKey.current = requestKey;
      void load().finally(() => {
        if (startedKey.current === requestKey) {
          startedKey.current = null;
        }
      });
    });
    return () => {
      cancelled = true;
    };
  }, [load, requestKey]);

  const markExplored = async () => {
    if (!child || !topicId || marking || marked) return;
    setMarking(true);
    setProblem(null);
    try {
      await family.topicAction(child.id, {
        topicId,
        action: 'explored',
        lessonId: lesson?.id,
        showAnother: false,
      });
      setMarked(true);
      setAwaitingReflection(true);
    } catch (error: unknown) {
      setProblem(error instanceof Error ? error.message : 'Could not save explored state.');
    } finally {
      setMarking(false);
    }
  };

  const noteOff = async () => {
    if (!child || !topicId || !lesson || noting || noted) return;
    setNoting(true);
    setProblem(null);
    try {
      await family.topicAction(child.id, {
        topicId,
        action: 'content_off',
        lessonId: lesson.id,
        showAnother: false,
      });
      setNoted(true);
    } catch (error: unknown) {
      setProblem(error instanceof Error ? error.message : 'Could not save that note.');
    } finally {
      setNoting(false);
    }
  };

  const saveReflection = async (action: TopicActionType) => {
    if (!child || !topicId || savingReflection || reflectionSaved) return;
    setPendingReflection(action);
    setSavingReflection(true);
    setProblem(null);
    try {
      await family.topicAction(child.id, {
        topicId,
        action,
        showAnother: false,
      });
      setSavedReflection(action);
      setReflectionSaved(true);
      setAwaitingReflection(false);
    } catch (error: unknown) {
      setPendingReflection(null);
      setProblem(error instanceof Error ? error.message : 'Could not save that reflection.');
    } finally {
      setSavingReflection(false);
    }
  };

  const reflectionLabel = (action: TopicActionType | null) =>
    PARENT_REFLECTIONS.find((item) => item.action === action)?.label ?? null;

  const openRecordMemory = () => {
    const title = lesson?.content.title ?? '';
    router.push({
      pathname: '/journal/new' as never,
      params: { topicId: topicId ?? '', topicTitle: title },
    } as never);
  };

  const c = lesson?.content;
  const worldLabel = c ? (WORLD_LABELS[c.learning_world] ?? c.learning_world) : 'Lesson';
  const durationNotice = useMemo(() => {
    if (!lesson?.content) {
      return undefined;
    }
    const minutes = estimateLessonMinutes(lesson.content);
    const base = `Age ${lesson.ageBand} · ${formatLessonDuration(minutes)}`;
    return lesson.notice ? `${base} · ${lesson.notice}` : base;
  }, [lesson]);

  return (
    <Screen
      brandMark
      kicker={c ? `${worldLabel} · ${c.subject}` : 'Lesson'}
      title={c?.title ?? 'Preparing lesson'}
      notice={durationNotice}
    >
      <TextButton label="Back" icon="arrow-left" onPress={() => router.back()} />

      {loading ? (
        <LoadingState
          title="Writing your lesson"
          lines={LOADING_LINES}
          detail="Fresh guides take a short while to generate. Cached ones open straight away."
          accessibilityLabel="Generating lesson"
        />
      ) : problem && !c ? (
        <ErrorState message={problem} onRetry={() => void load()} primary />
      ) : c ? (
        <View style={styles.reader}>
          {lesson?.drawing?.dataBase64 ? (
            <Image
              accessible
              accessibilityLabel="Ink drawing for this topic"
              source={{ uri: `data:${lesson.drawing.mediaType || 'image/png'};base64,${lesson.drawing.dataBase64}` }}
              style={styles.drawing}
              resizeMode="contain"
            />
          ) : null}
          {lesson?.newerAvailable ? (
            <TextButton
              label="A newer version is ready"
              icon="refresh-cw"
              onPress={() => setPreferCurrent(true)}
            />
          ) : null}

          <View style={[styles.callout, { borderColor: colors.divider, backgroundColor: colors.field }]}>
            <Text style={type.label}>Start by asking aloud</Text>
            <Text style={[type.quote, styles.openingQuote]}>{c.opening_question}</Text>
            <Text style={[type.bodyItalic, { color: colors.textMuted }]}>{c.prediction_prompt}</Text>
          </View>

          <View style={[styles.callout, { borderColor: colors.divider, backgroundColor: colors.field }]}>
            <Text style={type.label}>Tiny activity · {c.activity.name}</Text>
            {c.activity.materials.length > 0 ? (
              <Text style={type.meta}>Materials: {c.activity.materials.join(', ')}</Text>
            ) : null}
            {c.activity.steps.map((step, idx) => (
              <Text key={idx} style={type.body}>
                {idx + 1}. {step}
              </Text>
            ))}
            <Text style={[type.bodyItalic, { color: colors.textMuted }]}>
              What to notice: {c.activity.what_to_notice}
            </Text>
          </View>

          <TextButton
            label={readMore ? 'Show less' : 'Read more'}
            icon={readMore ? 'chevron-up' : 'chevron-down'}
            onPress={() => setReadMore((open) => !open)}
          />

          {readMore ? (
            <View style={styles.reader}>
          <Text style={[type.bodyItalic, { color: colors.textMuted }]}>{c.learning_intention}</Text>

          <View style={styles.section}>
            <Text style={type.label}>Read aloud together</Text>
            <View style={styles.narration}>
              {c.narration
                .split(/\n\n+/)
                .filter(Boolean)
                .map((para, idx) => (
                  <Text key={idx} style={type.body}>
                    {para}
                  </Text>
                ))}
            </View>
          </View>

          {c.sections && c.sections.length > 0 ? (
            <View style={styles.section}>
              <Text style={type.label}>Explain at a glance</Text>
              {c.sections.map((section, idx) => (
                <View
                  key={`${section.heading}-${idx}`}
                  style={[styles.glance, { borderColor: colors.divider }]}
                >
                  <Text style={type.emphasis}>{section.heading}</Text>
                  <Text style={type.body}>{section.body}</Text>
                  {section.bullets.map((bullet, bulletIdx) => (
                    <Text key={bulletIdx} style={[type.body, { color: colors.textMuted }]}>
                      · {bullet}
                    </Text>
                  ))}
                </View>
              ))}
            </View>
          ) : null}

          <View style={[styles.divider, { backgroundColor: colors.divider }]} />

          <View style={styles.section}>
            <Text style={type.label}>Conversation</Text>
            {c.conversation_questions.map((q, idx) => (
              <View key={idx} style={styles.questionItem}>
                <Text style={type.emphasis}>
                  {idx + 1}. {q.question}
                </Text>
                {q.parent_explanation ? <Text style={type.meta}>{q.parent_explanation}</Text> : null}
              </View>
            ))}
          </View>

          <View style={[styles.divider, { backgroundColor: colors.divider }]} />

          <View style={styles.section}>
            <Text style={type.label}>Everyday connection</Text>
            <Text style={type.body}>{c.everyday_connection}</Text>
          </View>

          <View style={styles.section}>
            <Text style={type.label}>For your notebook</Text>
            <Text style={type.bodyItalic}>{c.journal_prompt}</Text>
          </View>

          {c.cross_world_connections.length > 0 ? (
            <View style={styles.section}>
              <Text style={type.label}>Across other worlds</Text>
              {c.cross_world_connections.map((item, idx) => (
                <Text key={idx} style={type.body}>
                  {item}
                </Text>
              ))}
            </View>
          ) : null}

          <View style={styles.section}>
            <Text style={type.label}>Safety</Text>
            <Text style={type.meta}>{c.safety_guidance}</Text>
          </View>

          {c.what_next.length > 0 ? (
            <View style={styles.section}>
              <Text style={type.label}>Where this can lead</Text>
              {c.what_next.map((item, idx) => (
                <Text key={idx} style={type.body}>
                  {item}
                </Text>
              ))}
            </View>
          ) : null}

          <Pressable
            onPress={() => setGuideOpen((v) => !v)}
            style={[styles.guideToggle, { borderColor: colors.divider }]}
          >
            <Text style={[type.label, { color: colors.text }]}>Parent guide</Text>
            <Feather name={guideOpen ? 'chevron-up' : 'chevron-down'} size={16} color={colors.textMuted} />
          </Pressable>

          {guideOpen ? (
            <View style={[styles.callout, { borderColor: colors.divider, backgroundColor: colors.field }]}>
              <Text style={type.body}>
                <Text style={type.emphasis}>Prepare: </Text>
                {c.parent_guide.prepare}
              </Text>
              <Text style={type.body}>
                <Text style={type.emphasis}>Say: </Text>
                {c.parent_guide.say}
              </Text>
              <Text style={type.body}>
                <Text style={type.emphasis}>Ask: </Text>
                {c.parent_guide.ask}
              </Text>
              <Text style={type.body}>
                <Text style={type.emphasis}>How to run: </Text>
                {c.parent_guide.how_to_run}
              </Text>
            </View>
          ) : null}
            </View>
          ) : null}

          <View style={[styles.divider, { backgroundColor: colors.divider }]} />

          <View style={styles.actions}>
            {!marked ? (
              <>
                {child ? (
                  <Button
                    label={marking ? 'Saving…' : 'Mark as explored'}
                    icon="check"
                    disabled={marking}
                    onPress={() => void markExplored()}
                  />
                ) : null}
                <TextButton label="Record a memory" icon="edit-3" onPress={openRecordMemory} />
                {noted ? (
                  <Text style={type.meta} accessibilityLiveRegion="polite">
                    Noted
                  </Text>
                ) : child ? (
                  <TextButton
                    label={noting ? 'Saving…' : 'Not quite right'}
                    disabled={noting}
                    onPress={() => void noteOff()}
                  />
                ) : null}
              </>
            ) : awaitingReflection ? (
              <View
                style={[styles.donePanel, { borderColor: colors.divider, backgroundColor: colors.field }]}
                accessibilityRole="summary"
              >
                <Text style={type.label}>How did it feel?</Text>
                <Text style={type.body}>
                  One quiet note helps Tomorrow’s questions — not a score, just how {child?.name ?? 'they'} met this
                  one.
                </Text>
                {problem ? (
                  <Text style={[type.meta, { color: colors.text }]} accessibilityLiveRegion="polite">
                    {problem}
                  </Text>
                ) : null}
                {PARENT_REFLECTIONS.map((item) => {
                  const selected = pendingReflection === item.action;
                  const dimOthers = savingReflection && !selected;
                  return (
                    <Pressable
                      key={item.action}
                      accessibilityRole="button"
                      accessibilityState={{ disabled: savingReflection, selected }}
                      disabled={savingReflection}
                      onPress={() => void saveReflection(item.action)}
                      style={({ pressed }) => [
                        styles.reflectionOption,
                        {
                          borderColor: selected ? colors.text : colors.divider,
                          backgroundColor: selected ? colors.background : 'transparent',
                          opacity: dimOthers ? 0.45 : pressed && !savingReflection ? 0.85 : 1,
                        },
                      ]}
                    >
                      <Text style={type.emphasis}>
                        {selected && savingReflection ? `Saving “${item.label}”…` : item.label}
                      </Text>
                      <Text style={type.meta}>{item.hint}</Text>
                    </Pressable>
                  );
                })}
                <TextButton
                  label="Skip for now"
                  icon="arrow-right"
                  disabled={savingReflection}
                  onPress={() => {
                    setAwaitingReflection(false);
                    setReflectionSaved(true);
                    setSavedReflection(null);
                  }}
                />
              </View>
            ) : (
              <View
                style={[styles.donePanel, { borderColor: colors.divider, backgroundColor: colors.field }]}
                accessibilityRole="summary"
              >
                <Text style={type.label}>Saved to their journey</Text>
                <Text style={type.body}>
                  {child
                    ? `This exploration is kept with ${child.name}. You can reopen it anytime from Journey.`
                    : 'This exploration is kept with their journey. You can reopen it anytime.'}
                </Text>
                {reflectionSaved && savedReflection ? (
                  <Text style={type.meta} accessibilityLiveRegion="polite">
                    Noted as “{reflectionLabel(savedReflection)}” — that helps shape what comes next.
                  </Text>
                ) : reflectionSaved ? (
                  <Text style={type.meta}>Skipped for now — you can keep exploring.</Text>
                ) : null}
                <Button
                  label="Back to Today"
                  icon="arrow-left"
                  onPress={() => router.replace('/today' as never)}
                />
                <TextButton label="Record a memory" icon="edit-3" onPress={openRecordMemory} />
              </View>
            )}
          </View>
        </View>
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  reader: {
    gap: 28,
  },
  drawing: {
    width: '100%',
    aspectRatio: 1,
    borderRadius: 10,
    backgroundColor: '#F4F1EA',
  },
  callout: {
    borderWidth: 1,
    borderRadius: 10,
    padding: 18,
    gap: 12,
  },
  glance: {
    borderLeftWidth: 2,
    paddingLeft: 14,
    gap: 6,
    marginTop: 4,
  },
  section: {
    gap: 12,
  },
  narration: {
    gap: 14,
  },
  openingQuote: {
    marginTop: 2,
  },
  questionItem: {
    gap: 6,
    marginBottom: 10,
  },
  divider: {
    height: StyleSheet.hairlineWidth,
    opacity: 0.9,
  },
  guideToggle: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    borderWidth: 1,
    borderRadius: 10,
    paddingVertical: 14,
    paddingHorizontal: 16,
  },
  actions: {
    gap: 14,
    paddingBottom: 12,
  },
  donePanel: {
    borderWidth: 1,
    borderRadius: 10,
    padding: 18,
    gap: 12,
  },
  reflectionOption: {
    borderWidth: 1,
    borderRadius: 10,
    paddingVertical: 12,
    paddingHorizontal: 14,
    gap: 4,
  },
});
