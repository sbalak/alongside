import { Feather } from '@expo/vector-icons';
import { useLocalSearchParams } from 'expo-router';
import { useCallback, useEffect, useState } from 'react';
import { Platform, Pressable, StyleSheet, Text, View } from 'react-native';

import { Button, type IconName, TextButton } from '@/components/form';
import { Screen } from '@/components/screen';
import { type RhythmSlot, useFamily } from '@/lib/family';
import { uiFont } from '@/lib/theme';
import { useTheme } from '@/lib/theme/provider';

const WORLD_META: Record<string, { label: string; icon: IconName }> = {
  'the-human-world': { label: 'The Human World', icon: 'heart' },
  'the-world-of-machines': { label: 'The World of Machines', icon: 'cpu' },
  'the-world-of-stories-and-history': { label: 'Stories & History', icon: 'book-open' },
  'the-world-of-numbers': { label: 'The World of Numbers', icon: 'grid' },
  'the-world-around-us': { label: 'The World Around Us', icon: 'sun' },
  'the-human-society': { label: 'The Human Society', icon: 'users' },
};

const DEFAULT_SLOTS: RhythmSlot[] = [
  { position: 1, slotType: 'learning_world', learningWorld: 'the-human-world', pinnedWeekday: null },
  { position: 2, slotType: 'learning_world', learningWorld: 'the-world-of-machines', pinnedWeekday: null },
  { position: 3, slotType: 'learning_world', learningWorld: 'the-world-of-stories-and-history', pinnedWeekday: null },
  { position: 4, slotType: 'learning_world', learningWorld: 'the-world-of-numbers', pinnedWeekday: null },
  { position: 5, slotType: 'learning_world', learningWorld: 'the-world-around-us', pinnedWeekday: null },
  { position: 6, slotType: 'learning_world', learningWorld: 'the-human-society', pinnedWeekday: null },
  { position: 7, slotType: 'child_interest', learningWorld: null, pinnedWeekday: null },
];

const WEEKDAYS = [
  { value: null, label: 'Auto' },
  { value: 0, label: 'Sun' },
  { value: 1, label: 'Mon' },
  { value: 2, label: 'Tue' },
  { value: 3, label: 'Wed' },
  { value: 4, label: 'Thu' },
  { value: 5, label: 'Fri' },
  { value: 6, label: 'Sat' },
] as const;

function slotMeta(slot: RhythmSlot): { label: string; icon: IconName } {
  if (slot.slotType === 'child_interest') {
    return { label: "Child's Interest", icon: 'star' };
  }
  return (slot.learningWorld && WORLD_META[slot.learningWorld]) || { label: slot.learningWorld ?? 'World', icon: 'compass' };
}

function reindex(slots: RhythmSlot[]): RhythmSlot[] {
  return slots.map((slot, index) => ({ ...slot, position: index + 1 }));
}

export default function RhythmScreen() {
  const { childId } = useLocalSearchParams<{ childId: string }>();
  const family = useFamily();
  const { colors, mode, type } = useTheme();
  const child = family.children.find((item) => item.id.toLowerCase() === String(childId).toLowerCase());

  const [slots, setSlots] = useState<RhythmSlot[]>(DEFAULT_SLOTS);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);

  const load = useCallback(async () => {
    if (!childId) {
      return;
    }
    setLoading(true);
    try {
      const next = await family.rhythm(childId);
      setSlots(next.length === 7 ? next : DEFAULT_SLOTS);
      setProblem(null);
    } catch (error: unknown) {
      setProblem(error instanceof Error ? error.message : 'Something went wrong. Please try again.');
    } finally {
      setLoading(false);
    }
  }, [childId, family]);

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

  const move = (index: number, delta: -1 | 1) => {
    const target = index + delta;
    if (target < 0 || target >= slots.length) {
      return;
    }
    const next = [...slots];
    const [item] = next.splice(index, 1);
    next.splice(target, 0, item);
    setSlots(reindex(next));
    setSaved(false);
  };

  const setWeekday = (index: number, weekday: number | null) => {
    setSlots((current) =>
      current.map((slot, i) => {
        if (i === index) {
          return { ...slot, pinnedWeekday: weekday };
        }
        // Keep weekday pins unique by unpinning any other slot that held this day.
        if (weekday !== null && slot.pinnedWeekday === weekday) {
          return { ...slot, pinnedWeekday: null };
        }
        return slot;
      }),
    );
    setSaved(false);
  };

  if (!child || !childId) {
    return (
      <Screen title="Learning rhythm">
        <Text style={type.body}>That child is not in this family.</Text>
      </Screen>
    );
  }

  return (
    <Screen kicker={child.name} title="Learning rhythm" notice="6 worlds + 1 Child's Interest slot.">
      <Text style={type.body}>
        Each new day advances to the next slot in order. Pin any slot to a weekday if you want it on a fixed day.
      </Text>

      <View style={styles.list}>
        {slots.map((slot, index) => {
          const meta = slotMeta(slot);
          return (
            <View
              key={`${slot.slotType}-${slot.learningWorld ?? 'interest'}-${index}`}
              style={[
                styles.card,
                {
                  borderColor: colors.divider,
                  backgroundColor: mode === 'dark' ? colors.field : 'transparent',
                },
              ]}
            >
              <View style={styles.cardTop}>
                <View style={styles.cardTitle}>
                  <Text style={[type.meta, styles.position]}>{index + 1}</Text>
                  <Feather name={meta.icon} size={16} color={colors.textMuted} />
                  <Text style={[styles.slotLabel, { fontFamily: uiFont, color: colors.text }]}>{meta.label}</Text>
                </View>
                <View style={styles.reorderRow}>
                  <Pressable
                    accessibilityRole="button"
                    accessibilityLabel={`Move ${meta.label} up`}
                    disabled={index === 0 || loading}
                    onPress={() => move(index, -1)}
                    style={({ pressed }) => [
                      styles.iconBtn,
                      {
                        borderColor: colors.divider,
                        opacity: index === 0 ? 0.3 : pressed ? 0.7 : 1,
                      },
                    ]}
                  >
                    <Feather name="chevron-up" size={16} color={colors.text} />
                  </Pressable>
                  <Pressable
                    accessibilityRole="button"
                    accessibilityLabel={`Move ${meta.label} down`}
                    disabled={index === slots.length - 1 || loading}
                    onPress={() => move(index, 1)}
                    style={({ pressed }) => [
                      styles.iconBtn,
                      {
                        borderColor: colors.divider,
                        opacity: index === slots.length - 1 ? 0.3 : pressed ? 0.7 : 1,
                      },
                    ]}
                  >
                    <Feather name="chevron-down" size={16} color={colors.text} />
                  </Pressable>
                </View>
              </View>

              <View style={styles.dayRow}>
                {WEEKDAYS.map((day) => {
                  const selected = slot.pinnedWeekday === day.value;
                  return (
                    <Pressable
                      key={day.label}
                      accessibilityRole="button"
                      accessibilityState={{ selected }}
                      onPress={() => setWeekday(index, day.value)}
                      style={({ pressed }) => [
                        styles.dayChip,
                        {
                          borderColor: selected ? colors.accent : colors.divider,
                          backgroundColor: selected ? colors.accent : 'transparent',
                          opacity: pressed ? 0.8 : 1,
                        },
                      ]}
                    >
                      <Text
                        style={[
                          styles.dayText,
                          { fontFamily: uiFont, color: selected ? colors.accentText : colors.textMuted },
                        ]}
                      >
                        {day.label}
                      </Text>
                    </Pressable>
                  );
                })}
              </View>
            </View>
          );
        })}
      </View>

      {problem ? <Text style={type.meta}>{problem}</Text> : null}
      {saved ? <Text style={type.meta}>Rhythm saved for {child.name}.</Text> : null}

      <View style={styles.actions}>
        <Button
          label={saving ? 'Saving' : 'Save rhythm'}
          disabled={saving || loading}
          onPress={() => {
            setSaving(true);
            setProblem(null);
            setSaved(false);
            void family
              .saveRhythm(childId, reindex(slots))
              .then((next) => {
                setSlots(next);
                setSaved(true);
              })
              .catch((error: unknown) => {
                setProblem(error instanceof Error ? error.message : 'Something went wrong. Please try again.');
              })
              .finally(() => setSaving(false));
          }}
        />
        <TextButton
          label="Reset to default order"
          icon="rotate-ccw"
          onPress={() => {
            setSlots(DEFAULT_SLOTS);
            setSaved(false);
          }}
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: {
    gap: 10,
  },
  card: {
    borderWidth: 1,
    borderRadius: 12,
    padding: 12,
    gap: 10,
  },
  cardTop: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: 8,
  },
  cardTitle: {
    flex: 1,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
  },
  position: {
    width: 16,
    textAlign: 'center',
  },
  slotLabel: {
    fontSize: 15,
    lineHeight: 20,
    flexShrink: 1,
  },
  reorderRow: {
    flexDirection: 'row',
    gap: 6,
  },
  iconBtn: {
    width: 32,
    height: 32,
    borderRadius: 8,
    borderWidth: 1,
    alignItems: 'center',
    justifyContent: 'center',
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  dayRow: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    gap: 6,
  },
  dayChip: {
    minHeight: 28,
    paddingHorizontal: 9,
    paddingVertical: 4,
    borderRadius: 999,
    borderWidth: 1,
    justifyContent: 'center',
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  dayText: {
    fontSize: 13,
    lineHeight: 18,
  },
  actions: {
    gap: 8,
    paddingTop: 4,
  },
});
