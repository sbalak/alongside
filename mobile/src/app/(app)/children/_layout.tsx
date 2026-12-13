import { Stack } from 'expo-router';

import { useTheme } from '@/lib/theme/provider';

export default function ChildrenLayout() {
  const { colors } = useTheme();
  return (
    <Stack
      screenOptions={{
        headerShown: false,
        animation: 'none',
        contentStyle: { backgroundColor: colors.background },
      }}
    />
  );
}
