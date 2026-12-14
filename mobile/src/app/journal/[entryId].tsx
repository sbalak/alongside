import { useLocalSearchParams, useRouter } from 'expo-router';
import { useCallback, useEffect, useState } from 'react';
import { StyleSheet, Text, View } from 'react-native';

import { Button, Field, TextButton } from '@/components/form';
import { RequireAuth } from '@/components/require-auth';
import { Screen } from '@/components/screen';
import { EmptyState, ErrorState, LoadingState } from '@/components/status';
import { type JournalEntry, useFamily } from '@/lib/family';
import { useTheme } from '@/lib/theme/provider';

export default function JournalEntryDetailScreen() {
  return (
    <RequireAuth>
      <JournalEntryDetailBody />
    </RequireAuth>
  );
}

function JournalEntryDetailBody() {
  const { entryId } = useLocalSearchParams<{ entryId: string }>();
  const router = useRouter();
  const family = useFamily();
  const { type } = useTheme();
  const child = family.selected;

  const [entry, setEntry] = useState<JournalEntry | null>(null);
  const [loading, setLoading] = useState(true);
  const [editing, setEditing] = useState(false);
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);

  const [sessionDate, setSessionDate] = useState('');
  const [title, setTitle] = useState('');
  const [childQuestions, setChildQuestions] = useState('');
  const [interestingMoment, setInterestingMoment] = useState('');
  const [discovery, setDiscovery] = useState('');
  const [parentReflection, setParentReflection] = useState('');
  const [nextQuestion, setNextQuestion] = useState('');

  const load = useCallback(async () => {
    if (!child || !entryId) return;
    setLoading(true);
    setProblem(null);
    try {
      const data = await family.journalEntry(child.id, entryId);
      setEntry(data);
      setSessionDate(data.sessionDate);
      setTitle(data.title);
      setChildQuestions(data.childQuestions);
      setInterestingMoment(data.interestingMoment);
      setDiscovery(data.discovery);
      setParentReflection(data.parentReflection);
      setNextQuestion(data.nextQuestion);
    } catch (error: unknown) {
      setProblem(error instanceof Error ? error.message : 'Could not open this memory.');
    } finally {
      setLoading(false);
    }
  }, [child, entryId, family]);

  useEffect(() => {
    let cancelled = false;
    void Promise.resolve().then(() => {
      if (!cancelled) {
        void load();
      }
    });
    return () => {
      cancelled = true;
    };
  }, [load]);

  const save = async () => {
    if (!child || !entryId || busy) return;
    setBusy(true);
    setProblem(null);
    try {
      const updated = await family.updateJournalEntry(child.id, entryId, {
        sessionDate,
        title,
        childQuestions,
        interestingMoment,
        discovery,
        parentReflection,
        nextQuestion,
      });
      setEntry(updated);
      setEditing(false);
    } catch (error: unknown) {
      setProblem(error instanceof Error ? error.message : 'Could not update this memory.');
    } finally {
      setBusy(false);
    }
  };

  const remove = async () => {
    if (!child || !entryId || busy) return;
    setBusy(true);
    try {
      await family.deleteJournalEntry(child.id, entryId);
      router.replace('/journey' as never);
    } catch (error: unknown) {
      setProblem(error instanceof Error ? error.message : 'Could not delete this memory.');
      setBusy(false);
    }
  };

  return (
    <Screen
      brandMark
      kicker={entry ? entry.sessionDate : 'Memory'}
      title={entry?.title || entry?.topicTitle || 'Memory'}
      notice={child?.name}
    >
      <TextButton label="Back to Journey" icon="arrow-left" onPress={() => router.back()} />

      {loading ? (
        <LoadingState
          title="Opening this memory"
          lines={['Finding what you wrote…', 'Almost ready…']}
        />
      ) : problem && !entry ? (
        <ErrorState message={problem} onRetry={() => void load()} />
      ) : !entry ? (
        <EmptyState title="Memory not found" detail="It may have been removed, or the link is out of date." />
      ) : entry && editing ? (
        <View style={styles.form}>
          <Field label="Date" value={sessionDate} onChangeText={setSessionDate} />
          <Field label="Title" value={title} onChangeText={setTitle} />
          <Field label="Questions they asked" value={childQuestions} onChangeText={setChildQuestions} multiline />
          <Field label="A moment to keep" value={interestingMoment} onChangeText={setInterestingMoment} multiline />
          <Field label="What we discovered" value={discovery} onChangeText={setDiscovery} multiline />
          <Field label="Your own note" value={parentReflection} onChangeText={setParentReflection} multiline />
          <Field label="Next question to follow" value={nextQuestion} onChangeText={setNextQuestion} />
          {problem ? <Text style={type.meta}>{problem}</Text> : null}
          <Button label={busy ? 'Saving…' : 'Save changes'} icon="check" disabled={busy} onPress={() => void save()} />
          <TextButton label="Cancel" onPress={() => setEditing(false)} />
        </View>
      ) : entry ? (
        <View style={styles.reader}>
          {entry.topicId ? (
            <TextButton
              label={`Open lesson: ${entry.topicTitle || 'Revisit topic'}`}
              icon="book-open"
              onPress={() => router.push(`/lessons/${entry.topicId}` as never)}
            />
          ) : null}
          {entry.childQuestions ? (
            <View style={styles.field}>
              <Text style={type.meta}>Questions they asked</Text>
              <Text style={type.body}>{entry.childQuestions}</Text>
            </View>
          ) : null}
          {entry.interestingMoment ? (
            <View style={styles.field}>
              <Text style={type.meta}>A moment to keep</Text>
              <Text style={type.body}>{entry.interestingMoment}</Text>
            </View>
          ) : null}
          {entry.discovery ? (
            <View style={styles.field}>
              <Text style={type.meta}>What we discovered</Text>
              <Text style={type.body}>{entry.discovery}</Text>
            </View>
          ) : null}
          {entry.parentReflection ? (
            <View style={styles.field}>
              <Text style={type.meta}>Your note</Text>
              <Text style={type.body}>{entry.parentReflection}</Text>
            </View>
          ) : null}
          {entry.nextQuestion ? (
            <View style={styles.field}>
              <Text style={type.meta}>Next question</Text>
              <Text style={type.body}>{entry.nextQuestion}</Text>
            </View>
          ) : null}

          <View style={styles.actions}>
            <TextButton label="Edit memory" icon="edit-2" onPress={() => setEditing(true)} />
            <TextButton label="Delete memory" icon="trash-2" onPress={() => void remove()} />
          </View>
        </View>
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: {
    gap: 16,
    paddingBottom: 16,
  },
  reader: {
    gap: 18,
  },
  field: {
    gap: 4,
  },
  actions: {
    flexDirection: 'row',
    gap: 20,
    paddingTop: 8,
  },
});
