import { Ionicons } from '@expo/vector-icons';
import { Redirect } from 'expo-router';
import { useState } from 'react';
import { Pressable, Text, View } from 'react-native';

import { BrandMark } from '@/components/brand';
import { Button, Field } from '@/components/form';
import { Screen } from '@/components/screen';
import { SplashGate } from '@/components/splash-gate';
import { ApiError } from '@/lib/api/client';
import { useAuth } from '@/lib/auth';
import { brand } from '@/lib/brand';
import { useTheme } from '@/lib/theme/provider';

type Mode = 'login' | 'register';

const SOCIAL_PROVIDERS = [
  { id: 'apple', label: 'Apple', icon: 'logo-apple' as const, iconColor: undefined },
  { id: 'google', label: 'Google', icon: 'logo-google' as const, iconColor: '#4285F4' },
  { id: 'facebook', label: 'Facebook', icon: 'logo-facebook' as const, iconColor: '#1877F2' },
];

export default function WelcomeScreen() {
  const auth = useAuth();
  const { colors, type, mode: appearance } = useTheme();
  const [mode, setMode] = useState<Mode>('login');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [problem, setProblem] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [socialNotice, setSocialNotice] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  if (auth.status === 'loading') {
    return <SplashGate notice="Opening" />;
  }
  if (auth.status === 'ready') {
    return <Redirect href="/today" />;
  }

  const switchMode = (next: Mode) => {
    setMode(next);
    setProblem(null);
    setNotice(null);
    setSocialNotice(null);
    setConfirmPassword('');
  };

  const submit = () => {
    if (saving) {
      return;
    }
    setProblem(null);
    setNotice(null);
    setSocialNotice(null);
    if (password.length < 8) {
      setProblem('Password must be at least 8 characters.');
      return;
    }
    if (mode === 'register' && confirmPassword !== password) {
      setProblem('Passwords do not match.');
      return;
    }
    setSaving(true);
    const action = mode === 'register' ? auth.register(email, password) : auth.login(email, password);
    void action
      .catch((error: unknown) => {
        if (error instanceof ApiError && error.code === 'PASSWORD_SETUP_REQUIRED') {
          switchMode('register');
          setNotice('This email already exists. Create a password to keep your family data.');
          return;
        }
        setProblem(error instanceof Error ? error.message : 'Something went wrong. Please try again.');
      })
      .finally(() => setSaving(false));
  };

  return (
    <Screen
      edges={['top', 'left', 'right', 'bottom']}
      kicker={mode === 'login' ? 'Sign in' : 'Create account'}
      notice={brand.tagline}
    >
      <BrandMark />
      <Text style={type.kicker}>{brand.longName}</Text>
      <View style={{ flexDirection: 'row', gap: 16, marginBottom: 4 }}>
        <Pressable onPress={() => switchMode('login')}>
          <Text style={[type.meta, { color: mode === 'login' ? colors.text : colors.textMuted }]}>Sign in</Text>
        </Pressable>
        <Pressable onPress={() => switchMode('register')}>
          <Text style={[type.meta, { color: mode === 'register' ? colors.text : colors.textMuted }]}>
            Create account
          </Text>
        </Pressable>
      </View>

      <Text style={type.body}>
        {mode === 'login'
          ? 'Use the email and password for your parent account.'
          : 'Create a parent account with an email and password. If someone invited you, use the email they invited.'}
      </Text>

      <Field
        label="Email"
        value={email}
        onChangeText={setEmail}
        inputMode="email"
        icon="mail"
        placeholder="you@example.com"
        returnKeyType="next"
      />
      <Field
        label="Password"
        value={password}
        onChangeText={setPassword}
        placeholder="At least 8 characters"
        secureTextEntry
        icon="lock"
        returnKeyType={mode === 'register' ? 'next' : 'go'}
        onSubmitEditing={mode === 'login' ? submit : undefined}
      />
      {mode === 'register' ? (
        <Field
          label="Confirm password"
          value={confirmPassword}
          onChangeText={setConfirmPassword}
          placeholder="Type the password again"
          secureTextEntry
          icon="lock"
          returnKeyType="go"
          onSubmitEditing={submit}
        />
      ) : null}

      {notice ? <Text style={type.meta}>{notice}</Text> : null}
      {problem || auth.problem ? <Text style={type.meta}>{problem ?? auth.problem}</Text> : null}

      <Button
        label={saving ? 'Please wait' : mode === 'login' ? 'Sign in' : 'Create account'}
        icon="arrow-right"
        iconPosition="right"
        disabled={saving}
        onPress={submit}
      />

      <View style={{ flexDirection: 'row', alignItems: 'center', gap: 12, marginTop: 8 }}>
        <View style={{ flex: 1, height: 1, backgroundColor: colors.fieldBorder }} />
        <Text style={[type.meta, { color: colors.textMuted }]}>or continue with</Text>
        <View style={{ flex: 1, height: 1, backgroundColor: colors.fieldBorder }} />
      </View>

      <View style={{ gap: 10 }}>
        {SOCIAL_PROVIDERS.map((provider) => (
          <Pressable
            key={provider.id}
            accessibilityRole="button"
            accessibilityLabel={`Continue with ${provider.label}`}
            accessibilityHint={`${provider.label} sign-in coming soon`}
            onPress={() =>
              setSocialNotice(`${provider.label} sign-in is coming soon. Use email and password for now.`)
            }
            style={({ pressed }) => ({
              minHeight: 48,
              flexDirection: 'row',
              alignItems: 'center',
              paddingVertical: 13,
              paddingHorizontal: 18,
              borderWidth: 1,
              borderRadius: 999,
              borderColor: colors.fieldBorder,
              backgroundColor: appearance === 'dark' ? colors.field : '#FFFFFF',
              opacity: pressed ? 0.85 : 1,
            })}
          >
            <View style={{ width: 24, alignItems: 'center', justifyContent: 'center' }}>
              <Ionicons name={provider.icon} size={20} color={provider.iconColor ?? colors.text} />
            </View>
            <Text
              style={[type.meta, { flex: 1, color: colors.text, textAlign: 'center', fontWeight: '600' }]}
              numberOfLines={1}
            >
              Continue with {provider.label}
            </Text>
            <View style={{ width: 24 }} />
          </Pressable>
        ))}
      </View>

      {socialNotice ? <Text style={[type.meta, { color: colors.textMuted }]}>{socialNotice}</Text> : null}
    </Screen>
  );
}
