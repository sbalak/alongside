import { StyleSheet, Text, View } from 'react-native';

import { type Child, ageLine, questionsLine } from '@/lib/family';
import { useTheme } from '@/lib/theme/provider';

export function AgeLines({ child }: { child: Child }) {
  const { type } = useTheme();

  return (
    <View style={styles.wrap}>
      <Text style={type.meta}>{ageLine(child)}</Text>
      <Text style={[type.meta, styles.questions]}>{questionsLine(child)}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: {
    gap: 2,
  },
  questions: {
    paddingLeft: 0,
    fontStyle: 'italic',
  },
});
