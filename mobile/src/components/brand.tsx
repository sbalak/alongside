import { StyleSheet, Text, View } from 'react-native';

import { brand } from '@/lib/brand';
import { useTheme } from '@/lib/theme/provider';

/**
 * Wordmark: stacked “With” + italic “Me” with a pine accent tick on hero.
 * Use size="nav" in chrome; hero on welcome / splash.
 */
export function BrandMark({ size = 'hero' }: { size?: 'hero' | 'nav' }) {
  const { colors, type } = useTheme();
  const hero = size === 'hero';
  const withSize = hero ? 40 : 18;
  const meSize = hero ? 44 : 20;

  return (
    <View
      accessible
      accessibilityRole="header"
      accessibilityLabel={brand.shortName}
      style={[styles.wrap, !hero ? styles.wrapNav : null]}
    >
      <Text
        style={{
          fontFamily: type.display.fontFamily,
          fontSize: withSize,
          lineHeight: withSize + (hero ? 4 : 2),
          letterSpacing: hero ? 3.5 : 1.4,
          fontWeight: '400',
          color: colors.text,
          textTransform: 'uppercase',
        }}
      >
        With
      </Text>
      <Text
        style={{
          fontFamily: type.bodyItalic.fontFamily,
          fontStyle: 'italic',
          fontSize: meSize,
          lineHeight: meSize + (hero ? 4 : 2),
          letterSpacing: hero ? -1.2 : -0.4,
          color: colors.brandMark,
          marginTop: hero ? -4 : -2,
        }}
      >
        Me
      </Text>
      {hero ? <View style={[styles.tick, { backgroundColor: colors.brandMark }]} /> : null}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: {
    gap: 0,
    alignItems: 'flex-start',
  },
  wrapNav: {
    minWidth: 44,
    paddingRight: 2,
  },
  tick: {
    width: 22,
    height: 3,
    marginTop: 10,
    borderRadius: 1,
  },
});
