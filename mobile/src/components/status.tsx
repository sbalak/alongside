import { useEffect, useState, type ReactNode } from 'react';
import { ActivityIndicator, StyleSheet, Text, View } from 'react-native';

import { Button, TextButton } from '@/components/form';
import { useTheme } from '@/lib/theme/provider';

type LoadingStateProps = {
  title: string;
  detail?: string;
  /** Optional rotating status lines (lesson generation style). */
  lines?: string[];
  lineIntervalMs?: number;
  accessibilityLabel?: string;
};

/** In-screen loading — matches lesson generation / SplashGate calm tone. */
export function LoadingState({
  title,
  detail,
  lines,
  lineIntervalMs = 2800,
  accessibilityLabel,
}: LoadingStateProps) {
  const { colors, type } = useTheme();
  const [lineIndex, setLineIndex] = useState(0);

  useEffect(() => {
    if (!lines?.length) {
      return;
    }
    setLineIndex(0);
    const id = setInterval(() => {
      setLineIndex((i) => (i + 1) % lines.length);
    }, lineIntervalMs);
    return () => clearInterval(id);
  }, [lines, lineIntervalMs]);

  return (
    <View
      style={styles.block}
      accessibilityLiveRegion="polite"
      accessibilityLabel={accessibilityLabel ?? title}
    >
      <ActivityIndicator size="large" color={colors.accent} />
      <Text style={type.emphasis}>{title}</Text>
      {lines?.length ? <Text style={type.body}>{lines[lineIndex]}</Text> : null}
      {detail ? <Text style={type.meta}>{detail}</Text> : null}
    </View>
  );
}

type ErrorStateProps = {
  message: string;
  onRetry?: () => void;
  retryLabel?: string;
  primary?: boolean;
};

export function ErrorState({
  message,
  onRetry,
  retryLabel = 'Try again',
  primary = false,
}: ErrorStateProps) {
  const { type } = useTheme();
  return (
    <View style={styles.block} accessibilityLiveRegion="polite">
      <Text style={type.body}>{message}</Text>
      {onRetry ? (
        primary ? (
          <Button label={retryLabel} icon="refresh-cw" onPress={onRetry} />
        ) : (
          <TextButton label={retryLabel} icon="refresh-cw" onPress={onRetry} />
        )
      ) : null}
    </View>
  );
}

type EmptyStateProps = {
  title: string;
  detail?: string;
  action?: ReactNode;
};

export function EmptyState({ title, detail, action }: EmptyStateProps) {
  const { colors, type } = useTheme();
  return (
    <View style={styles.block}>
      <View style={[styles.tick, { backgroundColor: colors.accent }]} />
      <Text style={type.quote}>{title}</Text>
      {detail ? <Text style={type.body}>{detail}</Text> : null}
      {action}
    </View>
  );
}

const styles = StyleSheet.create({
  block: {
    gap: 14,
    paddingVertical: 8,
    alignItems: 'flex-start',
  },
  tick: {
    width: 22,
    height: 3,
    borderRadius: 1,
  },
});
