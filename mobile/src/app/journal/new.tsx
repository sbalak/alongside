import { useLocalSearchParams, useRouter } from 'expo-router';
import { useState } from 'react';
import { StyleSheet, View } from 'react-native';

import { Button, Field, TextButton } from '@/components/form';
import { RequireAuth } from '@/components/require-auth';
import { Screen } from '@/components/screen';
import { EmptyState, ErrorState } from '@/components/status';
import { useFamily } from '@/lib/family';

export default function NewJournalEntryScreen() {
  return (
    <RequireAuth>
      <NewJournalEntryBody />
    </RequireAuth>
  );
}

function NewJournalEntryBody() {
  const { topicId, topicTitle } = useLocalSearchParams<{ topicId?: string; topicTitle?: string }>();
  const router = useRouter();
  const family = useFamily();
  const child = family.selected;

  const today = new Date().toISOString().slice(0, 10);
  const [sessionDate, setSessionDate] = useState(today);
  const [title, setTitle] = useState(topicTitle ? String(topicTitle) : '');
  const [childQuestions, setChildQuestions] = useState('');
  const [interestingMoment, setInterestingMoment] = useState('');
  const [discovery, setDiscovery] = useState('');
  const [parentReflection, setParentReflection] = useState('');
  const [nextQuestion, setNextQuestion] = useState('');
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);

  const save = async () => {
    if (!child || busy) return;
    setBusy(true);
    setProblem(null);
    try {
      await family.createJournalEntry(child.id, {
        topicId: topicId ? String(topicId) : undefined,
        sessionDate,
        title,
        childQuestions,
        interestingMoment,
        discovery,
        parentReflection,
        nextQuestion,
      });
      router.replace('/journey' as never);
    } catch (error: unknown) {
      setProblem(error instanceof Error ? error.message : 'Could not save this memory.');
    } finally {
      setBusy(false);
    }
  };

  return (
    <Screen
      brandMark
      kicker={child ? `Memory for ${child.name}` : 'Memory'}
      title="Record a memory"
      notice="Everything here is optional. Jot down only what you want to remember."
    >
      <TextButton label="Back" icon="arrow-left" onPress={() => router.back()} />

      {!child ? (
        <EmptyState
          title="Select a child first"
          detail="Memories belong to someone in your family."
        />
      ) : (
        <View style={styles.form}>
          <Field label="Date" value={sessionDate} onChangeText={setSessionDate} placeholder="YYYY-MM-DD" />
          <Field label="Title" value={title} onChangeText={setTitle} placeholder="What were you exploring?" />
          <Field
            label="Questions they asked"
            value={childQuestions}
            onChangeText={setChildQuestions}
            placeholder="Any curious questions they came up with"
            multiline
          />
          <Field
            label="A moment to keep"
            value={interestingMoment}
            onChangeText={setInterestingMoment}
            placeholder="Something they said, noticed, or did"
            multiline
          />
          <Field
            label="What we discovered"
            value={discovery}
            onChangeText={setDiscovery}
            placeholder="An idea or surprise from today"
            multiline
          />
          <Field
            label="Your own note"
            value={parentReflection}
            onChangeText={setParentReflection}
            placeholder="A quiet note for your future self"
            multiline
          />
          <Field
            label="Next question to follow"
            value={nextQuestion}
            onChangeText={setNextQuestion}
            placeholder="Something to revisit another day"
          />

          {problem ? <ErrorState message={problem} /> : null}
          <Button label={busy ? 'Saving…' : 'Save memory'} icon="check" disabled={busy} onPress={() => void save()} />
        </View>
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: {
    gap: 16,
    paddingBottom: 16,
  },
});
