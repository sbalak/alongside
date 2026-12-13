import { Feather } from '@expo/vector-icons';
import { useEffect, useMemo, useState } from 'react';
import { Modal, Platform, Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';

import { uiFont } from '@/lib/theme';
import { useTheme } from '@/lib/theme/provider';

const MONTHS = [
  { value: 1, label: 'January', short: 'Jan' },
  { value: 2, label: 'February', short: 'Feb' },
  { value: 3, label: 'March', short: 'Mar' },
  { value: 4, label: 'April', short: 'Apr' },
  { value: 5, label: 'May', short: 'May' },
  { value: 6, label: 'June', short: 'Jun' },
  { value: 7, label: 'July', short: 'Jul' },
  { value: 8, label: 'August', short: 'Aug' },
  { value: 9, label: 'September', short: 'Sep' },
  { value: 10, label: 'October', short: 'Oct' },
  { value: 11, label: 'November', short: 'Nov' },
  { value: 12, label: 'December', short: 'Dec' },
] as const;

type PickerKind = 'month' | 'day' | 'year';

type PickerOption = {
  value: number;
  label: string;
};

function parseDate(value: string): { year: number | null; month: number | null; day: number | null } {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value.trim());
  if (!match) {
    return { year: null, month: null, day: null };
  }
  return {
    year: Number(match[1]),
    month: Number(match[2]),
    day: Number(match[3]),
  };
}

function daysInMonth(year: number | null, month: number | null): number {
  if (!month) {
    return 31;
  }
  const safeYear = year ?? 2024; // leap year fallback when year isn't chosen yet
  return new Date(Date.UTC(safeYear, month, 0)).getUTCDate();
}

function formatDate(year: number, month: number, day: number): string {
  return `${String(year).padStart(4, '0')}-${String(month).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
}

export function DatePickerField({
  label,
  value,
  onChange,
  hint,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
  hint?: string;
}) {
  const { colors, mode, type } = useTheme();
  const parsed = useMemo(() => parseDate(value), [value]);

  const [year, setYear] = useState<number | null>(parsed.year);
  const [month, setMonth] = useState<number | null>(parsed.month);
  const [day, setDay] = useState<number | null>(parsed.day);
  const [openPicker, setOpenPicker] = useState<PickerKind | null>(null);

  useEffect(() => {
    if (parsed.year !== null && parsed.month !== null && parsed.day !== null) {
      setYear(parsed.year);
      setMonth(parsed.month);
      setDay(parsed.day);
    }
  }, [parsed.year, parsed.month, parsed.day]);

  const currentYear = new Date().getFullYear();

  const yearOptions = useMemo<PickerOption[]>(() => {
    const start = currentYear;
    const end = currentYear - 25;
    const list: PickerOption[] = [];
    for (let y = start; y >= end; y -= 1) {
      list.push({ value: y, label: String(y) });
    }
    return list;
  }, [currentYear]);

  const monthOptions = useMemo<PickerOption[]>(
    () => MONTHS.map((m) => ({ value: m.value, label: m.label })),
    [],
  );

  const dayOptions = useMemo<PickerOption[]>(() => {
    const count = daysInMonth(year, month);
    const list: PickerOption[] = [];
    for (let d = 1; d <= count; d += 1) {
      list.push({ value: d, label: String(d) });
    }
    return list;
  }, [year, month]);

  const commit = (nextYear: number | null, nextMonth: number | null, nextDay: number | null) => {
    const maxDay = daysInMonth(nextYear, nextMonth);
    const clampedDay = nextDay !== null ? Math.min(nextDay, maxDay) : null;
    setYear(nextYear);
    setMonth(nextMonth);
    setDay(clampedDay);
    if (nextYear !== null && nextMonth !== null && clampedDay !== null) {
      onChange(formatDate(nextYear, nextMonth, clampedDay));
    }
  };

  const monthLabel = month ? MONTHS[month - 1]?.label : null;
  const dayLabel = day ? String(day) : null;
  const yearLabel = year ? String(year) : null;

  const activeConfig: {
    title: string;
    options: PickerOption[];
    selected: number | null;
    onSelect: (val: number) => void;
  } | null =
    openPicker === 'month'
      ? {
          title: 'Choose month',
          options: monthOptions,
          selected: month,
          onSelect: (val) => commit(year, val, day),
        }
      : openPicker === 'day'
        ? {
            title: 'Choose day',
            options: dayOptions,
            selected: day,
            onSelect: (val) => commit(year, month, val),
          }
        : openPicker === 'year'
          ? {
              title: 'Choose year',
              options: yearOptions,
              selected: year,
              onSelect: (val) => commit(val, month, day),
            }
          : null;

  return (
    <View style={styles.field}>
      <Text style={type.label}>{label}</Text>
      <View style={styles.row}>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`Month: ${monthLabel ?? 'Select month'}`}
          onPress={() => setOpenPicker('month')}
          style={({ pressed }) => [
            styles.trigger,
            styles.monthTrigger,
            {
              borderColor: openPicker === 'month' ? colors.text : colors.fieldBorder,
              backgroundColor: colors.field,
              opacity: pressed ? 0.85 : 1,
            },
          ]}
        >
          <Feather name="calendar" size={15} color={colors.textMuted} />
          <Text
            numberOfLines={1}
            style={[
              styles.triggerText,
              { fontFamily: uiFont, color: monthLabel ? colors.text : colors.textMuted },
            ]}
          >
            {monthLabel ?? 'Month'}
          </Text>
          <Feather name="chevron-down" size={15} color={colors.textMuted} />
        </Pressable>

        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`Day: ${dayLabel ?? 'Select day'}`}
          onPress={() => setOpenPicker('day')}
          style={({ pressed }) => [
            styles.trigger,
            styles.dayTrigger,
            {
              borderColor: openPicker === 'day' ? colors.text : colors.fieldBorder,
              backgroundColor: colors.field,
              opacity: pressed ? 0.85 : 1,
            },
          ]}
        >
          <Text
            numberOfLines={1}
            style={[
              styles.triggerText,
              { fontFamily: uiFont, color: dayLabel ? colors.text : colors.textMuted },
            ]}
          >
            {dayLabel ?? 'Day'}
          </Text>
          <Feather name="chevron-down" size={15} color={colors.textMuted} />
        </Pressable>

        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`Year: ${yearLabel ?? 'Select year'}`}
          onPress={() => setOpenPicker('year')}
          style={({ pressed }) => [
            styles.trigger,
            styles.yearTrigger,
            {
              borderColor: openPicker === 'year' ? colors.text : colors.fieldBorder,
              backgroundColor: colors.field,
              opacity: pressed ? 0.85 : 1,
            },
          ]}
        >
          <Text
            numberOfLines={1}
            style={[
              styles.triggerText,
              { fontFamily: uiFont, color: yearLabel ? colors.text : colors.textMuted },
            ]}
          >
            {yearLabel ?? 'Year'}
          </Text>
          <Feather name="chevron-down" size={15} color={colors.textMuted} />
        </Pressable>
      </View>
      {hint ? <Text style={type.meta}>{hint}</Text> : null}

      <Modal
        visible={openPicker !== null}
        transparent
        animationType="fade"
        onRequestClose={() => setOpenPicker(null)}
      >
        <Pressable style={styles.backdrop} onPress={() => setOpenPicker(null)}>
          <Pressable
            onPress={(e) => e.stopPropagation()}
            style={[
              styles.sheet,
              {
                backgroundColor: colors.background,
                borderColor: colors.divider,
              },
            ]}
          >
            <View style={[styles.sheetHeader, { borderBottomColor: colors.divider }]}>
              <Text style={[type.label, { fontWeight: '500' }]}>
                {activeConfig?.title}
              </Text>
              <Pressable
                accessibilityRole="button"
                accessibilityLabel="Close"
                onPress={() => setOpenPicker(null)}
                style={styles.closeBtn}
              >
                <Feather name="x" size={18} color={colors.textMuted} />
              </Pressable>
            </View>
            <ScrollView style={styles.list} contentContainerStyle={styles.listContent}>
              {activeConfig?.options.map((option) => {
                const isSelected = activeConfig.selected === option.value;
                return (
                  <Pressable
                    key={option.value}
                    accessibilityRole="button"
                    accessibilityState={{ selected: isSelected }}
                    onPress={() => {
                      activeConfig.onSelect(option.value);
                      setOpenPicker(null);
                    }}
                    style={({ pressed }) => [
                      styles.option,
                      {
                        backgroundColor: isSelected ? colors.field : 'transparent',
                        opacity: pressed ? 0.75 : 1,
                      },
                    ]}
                  >
                    <Text
                      style={[
                        styles.optionText,
                        {
                          fontFamily: uiFont,
                          color: colors.text,
                          fontWeight: isSelected ? '600' : '400',
                        },
                      ]}
                    >
                      {option.label}
                    </Text>
                    {isSelected ? <Feather name="check" size={16} color={colors.text} /> : null}
                  </Pressable>
                );
              })}
            </ScrollView>
          </Pressable>
        </Pressable>
      </Modal>
    </View>
  );
}

const styles = StyleSheet.create({
  field: {
    gap: 8,
  },
  row: {
    flexDirection: 'row',
    gap: 8,
  },
  trigger: {
    minHeight: 48,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: 6,
    borderWidth: 1,
    borderRadius: 12,
    paddingHorizontal: 12,
    paddingVertical: 10,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  monthTrigger: {
    flex: 1.5,
  },
  dayTrigger: {
    flex: 0.9,
  },
  yearTrigger: {
    flex: 1.1,
  },
  triggerText: {
    flex: 1,
    fontSize: 15,
    lineHeight: 20,
  },
  backdrop: {
    flex: 1,
    backgroundColor: 'rgba(20, 17, 14, 0.42)',
    alignItems: 'center',
    justifyContent: 'center',
    padding: 24,
  },
  sheet: {
    width: '100%',
    maxWidth: 340,
    maxHeight: 380,
    borderRadius: 18,
    borderWidth: 1,
    overflow: 'hidden',
  },
  sheetHeader: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingHorizontal: 18,
    paddingVertical: 14,
    borderBottomWidth: StyleSheet.hairlineWidth,
  },
  closeBtn: {
    padding: 4,
    borderRadius: 999,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  list: {
    maxHeight: 316,
  },
  listContent: {
    padding: 8,
    gap: 2,
  },
  option: {
    minHeight: 44,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingHorizontal: 14,
    paddingVertical: 10,
    borderRadius: 10,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  optionText: {
    fontSize: 16,
    lineHeight: 22,
  },
});
