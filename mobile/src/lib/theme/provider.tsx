import {
  Literata_400Regular,
  Literata_400Regular_Italic,
  Literata_600SemiBold,
  Literata_600SemiBold_Italic,
  useFonts,
} from '@expo-google-fonts/literata';
import AsyncStorage from '@react-native-async-storage/async-storage';
import * as SystemUI from 'expo-system-ui';
import {
  createContext,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react';
import { Platform, useColorScheme } from 'react-native';

import {
  buildType,
  darkColors,
  lightColors,
  readingFamily,
  readingItalicFamily,
  readingMediumFamily,
  type AppearancePreference,
  type Palette,
} from '@/lib/theme';

const storageKey = 'appearance';

type ThemeValue = {
  colors: Palette;
  type: ReturnType<typeof buildType>;
  mode: 'light' | 'dark';
  preference: AppearancePreference;
  setPreference: (value: AppearancePreference) => void;
  fontsReady: boolean;
};

const ThemeContext = createContext<ThemeValue | null>(null);

export function ThemeProvider({ children }: { children: ReactNode }) {
  const system = useColorScheme();
  const [preference, setPreferenceState] = useState<AppearancePreference>('system');
  const [fontsLoaded, fontError] = useFonts({
    Literata_400Regular,
    Literata_400Regular_Italic,
    Literata_600SemiBold,
    Literata_600SemiBold_Italic,
  });
  const fontsReady = fontsLoaded || Boolean(fontError);
  const mode = preference === 'system' ? (system === 'dark' ? 'dark' : 'light') : preference;
  const colors = mode === 'dark' ? darkColors : lightColors;
  const type = useMemo(
    () =>
      buildType(
        colors,
        readingFamily(fontsLoaded),
        readingItalicFamily(fontsLoaded),
        readingMediumFamily(fontsLoaded),
      ),
    [colors, fontsLoaded],
  );

  useEffect(() => {
    AsyncStorage.getItem(storageKey)
      .then((value) => {
        if (value === 'light' || value === 'dark' || value === 'system') {
          setPreferenceState(value);
        }
      })
      .catch(() => undefined);
  }, []);

  useEffect(() => {
    SystemUI.setBackgroundColorAsync(colors.background).catch(() => undefined);
    if (Platform.OS === 'web') {
      document.documentElement.style.backgroundColor = colors.background;
      document.body.style.backgroundColor = colors.background;
    }
  }, [colors.background]);

  const value = useMemo<ThemeValue>(
    () => ({
      colors,
      type,
      mode,
      preference,
      fontsReady,
      setPreference(next) {
        setPreferenceState(next);
        AsyncStorage.setItem(storageKey, next).catch(() => undefined);
      },
    }),
    [colors, type, mode, preference, fontsReady],
  );

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useTheme() {
  const value = useContext(ThemeContext);
  if (!value) {
    throw new Error('useTheme must be used inside ThemeProvider');
  }
  return value;
}
