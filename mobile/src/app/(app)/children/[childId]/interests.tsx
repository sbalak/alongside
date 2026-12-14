import { Feather } from '@expo/vector-icons';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useCallback, useEffect, useMemo, useState } from 'react';
import { Platform, Pressable, StyleSheet, Text, TextInput, View } from 'react-native';

import { Button, type IconName } from '@/components/form';
import { Screen } from '@/components/screen';
import { EmptyState, ErrorState, LoadingState } from '@/components/status';
import { type Interest, useFamily } from '@/lib/family';
import { useTheme } from '@/lib/theme/provider';

type Spark = {
  name: string;
  icon: IconName;
  world: string;
};

const WORLD_ORDER = [
  'the-human-world',
  'the-world-of-machines',
  'the-world-of-stories-and-history',
  'the-world-of-numbers',
  'the-world-around-us',
  'the-human-society',
  'custom',
] as const;

const WORLD_META: Record<string, { label: string; icon: IconName }> = {
  'the-human-world': { label: 'The Human World', icon: 'heart' },
  'the-world-of-machines': { label: 'The World of Machines', icon: 'cpu' },
  'the-world-of-stories-and-history': { label: 'Stories & History', icon: 'book-open' },
  'the-world-of-numbers': { label: 'The World of Numbers', icon: 'grid' },
  'the-world-around-us': { label: 'The World Around Us', icon: 'sun' },
  'the-human-society': { label: 'The Human Society', icon: 'users' },
  custom: { label: 'Your own', icon: 'bookmark' },
};

// Curated curiosities spanning the six learning worlds.
const SPARKS: Spark[] = [
  { name: 'Human body', icon: 'heart', world: 'the-human-world' },
  { name: 'Movement & sports', icon: 'activity', world: 'the-human-world' },
  { name: 'Cooking', icon: 'coffee', world: 'the-human-world' },
  { name: 'Trains & vehicles', icon: 'truck', world: 'the-world-of-machines' },
  { name: 'Inventions', icon: 'cpu', world: 'the-world-of-machines' },
  { name: 'Robots & code', icon: 'terminal', world: 'the-world-of-machines' },
  { name: 'Stories & myths', icon: 'book-open', world: 'the-world-of-stories-and-history' },
  { name: 'History', icon: 'clock', world: 'the-world-of-stories-and-history' },
  { name: 'Drawing & craft', icon: 'edit-3', world: 'the-world-of-stories-and-history' },
  { name: 'Music & sound', icon: 'music', world: 'the-world-of-stories-and-history' },
  { name: 'Puzzles & numbers', icon: 'grid', world: 'the-world-of-numbers' },
  { name: 'Space & stars', icon: 'star', world: 'the-world-around-us' },
  { name: 'Animals', icon: 'feather', world: 'the-world-around-us' },
  { name: 'Dinosaurs', icon: 'compass', world: 'the-world-around-us' },
  { name: 'Weather & sky', icon: 'cloud', world: 'the-world-around-us' },
  { name: 'Oceans', icon: 'droplet', world: 'the-world-around-us' },
  { name: 'Plants & gardens', icon: 'sun', world: 'the-world-around-us' },
  { name: 'Maps & places', icon: 'map', world: 'the-human-society' },
];

function normalize(name: string) {
  return name.trim().toLowerCase();
}

export default function InterestsScreen() {
  const { childId } = useLocalSearchParams<{ childId: string }>();
  const family = useFamily();
  const router = useRouter();
  const { colors, mode, type } = useTheme();
  const child = family.children.find((item) => item.id.toLowerCase() === String(childId).toLowerCase());

  const [interests, setInterests] = useState<Interest[]>([]);
  const [loading, setLoading] = useState(true);
  const [query, setQuery] = useState('');
  const [busyKey, setBusyKey] = useState<string | null>(null);
  const [problem, setProblem] = useState<string | null>(null);
  const [focused, setFocused] = useState(false);
  const [openWorld, setOpenWorld] = useState<string | null>(WORLD_ORDER[0]);

  const load = useCallback(async (mode: 'load' | 'refresh' = 'load') => {
    if (!childId) {
      return;
    }
    if (mode === 'load') {
      setLoading(true);
    }
    setProblem(null);
    try {
      setInterests(await family.interests(childId));
    } catch (error: unknown) {
      setProblem(error instanceof Error ? error.message : 'Something went wrong. Please try again.');
    } finally {
      if (mode === 'load') {
        setLoading(false);
      }
    }
  }, [childId, family]);

  useEffect(() => {
    let cancelled = false;
    void Promise.resolve().then(() => {
      if (!cancelled) {
        void load('load');
      }
    });
    return () => {
      cancelled = true;
    };
  }, [load]);

  const byNormalized = useMemo(() => {
    const map = new Map<string, Interest>();
    for (const item of interests) {
      map.set(normalize(item.name), item);
    }
    return map;
  }, [interests]);

  const activeInterests = useMemo(() => interests.filter((item) => item.isActive), [interests]);
  const setAsideInterests = useMemo(() => interests.filter((item) => !item.isActive), [interests]);

  const curatedKeys = useMemo(() => new Set(SPARKS.map((spark) => normalize(spark.name))), []);

  const allSparks = useMemo<Spark[]>(() => {
    const list = [...SPARKS];
    const seen = new Set(curatedKeys);

    for (const item of interests) {
      const key = normalize(item.name);
      if (!seen.has(key)) {
        seen.add(key);
        list.push({ name: item.name, icon: 'bookmark', world: 'custom' });
      }
    }
    return list;
  }, [curatedKeys, interests]);

  const filteredSparks = useMemo(() => {
    const q = normalize(query);
    if (!q) {
      return allSparks;
    }
    return allSparks.filter((item) => normalize(item.name).includes(q));
  }, [allSparks, query]);

  const worldSections = useMemo(() => {
    return WORLD_ORDER.map((world) => {
      const sparks = filteredSparks.filter((spark) => spark.world === world);
      const selectedCount = sparks.filter((spark) => byNormalized.get(normalize(spark.name))?.isActive).length;
      return { world, sparks, selectedCount };
    }).filter((section) => section.sparks.length > 0);
  }, [byNormalized, filteredSparks]);

  const isFiltering = normalize(query).length > 0;
  const trimmedQuery = query.trim();
  const exactMatchExists = trimmedQuery.length > 0 && byNormalized.get(normalize(trimmedQuery))?.isActive === true;

  const toggleInterest = useCallback(
    async (name: string) => {
      if (!childId) {
        return;
      }
      const key = normalize(name);
      if (busyKey === key) {
        return;
      }
      setBusyKey(key);
      setProblem(null);
      try {
        const existing = byNormalized.get(key);
        if (existing?.isActive) {
          await family.setInterestActive(childId, existing.id, false);
        } else {
          await family.addInterest(childId, name);
        }
        await load('refresh');
      } catch (error: unknown) {
        setProblem(error instanceof Error ? error.message : 'Something went wrong. Please try again.');
      } finally {
        setBusyKey(null);
      }
    },
    [busyKey, byNormalized, childId, family, load],
  );

  const addCustom = useCallback(async () => {
    if (!childId) {
      return;
    }
    const trimmed = query.trim();
    if (!trimmed) {
      return;
    }
    const key = normalize(trimmed);
    setBusyKey(key);
    setProblem(null);
    try {
      await family.addInterest(childId, trimmed);
      setQuery('');
      setOpenWorld('custom');
      await load('refresh');
    } catch (error: unknown) {
      setProblem(error instanceof Error ? error.message : 'Something went wrong. Please try again.');
    } finally {
      setBusyKey(null);
    }
  }, [childId, family, load, query]);

  const toggleWorld = (world: string) => {
    setOpenWorld((current) => (current === world ? null : world));
  };

  if (!child || !childId) {
    return (
      <Screen title="Interests">
        <EmptyState
          title="Child not found"
          detail="That child is not in this family."
        />
      </Screen>
    );
  }

  if (loading && interests.length === 0 && !problem) {
    return (
      <Screen kicker={child.name} title="Interests">
        <LoadingState
          title={`Gathering ${child.name}’s curiosities`}
          lines={['Looking through their worlds…', 'Almost ready…']}
        />
      </Screen>
    );
  }

  if (problem && interests.length === 0) {
    return (
      <Screen kicker={child.name} title="Interests">
        <ErrorState message={problem} onRetry={() => void load('load')} primary />
      </Screen>
    );
  }

  return (
    <Screen kicker={child.name} title="Interests" notice="Tap any curiosity to pick it, or type your own.">
      <Text style={type.body}>
        Choose what {child.name} is curious about right now. Suggestions can lean toward these, and you can change
        them anytime.
      </Text>

      {/* Filter & custom interest first so parents never have to scroll to search */}
      <View style={styles.composerRow}>
        <View
          style={[
            styles.composerInputWrap,
            {
              borderColor: focused ? colors.text : colors.fieldBorder,
              backgroundColor: colors.field,
            },
          ]}
        >
          <Feather name="search" size={17} color={focused ? colors.text : colors.textMuted} />
          <TextInput
            value={query}
            onChangeText={setQuery}
            placeholder="Find a spark or add your own…"
            placeholderTextColor={colors.textMuted}
            returnKeyType="done"
            onSubmitEditing={() => void addCustom()}
            onFocus={() => setFocused(true)}
            onBlur={() => setFocused(false)}
            accessibilityLabel="Filter sparks or add a custom interest"
            style={[styles.composerInput, type.meta, { color: colors.text }]}
          />
          {query.length > 0 ? (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Clear"
              onPress={() => setQuery('')}
              style={styles.clearBtn}
            >
              <Feather name="x" size={15} color={colors.textMuted} />
            </Pressable>
          ) : null}
        </View>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Add interest"
          disabled={!trimmedQuery || exactMatchExists || busyKey !== null}
          onPress={() => void addCustom()}
          style={({ pressed }) => [
            styles.addBtn,
            {
              backgroundColor: colors.accent,
              opacity: !trimmedQuery || exactMatchExists || busyKey !== null ? 0.4 : pressed ? 0.85 : 1,
            },
          ]}
        >
          <Feather name="plus" size={18} color={colors.accentText} />
        </Pressable>
      </View>

      {problem ? <ErrorState message={problem} onRetry={() => void load('load')} /> : null}

      {/* Compact active list for quick review */}
      {activeInterests.length > 0 ? (
        <View style={styles.section}>
          <View style={styles.sectionHeader}>
            <Text style={type.label}>Active for {child.name}</Text>
            <Text style={type.meta}>{activeInterests.length} selected</Text>
          </View>
          <View style={styles.wrapRow}>
            {activeInterests.map((interest) => {
              const key = normalize(interest.name);
              const isBusy = busyKey === key;
              return (
                <Pressable
                  key={interest.id}
                  accessibilityRole="button"
                  accessibilityLabel={`Set aside ${interest.name}`}
                  disabled={isBusy}
                  onPress={() => void toggleInterest(interest.name)}
                  style={({ pressed }) => [
                    styles.selectedChip,
                    {
                      borderColor: colors.divider,
                      backgroundColor: colors.field,
                      opacity: isBusy ? 0.5 : pressed ? 0.75 : 1,
                    },
                  ]}
                >
                  <Text style={[type.meta, { color: colors.text }]}>{interest.name}</Text>
                  <Feather name="x" size={14} color={colors.textMuted} />
                </Pressable>
              );
            })}
          </View>
        </View>
      ) : null}

      {/* Curiosity sparks grouped by world — accordion so the page stays short */}
      <View style={styles.section}>
        <View style={styles.sectionHeader}>
          <Text style={type.label}>Curiosity sparks</Text>
          {!isFiltering ? <Text style={type.meta}>Open a world to browse</Text> : null}
        </View>

        {worldSections.length === 0 && trimmedQuery.length > 0 ? (
          <Pressable
            accessibilityRole="button"
            onPress={() => void addCustom()}
            style={({ pressed }) => [
              styles.sparkChip,
              {
                borderColor: colors.accent,
                backgroundColor: colors.accent,
                opacity: pressed ? 0.85 : 1,
                alignSelf: 'flex-start',
              },
            ]}
          >
            <Feather name="plus" size={15} color={colors.accentText} />
            <Text style={[type.meta, { color: colors.accentText }]}>Add “{trimmedQuery}”</Text>
          </Pressable>
        ) : null}

        {worldSections.map(({ world, sparks, selectedCount }) => {
          const meta = WORLD_META[world] ?? WORLD_META.custom;
          const expanded = isFiltering || openWorld === world;

          return (
            <View key={world} style={[styles.worldBlock, { borderColor: colors.divider }]}>
              <Pressable
                accessibilityRole="button"
                accessibilityState={{ expanded }}
                accessibilityLabel={`${meta.label}${selectedCount > 0 ? `, ${selectedCount} selected` : ''}`}
                onPress={() => {
                  if (!isFiltering) {
                    toggleWorld(world);
                  }
                }}
                disabled={isFiltering}
                style={({ pressed }) => [
                  styles.worldHeader,
                  { opacity: pressed && !isFiltering ? 0.75 : 1 },
                ]}
              >
                <Feather name={meta.icon} size={16} color={colors.textMuted} />
                <Text style={[type.body, styles.worldTitle]}>{meta.label}</Text>
                {selectedCount > 0 ? (
                  <Text style={type.meta}>{selectedCount}</Text>
                ) : null}
                {!isFiltering ? (
                  <Feather
                    name={expanded ? 'chevron-up' : 'chevron-down'}
                    size={16}
                    color={colors.textMuted}
                  />
                ) : null}
              </Pressable>

              {expanded ? (
                <View style={styles.wrapRow}>
                  {sparks.map((spark) => {
                    const key = normalize(spark.name);
                    const selected = byNormalized.get(key)?.isActive === true;
                    const isBusy = busyKey === key;
                    return (
                      <Pressable
                        key={spark.name}
                        accessibilityRole="button"
                        accessibilityState={{ selected, disabled: isBusy }}
                        disabled={isBusy}
                        onPress={() => void toggleInterest(spark.name)}
                        style={({ pressed }) => [
                          styles.sparkChip,
                          {
                            borderColor: selected ? colors.accent : colors.fieldBorder,
                            backgroundColor: selected ? colors.accent : mode === 'dark' ? 'transparent' : colors.field,
                            opacity: isBusy ? 0.5 : pressed ? 0.85 : 1,
                          },
                        ]}
                      >
                        <Feather
                          name={selected ? 'check' : spark.icon}
                          size={14}
                          color={selected ? colors.accentText : colors.textMuted}
                        />
                        <Text style={[type.meta, { color: selected ? colors.accentText : colors.text }]}>
                          {spark.name}
                        </Text>
                      </Pressable>
                    );
                  })}
                </View>
              ) : null}
            </View>
          );
        })}
      </View>

      {/* Set aside interests, gently restorable */}
      {setAsideInterests.length > 0 ? (
        <View style={styles.section}>
          <Text style={type.meta}>Set aside (tap to restore)</Text>
          <View style={styles.wrapRow}>
            {setAsideInterests.map((interest) => {
              const key = normalize(interest.name);
              const isBusy = busyKey === key;
              return (
                <Pressable
                  key={interest.id}
                  accessibilityRole="button"
                  accessibilityLabel={`Restore ${interest.name}`}
                  disabled={isBusy}
                  onPress={() => void toggleInterest(interest.name)}
                  style={({ pressed }) => [
                    styles.selectedChip,
                    {
                      borderColor: colors.divider,
                      backgroundColor: 'transparent',
                      opacity: isBusy ? 0.5 : pressed ? 0.75 : 0.8,
                    },
                  ]}
                >
                  <Feather name="rotate-ccw" size={13} color={colors.textMuted} />
                  <Text style={type.meta}>{interest.name}</Text>
                </Pressable>
              );
            })}
          </View>
        </View>
      ) : null}

      <View style={styles.footer}>
        <Button
          label="Continue to Today"
          icon="arrow-right"
          iconPosition="right"
          onPress={() => {
            // Leave the children stack on the list, then open Today — avoids sticky interests.
            router.replace('/children' as never);
            router.navigate('/today' as never);
          }}
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  section: {
    gap: 10,
  },
  sectionHeader: {
    flexDirection: 'row',
    alignItems: 'baseline',
    justifyContent: 'space-between',
    gap: 12,
  },
  composerRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
  },
  composerInputWrap: {
    flex: 1,
    minHeight: 46,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
    borderWidth: 1,
    borderRadius: 12,
    paddingHorizontal: 14,
  },
  composerInput: {
    flex: 1,
    paddingVertical: 10,
    ...(Platform.OS === 'web' ? { outlineWidth: 0 } : null),
  },
  clearBtn: {
    padding: 4,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  addBtn: {
    width: 46,
    height: 46,
    borderRadius: 12,
    alignItems: 'center',
    justifyContent: 'center',
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  worldBlock: {
    gap: 10,
    borderBottomWidth: StyleSheet.hairlineWidth,
    paddingBottom: 10,
  },
  worldHeader: {
    minHeight: 40,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
    paddingVertical: 4,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  worldTitle: {
    flex: 1,
  },
  wrapRow: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    gap: 8,
  },
  sparkChip: {
    minHeight: 38,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 7,
    borderWidth: 1,
    borderRadius: 12,
    paddingHorizontal: 12,
    paddingVertical: 7,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  selectedChip: {
    minHeight: 34,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 6,
    borderWidth: 1,
    borderRadius: 12,
    paddingHorizontal: 12,
    paddingVertical: 6,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  footer: {
    paddingTop: 8,
  },
});
