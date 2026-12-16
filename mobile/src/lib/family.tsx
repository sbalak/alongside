import AsyncStorage from '@react-native-async-storage/async-storage';
import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';

import { api } from '@/lib/api/client';
import { useAuth } from '@/lib/auth';

export type Child = {
  id: string;
  name: string;
  dateOfBirth: string;
  gender: string | null;
  ageYears: number;
  ageWindow: string | null;
  isActive: boolean;
};

export type Interest = {
  id: string;
  name: string;
  isActive: boolean;
};

export type RhythmSlot = {
  position: number;
  slotType: 'learning_world' | 'child_interest';
  learningWorld: string | null;
  pinnedWeekday: number | null;
};

export type Topic = {
  id: string;
  slug: string;
  ageWindow: string;
  learningWorld: string;
  subject: string;
  title: string;
  summary: string;
  whyReal: string;
  whatToNotice: string;
};

export type DailySuggestion = {
  localDate: string;
  ageWindow: string | null;
  topic: Topic | null;
  explored: boolean;
  deferredToday: boolean;
  exhausted: boolean;
};

export type TopicActionType =
  | 'explored'
  | 'too_advanced'
  | 'too_easy'
  | 'already_knows'
  | 'deferred'
  | 'replaced'
  | 'not_interested'
  | 'response_engaged'
  | 'response_restless'
  | 'response_unmoved'
  | 'content_off';

export type LessonSection = {
  heading: string;
  body: string;
  bullets: string[];
};

export type LessonContent = {
  title: string;
  learning_world: string;
  subject: string;
  topic_summary: string;
  learning_intention: string;
  opening_question: string;
  prediction_prompt: string;
  narration: string;
  sections?: LessonSection[];
  conversation_questions: {
    question: string;
    possible_child_responses: string[];
    parent_explanation?: string;
  }[];
  everyday_connection: string;
  activity: {
    name: string;
    materials: string[];
    steps: string[];
    what_to_notice: string;
  };
  cross_world_connections: string[];
  journal_prompt: string;
  safety_guidance: string;
  what_next: string[];
  parent_guide: {
    say: string;
    ask: string;
    prepare: string;
    how_to_run: string;
  };
};

export type TopicLesson = {
  id: string;
  topicId: string;
  ageBand: string;
  locale: string;
  promptVersion: string;
  generatedAt: string;
  generationProvider: string;
  generationModel?: string;
  fromCache: boolean;
  stale: boolean;
  notice?: string;
  newerAvailable?: boolean;
  content: LessonContent;
  drawing?: {
    mediaType: string;
    dataBase64: string;
  };
};

export type JournalEntry = {
  id: string;
  childId: string;
  topicId?: string;
  topicTitle?: string;
  sessionDate: string;
  title: string;
  childQuestions: string;
  interestingMoment: string;
  discovery: string;
  activityNotes: string;
  whatSurprisedUs: string;
  parentReflection: string;
  nextQuestion: string;
  createdAt: string;
  updatedAt: string;
};

export type JournalInput = {
  topicId?: string;
  sessionDate?: string;
  title?: string;
  childQuestions?: string;
  interestingMoment?: string;
  discovery?: string;
  activityNotes?: string;
  whatSurprisedUs?: string;
  parentReflection?: string;
  nextQuestion?: string;
};

export type ExploredTopic = {
  topicId: string;
  title: string;
  learningWorld: string;
  subject: string;
  ageWindow: string;
  summary: string;
  localDate: string;
  exploredAt: string;
};

export type JourneyData = {
  entries: JournalEntry[];
  exploredTopics: ExploredTopic[];
};

type ChildInput = {
  name: string;
  dateOfBirth: string;
  gender: string;
};

const selectedKey = 'selectedChildId';

type FamilyValue = {
  status: 'idle' | 'loading' | 'ready' | 'error';
  children: Child[];
  selected: Child | null;
  problem: string | null;
  refresh: () => Promise<void>;
  select: (id: string) => void;
  createChild: (input: ChildInput) => Promise<Child>;
  updateChild: (id: string, input: Partial<ChildInput> & { isActive?: boolean }) => Promise<Child>;
  interests: (id: string) => Promise<Interest[]>;
  addInterest: (id: string, name: string) => Promise<void>;
  setInterestActive: (childId: string, interestId: string, isActive: boolean) => Promise<void>;
  rhythm: (id: string) => Promise<RhythmSlot[]>;
  saveRhythm: (id: string, slots: RhythmSlot[]) => Promise<RhythmSlot[]>;
  today: (childId: string) => Promise<DailySuggestion>;
  topicAction: (
    childId: string,
    body: {
      topicId: string;
      action: TopicActionType;
      reasonNote?: string;
      lessonId?: string;
      showAnother?: boolean;
    },
  ) => Promise<DailySuggestion>;
  anotherTopic: (childId: string) => Promise<DailySuggestion>;
  todayCandidates: (
    childId: string,
    opts?: { interest?: string; learningWorld?: string },
  ) => Promise<Topic[]>;
  chooseTodayTopic: (childId: string, topicId: string) => Promise<DailySuggestion>;
  lesson: (topicId: string, childId?: string, opts?: { current?: boolean }) => Promise<TopicLesson>;
  journey: (childId: string) => Promise<JourneyData>;
  journalEntry: (childId: string, entryId: string) => Promise<JournalEntry>;
  createJournalEntry: (childId: string, input: JournalInput) => Promise<JournalEntry>;
  updateJournalEntry: (childId: string, entryId: string, input: JournalInput) => Promise<JournalEntry>;
  deleteJournalEntry: (childId: string, entryId: string) => Promise<void>;
};

const FamilyContext = createContext<FamilyValue | null>(null);

export function FamilyProvider({ children }: { children: ReactNode }) {
  const auth = useAuth();
  const [status, setStatus] = useState<FamilyValue['status']>('idle');
  const [list, setList] = useState<Child[]>([]);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [problem, setProblem] = useState<string | null>(null);

  const refresh = useCallback(async () => {
    if (auth.status !== 'ready') {
      setList([]);
      setSelectedId(null);
      setStatus('idle');
      return;
    }
    setStatus((current) => (current === 'ready' ? current : 'loading'));
    try {
      const data = await api<{ children: Child[] }>('/children');
      const stored = await AsyncStorage.getItem(selectedKey);
      const next = data.children.some((child) => sameId(child.id, stored))
        ? stored
        : (data.children[0]?.id ?? null);
      setList(data.children);
      setSelectedId(next);
      if (next) {
        await AsyncStorage.setItem(selectedKey, next);
      } else {
        await AsyncStorage.removeItem(selectedKey);
      }
      setProblem(null);
      setStatus('ready');
    } catch (error) {
      setProblem(error instanceof Error ? error.message : 'Something went wrong. Please try again.');
      setStatus('error');
    }
  }, [auth.status]);

  useEffect(() => {
    let cancelled = false;
    void Promise.resolve().then(() => {
      if (!cancelled) {
        void refresh();
      }
    });
    return () => {
      cancelled = true;
    };
  }, [refresh]);

  const value = useMemo<FamilyValue>(() => {
    const selected = list.find((child) => sameId(child.id, selectedId)) ?? null;
    return {
      status,
      children: list,
      selected,
      problem,
      refresh,
      select(id) {
        if (!list.some((child) => sameId(child.id, id))) {
          return;
        }
        setSelectedId(id);
        AsyncStorage.setItem(selectedKey, id).catch(() => undefined);
      },
      async createChild(input) {
        const data = await api<{ child: Child }>('/children', { method: 'POST', body: input });
        await refresh();
        setSelectedId(data.child.id);
        await AsyncStorage.setItem(selectedKey, data.child.id);
        return data.child;
      },
      async updateChild(id, input) {
        const data = await api<{ child: Child }>(`/children/${id}`, { method: 'PATCH', body: input });
        await refresh();
        return data.child;
      },
      interests(id) {
        return api<{ interests: Interest[] }>(`/children/${id}/interests`).then((data) => data.interests);
      },
      async addInterest(id, name) {
        await api(`/children/${id}/interests`, { method: 'POST', body: { name } });
      },
      async setInterestActive(childId, interestId, isActive) {
        await api(`/children/${childId}/interests/${interestId}`, {
          method: 'PATCH',
          body: { isActive },
        });
      },
      rhythm(id) {
        return api<{ slots: RhythmSlot[] }>(`/children/${id}/rhythm`).then((data) => data.slots);
      },
      saveRhythm(id, slots) {
        return api<{ slots: RhythmSlot[] }>(`/children/${id}/rhythm`, {
          method: 'PUT',
          body: { slots },
        }).then((data) => data.slots);
      },
      today(childId) {
        return api<DailySuggestion>(`/children/${childId}/today`);
      },
      topicAction(childId, body) {
        return api<DailySuggestion>(`/children/${childId}/today/action`, {
          method: 'POST',
          body,
        });
      },
      anotherTopic(childId) {
        return api<DailySuggestion>(`/children/${childId}/today/another`, {
          method: 'POST',
        });
      },
      todayCandidates(childId, opts) {
        const params = new URLSearchParams();
        if (opts?.interest) {
          params.set('interest', opts.interest);
        }
        if (opts?.learningWorld) {
          params.set('learningWorld', opts.learningWorld);
        }
        const query = params.toString();
        return api<{ topics: Topic[] }>(
          `/children/${childId}/today/candidates${query ? `?${query}` : ''}`,
        ).then((data) => data.topics);
      },
      chooseTodayTopic(childId, topicId) {
        return api<DailySuggestion>(`/children/${childId}/today/choose`, {
          method: 'POST',
          body: { topicId },
        });
      },
      lesson(topicId, childId, opts) {
        const params = new URLSearchParams();
        if (childId) params.set('childId', childId);
        if (opts?.current) params.set('current', '1');
        const query = params.toString();
        return api<TopicLesson>(`/topics/${topicId}/lesson${query ? `?${query}` : ''}`);
      },
      journey(childId) {
        return api<JourneyData>(`/children/${childId}/journey`);
      },
      journalEntry(childId, entryId) {
        return api<JournalEntry>(`/children/${childId}/journal/${entryId}`);
      },
      createJournalEntry(childId, input) {
        return api<JournalEntry>(`/children/${childId}/journal`, {
          method: 'POST',
          body: input,
        });
      },
      updateJournalEntry(childId, entryId, input) {
        return api<JournalEntry>(`/children/${childId}/journal/${entryId}`, {
          method: 'PATCH',
          body: input,
        });
      },
      deleteJournalEntry(childId, entryId) {
        return api<{ deleted: boolean }>(`/children/${childId}/journal/${entryId}`, {
          method: 'DELETE',
        }).then(() => undefined);
      },
    };
  }, [status, list, selectedId, problem, refresh]);

  return <FamilyContext.Provider value={value}>{children}</FamilyContext.Provider>;
}

export function useFamily() {
  const value = useContext(FamilyContext);
  if (!value) {
    throw new Error('useFamily must be used inside FamilyProvider');
  }
  return value;
}

function sameId(left: string | null | undefined, right: string | null | undefined) {
  return Boolean(left && right && left.toLowerCase() === right.toLowerCase());
}

export function ageLine(child: Child) {
  return `${child.name} is ${describeAge(child.dateOfBirth)}.`;
}

export function questionsLine(child: Child) {
  if (child.ageWindow) {
    return `Questions for this year are ${child.ageWindow}.`;
  }
  return 'Questions here run from 4 until 18.';
}

function describeAge(dateOfBirth: string, today: Date = new Date()) {
  const { years, months, days } = agePartsOn(dateOfBirth, today);
  const parts = [plural(years, 'year'), plural(months, 'month'), plural(days, 'day')].filter(
    (part): part is string => part !== null,
  );
  if (parts.length === 0) {
    return '0 days';
  }
  if (parts.length === 1) {
    return parts[0];
  }
  return `${parts.slice(0, -1).join(', ')} and ${parts[parts.length - 1]}`;
}

function plural(count: number, unit: string) {
  if (count === 0) {
    return null;
  }
  return `${count} ${unit}${count === 1 ? '' : 's'}`;
}

// agePartsOn counts whole years and months since the birthday, then the leftover days.
// Day-of-month is clamped so a birthday on the 31st lands on the last day of short months.
function agePartsOn(dateOfBirth: string, today: Date) {
  const [birthYear, birthMonth, birthDay] = dateOfBirth.split('-').map(Number);
  const todayYear = today.getFullYear();
  const todayMonth = today.getMonth() + 1;
  const todayDay = today.getDate();

  let totalMonths = (todayYear - birthYear) * 12 + (todayMonth - birthMonth);
  if (todayDay < birthDay) {
    totalMonths -= 1;
  }

  const anchorIndex = birthMonth - 1 + totalMonths;
  const anchorYear = birthYear + Math.floor(anchorIndex / 12);
  const anchorMonth = ((anchorIndex % 12) + 12) % 12;
  const lastDayOfAnchorMonth = new Date(Date.UTC(anchorYear, anchorMonth + 1, 0)).getUTCDate();
  const anchor = Date.UTC(anchorYear, anchorMonth, Math.min(birthDay, lastDayOfAnchorMonth));
  const todayUtc = Date.UTC(todayYear, todayMonth - 1, todayDay);
  const days = Math.round((todayUtc - anchor) / 86_400_000);

  return {
    years: Math.floor(totalMonths / 12),
    months: totalMonths % 12,
    days,
  };
}
