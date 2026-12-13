import { Feather } from '@expo/vector-icons';
import { type ComponentProps, useState } from 'react';
import { Platform, Pressable, StyleSheet, Text, TextInput, type TextInputProps, View } from 'react-native';

import { uiFont } from '@/lib/theme';
import { useTheme } from '@/lib/theme/provider';

export type IconName = ComponentProps<typeof Feather>['name'];

export function Field({
  label,
  value,
  onChangeText,
  hint,
  placeholder,
  inputMode,
  icon,
  returnKeyType,
  onSubmitEditing,
  multiline,
  secureTextEntry,
}: {
  label: string;
  value: string;
  onChangeText: (value: string) => void;
  hint?: string;
  placeholder?: string;
  inputMode?: 'email' | 'text' | 'numeric';
  icon?: IconName;
  returnKeyType?: TextInputProps['returnKeyType'];
  onSubmitEditing?: () => void;
  multiline?: boolean;
  secureTextEntry?: boolean;
}) {
  const { colors, mode, type } = useTheme();
  const [focused, setFocused] = useState(false);
  const dark = mode === 'dark';
  const labelId = `${label.replace(/\s+/g, '-').toLowerCase()}-label`;
  return (
    <View style={styles.field}>
      <Text nativeID={labelId} style={type.label}>
        {label}
      </Text>
      <View
        style={[
          styles.inputWrap,
          dark ? styles.inputWrapDark : null,
          {
            borderColor: focused ? colors.text : colors.fieldBorder,
            backgroundColor: colors.field,
          },
        ]}
      >
        {icon ? <Feather name={icon} size={17} color={focused ? colors.text : colors.textMuted} /> : null}
        <TextInput
          value={value}
          onChangeText={onChangeText}
          accessibilityLabel={label}
          accessibilityLabelledBy={labelId}
          accessibilityHint={hint}
          autoCapitalize={secureTextEntry || inputMode === 'email' ? 'none' : 'sentences'}
          autoComplete={secureTextEntry ? 'password' : inputMode === 'email' ? 'email' : 'off'}
          autoCorrect={!secureTextEntry && inputMode !== 'email'}
          inputMode={inputMode ?? 'text'}
          keyboardType={inputMode === 'email' ? 'email-address' : 'default'}
          returnKeyType={returnKeyType}
          onSubmitEditing={onSubmitEditing}
          placeholder={placeholder}
          placeholderTextColor={colors.textMuted}
          multiline={multiline}
          numberOfLines={multiline ? 3 : 1}
          secureTextEntry={secureTextEntry}
          onFocus={() => setFocused(true)}
          onBlur={() => setFocused(false)}
          style={[
            styles.input,
            dark ? styles.inputDark : null,
            {
              color: colors.text,
              fontFamily: uiFont,
            },
          ]}
        />
      </View>
    </View>
  );
}

export function Choice({
  label,
  selected,
  onPress,
  icon,
  fullWidth,
}: {
  label: string;
  selected: boolean;
  onPress: () => void;
  icon?: IconName;
  fullWidth?: boolean;
}) {
  const { colors, mode } = useTheme();
  const dark = mode === 'dark';
  const foreground = selected ? colors.accentText : colors.text;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ selected }}
      onPress={onPress}
      style={({ pressed }) => [
        styles.choice,
        fullWidth ? styles.choiceFullWidth : styles.choicePill,
        {
          borderColor: selected ? colors.accent : colors.fieldBorder,
          backgroundColor: selected ? colors.accent : dark ? 'transparent' : colors.field,
          opacity: pressed ? 0.85 : 1,
        },
      ]}
    >
      {icon ? (
        <Feather name={icon} size={16} color={selected ? colors.accentText : colors.textMuted} />
      ) : null}
      <Text style={[styles.choiceText, { fontFamily: uiFont, color: foreground }]}>{label}</Text>
      {fullWidth && selected ? (
        <View style={styles.choiceTrailing}>
          <Feather name="check" size={16} color={colors.accentText} />
        </View>
      ) : null}
    </Pressable>
  );
}

export function Button({
  label,
  onPress,
  disabled,
  icon,
  iconPosition = 'left',
}: {
  label: string;
  onPress: () => void;
  disabled?: boolean;
  icon?: IconName;
  iconPosition?: 'left' | 'right';
}) {
  const { colors } = useTheme();
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      disabled={disabled}
      onPress={onPress}
      style={({ pressed }) => [
        styles.button,
        { backgroundColor: colors.accent, opacity: disabled ? 0.5 : pressed ? 0.85 : 1 },
      ]}
    >
      {icon && iconPosition === 'left' ? <Feather name={icon} size={17} color={colors.accentText} /> : null}
      <Text style={[styles.buttonText, { fontFamily: uiFont, color: colors.accentText }]}>{label}</Text>
      {icon && iconPosition === 'right' ? <Feather name={icon} size={17} color={colors.accentText} /> : null}
    </Pressable>
  );
}

export function TextButton({
  label,
  onPress,
  icon,
  iconPosition = 'left',
  muted,
  disabled,
}: {
  label: string;
  onPress: () => void;
  icon?: IconName;
  iconPosition?: 'left' | 'right';
  muted?: boolean;
  disabled?: boolean;
}) {
  const { colors } = useTheme();
  const color = muted || disabled ? colors.textMuted : colors.text;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ disabled: !!disabled }}
      disabled={disabled}
      onPress={onPress}
      style={({ pressed }) => [
        styles.textButton,
        { opacity: disabled ? 0.45 : pressed ? 0.65 : 1 },
      ]}
    >
      {icon && iconPosition === 'left' ? <Feather name={icon} size={16} color={color} /> : null}
      <Text style={[styles.choiceText, { fontFamily: uiFont, color }]}>{label}</Text>
      {icon && iconPosition === 'right' ? <Feather name={icon} size={16} color={color} /> : null}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  field: {
    gap: 8,
  },
  inputWrap: {
    minHeight: 48,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
    borderWidth: 1,
    borderRadius: 12,
    paddingHorizontal: 14,
  },
  inputWrapDark: {
    paddingHorizontal: 16,
  },
  input: {
    flex: 1,
    fontSize: 16,
    paddingVertical: 12,
    ...(Platform.OS === 'web' ? { outlineWidth: 0 } : null),
  },
  inputDark: {
    fontSize: 17,
  },
  choice: {
    minHeight: 44,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
    borderWidth: 1,
    paddingHorizontal: 16,
    paddingVertical: 10,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  choicePill: {
    alignSelf: 'flex-start',
    borderRadius: 999,
  },
  choiceFullWidth: {
    borderRadius: 14,
  },
  choiceTrailing: {
    marginLeft: 'auto',
  },
  choiceText: {
    fontSize: 15,
    lineHeight: 20,
  },
  button: {
    minHeight: 48,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    gap: 8,
    borderRadius: 14,
    paddingHorizontal: 20,
    paddingVertical: 13,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
  buttonText: {
    fontSize: 16,
    lineHeight: 20,
    fontWeight: '500',
  },
  textButton: {
    minHeight: 44,
    alignSelf: 'flex-start',
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
    borderRadius: 10,
    paddingVertical: 6,
    ...(Platform.OS === 'web' ? { cursor: 'pointer' as const } : null),
  },
});
