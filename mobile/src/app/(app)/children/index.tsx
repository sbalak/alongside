import { Feather } from '@expo/vector-icons';
import { useRouter } from 'expo-router';
import { useState } from 'react';
import { Platform, Pressable, StyleSheet, Text, View } from 'react-native';

import { AgeLines } from '@/components/age-lines';
import { Button } from '@/components/form';
import { Screen } from '@/components/screen';
import { useFamily } from '@/lib/family';
import { useTheme } from '@/lib/theme/provider';

export default function ChildrenScreen() {
  const family = useFamily();
  const { colors, type } = useTheme();
  const router = useRouter();
  const [refreshing, setRefreshing] = useState(false);

  const onRefresh = async () => {
    setRefreshing(true);
    try {
      await family.refresh();
    } finally {
      setRefreshing(false);
    }
  };

  return (
    <Screen
      kicker="Family"
      title="Children"
      notice="Each child keeps a separate journey."
      refreshing={refreshing}
      onRefresh={() => void onRefresh()}
    >
      {family.children.length === 0 ? (
        <Text style={type.body}>Add the first child to begin.</Text>
      ) : (
        <View style={{ gap: 12 }}>
          {family.children.map((child) => (
            <Pressable
              key={child.id}
              accessibilityRole="button"
              onPress={() => router.push(`/children/${child.id}` as never)}
              style={({ pressed }) => [
                styles.card,
                {
                  backgroundColor: colors.field,
                  borderColor: colors.divider,
                  opacity: pressed ? 0.85 : 1,
                },
              ]}
            >
              <View style={styles.cardBody}>
                <Text style={[type.body, { fontWeight: '500' }]}>{child.name}</Text>
                <AgeLines child={child} />
              </View>
              <Feather name="chevron-right" size={18} color={colors.textMuted} />
            </Pressable>
          ))}
        </View>
      )}
      <Button
        label="Add a child"
        icon="user-plus"
        onPress={() => router.push('/children/new' as never)}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  card: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: 12,
    borderWidth: 1,
    borderRadius: 16,
    paddingHorizontal: 16,
    paddingVertical: 14,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  cardBody: {
    flex: 1,
    gap: 4,
  },
});
