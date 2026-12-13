import { ActivityIndicator, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { BrandMark } from '@/components/brand';
import { brand } from '@/lib/brand';
import { useTheme } from '@/lib/theme/provider';

/** Full-bleed quiet splash used while auth/fonts/family settle. */
export function SplashGate({ notice = 'Opening' }: { notice?: string }) {
  const { colors, type } = useTheme();

  return (
    <SafeAreaView style={[styles.safe, { backgroundColor: colors.background }]} edges={['top', 'left', 'right', 'bottom']}>
      <View style={[styles.wash, { backgroundColor: colors.backgroundDeep }]} />
      <View style={styles.center}>
        <BrandMark />
        <Text style={[type.kicker, styles.longName]}>{brand.longName}</Text>
        <Text style={[type.meta, styles.notice]}>{notice}</Text>
        <ActivityIndicator color={colors.accent} style={styles.spinner} />
      </View>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: {
    flex: 1,
  },
  wash: {
    ...StyleSheet.absoluteFill,
    opacity: 0.2,
  },
  center: {
    flex: 1,
    justifyContent: 'center',
    paddingHorizontal: 28,
    gap: 18,
    maxWidth: 420,
    alignSelf: 'center',
    width: '100%',
  },
  longName: {
    marginTop: 2,
  },
  notice: {
    marginTop: 2,
  },
  spinner: {
    alignSelf: 'flex-start',
    marginTop: 4,
  },
});
