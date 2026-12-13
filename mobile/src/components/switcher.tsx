import { Feather } from '@expo/vector-icons';
import { useRouter } from 'expo-router';
import { useState } from 'react';
import { Platform, Pressable, StyleSheet, Text, View } from 'react-native';

import { BrandMark } from '@/components/brand';
import { useFamily } from '@/lib/family';
import { layout, uiFont } from '@/lib/theme';
import { useTheme } from '@/lib/theme/provider';

export function ChildSwitcher() {
  const { children, selected, select } = useFamily();
  const { colors } = useTheme();
  const router = useRouter();
  const [open, setOpen] = useState(false);

  if (children.length === 0) {
    return null;
  }

  return (
    <View style={[styles.bar, { borderBottomColor: colors.divider, backgroundColor: colors.background }]}>
      <View style={styles.inner}>
        <BrandMark size="nav" />
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={selected ? `Selected child ${selected.name}` : 'Choose a child'}
          onPress={() => setOpen((value) => !value)}
          style={({ pressed }) => [
            styles.trigger,
            {
              backgroundColor: colors.field,
              borderColor: colors.divider,
              opacity: pressed ? 0.8 : 1,
            },
          ]}
        >
          <Text style={[styles.name, { color: colors.text }]}>{selected?.name ?? 'Choose'}</Text>
          <Feather name={open ? 'chevron-up' : 'chevron-down'} size={15} color={colors.textMuted} />
        </Pressable>
      </View>
      {open ? (
        <View style={[styles.menu, { backgroundColor: colors.field, borderColor: colors.divider }]}>
          {children.map((child) => {
            const isSelected = child.id === selected?.id;
            return (
              <Pressable
                key={child.id}
                accessibilityRole="button"
                onPress={() => {
                  select(child.id);
                  setOpen(false);
                }}
                style={({ pressed }) => [styles.optionRow, { opacity: pressed ? 0.7 : 1 }]}
              >
                <Text
                  style={[
                    styles.option,
                    { color: isSelected ? colors.text : colors.textMuted, fontWeight: isSelected ? '600' : '400' },
                  ]}
                >
                  {child.name}
                </Text>
                {isSelected ? <Feather name="check" size={15} color={colors.text} /> : null}
              </Pressable>
            );
          })}
          <View style={[styles.divider, { backgroundColor: colors.divider }]} />
          <Pressable
            accessibilityRole="button"
            onPress={() => {
              setOpen(false);
              router.push('/children/new' as never);
            }}
            style={({ pressed }) => [styles.optionRow, { opacity: pressed ? 0.7 : 1 }]}
          >
            <View style={styles.addRow}>
              <Feather name="user-plus" size={15} color={colors.text} />
              <Text style={[styles.option, { color: colors.text }]}>Add a child</Text>
            </View>
          </Pressable>
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  bar: {
    borderBottomWidth: StyleSheet.hairlineWidth,
    paddingHorizontal: layout.horizontalPadding,
    paddingTop: 10,
    paddingBottom: 10,
  },
  inner: {
    width: '100%',
    maxWidth: layout.maxWidth,
    alignSelf: 'flex-start',
    flexDirection: 'row',
    alignItems: 'center',
    gap: 12,
  },
  trigger: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 6,
    borderWidth: StyleSheet.hairlineWidth,
    borderRadius: 999,
    paddingHorizontal: 12,
    paddingVertical: 5,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  menu: {
    width: '100%',
    maxWidth: layout.maxWidth,
    alignSelf: 'flex-start',
    marginTop: 10,
    borderRadius: 14,
    borderWidth: StyleSheet.hairlineWidth,
    padding: 8,
    gap: 2,
  },
  optionRow: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingHorizontal: 10,
    paddingVertical: 8,
    borderRadius: 10,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  addRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
  },
  divider: {
    height: StyleSheet.hairlineWidth,
    marginVertical: 4,
  },
  name: {
    fontFamily: uiFont,
    fontSize: 15,
    lineHeight: 20,
  },
  option: {
    fontFamily: uiFont,
    fontSize: 15,
    lineHeight: 22,
  },
});
