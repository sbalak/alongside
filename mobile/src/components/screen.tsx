import Head from 'expo-router/head';
import { type ReactNode } from 'react';
import { RefreshControl, ScrollView, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView, type Edges } from 'react-native-safe-area-context';

import { BrandMark } from '@/components/brand';
import { brand, documentTitle } from '@/lib/brand';
import { useTheme } from '@/lib/theme/provider';
import { layout } from '@/lib/theme';

type ScreenProps = {
  kicker?: string;
  /** Omit when a BrandMark (or other hero) already carries the page identity. */
  title?: string;
  /** Compact wordmark above the title — for screens outside the tab switcher bar. */
  brandMark?: boolean;
  notice?: ReactNode;
  children?: ReactNode;
  edges?: Edges;
  refreshing?: boolean;
  onRefresh?: () => void;
};

export function Screen({
  kicker,
  title,
  brandMark = false,
  notice,
  children,
  edges = ['top', 'left', 'right'],
  refreshing,
  onRefresh,
}: ScreenProps) {
  const { colors, type } = useTheme();

  return (
    <SafeAreaView style={[styles.safe, { backgroundColor: colors.background }]} edges={edges}>
      <Head>
        <title>{documentTitle(title)}</title>
        <meta name="description" content={brand.description} />
        <meta property="og:title" content={documentTitle(title)} />
        <meta property="og:description" content={brand.description} />
        <meta property="og:site_name" content={brand.shortName} />
      </Head>
      <View style={[styles.wash, { backgroundColor: colors.backgroundDeep }]} pointerEvents="none" />
      <ScrollView
        contentContainerStyle={styles.content}
        keyboardShouldPersistTaps="handled"
        refreshControl={
          onRefresh ? (
            <RefreshControl
              refreshing={!!refreshing}
              onRefresh={onRefresh}
              tintColor={colors.accent}
              colors={[colors.accent]}
            />
          ) : undefined
        }
      >
        <View style={styles.column}>
          {brandMark ? <BrandMark size="nav" /> : null}
          {kicker ? <Text style={type.kicker}>{kicker}</Text> : null}
          {title ? (
            <Text accessibilityRole="header" style={type.title}>
              {title}
            </Text>
          ) : null}
          {notice ? (typeof notice === 'string' ? <Text style={type.meta}>{notice}</Text> : notice) : null}
          <View style={[styles.rule, { backgroundColor: colors.divider }]} />
          {children}
        </View>
      </ScrollView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: {
    flex: 1,
  },
  wash: {
    position: 'absolute',
    top: 0,
    left: 0,
    right: 0,
    height: 72,
    opacity: 0.22,
  },
  content: {
    flexGrow: 1,
    paddingHorizontal: layout.horizontalPadding,
    paddingBottom: 48,
  },
  column: {
    width: '100%',
    maxWidth: layout.maxWidth,
    alignSelf: 'flex-start',
    paddingTop: 20,
    gap: 12,
  },
  rule: {
    height: StyleSheet.hairlineWidth,
  },
});
