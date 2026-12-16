import { Platform, type TextStyle } from 'react-native';

/**
 * Warm paper and ink. Chrome stays neutral; hue is reserved for status.
 */
export const lightColors = {
  background: '#F4F1EA',
  backgroundDeep: '#EBE6DC',
  text: '#1C1917',
  textMuted: '#6B6560',
  divider: '#D6D0C6',
  field: '#EBE6DC',
  fieldBorder: '#C9C2B6',
  accent: '#1C1917',
  accentText: '#F4F1EA',
  brandMark: '#1C1917',
} as const;

export const darkColors = {
  background: '#1C1917',
  backgroundDeep: '#141210',
  text: '#F4F1EA',
  textMuted: '#A39A90',
  divider: '#3F3832',
  field: '#2A2521',
  fieldBorder: '#4A433C',
  accent: '#F4F1EA',
  accentText: '#1C1917',
  brandMark: '#F4F1EA',
} as const;

export type Palette = {
  background: string;
  backgroundDeep: string;
  text: string;
  textMuted: string;
  divider: string;
  field: string;
  fieldBorder: string;
  accent: string;
  accentText: string;
  brandMark: string;
};

/** Bundled Literata faces — keep the reading family to these four for a calm hierarchy. */
export const fonts = {
  reading: 'Literata_400Regular',
  readingItalic: 'Literata_400Regular_Italic',
  readingMedium: 'Literata_600SemiBold',
  readingMediumItalic: 'Literata_600SemiBold_Italic',
} as const;

const fallbackSerif = Platform.select({
  ios: 'Georgia',
  android: 'serif',
  default: 'Georgia, "Iowan Old Style", Palatino, "Palatino Linotype", serif',
});

/** UI chrome (labels, controls, tab bar) — always sans; Literata stays for reading. */
export const sansFont = Platform.select({
  web: 'system-ui, -apple-system, "Segoe UI", sans-serif',
  default: undefined,
});

/** Alias for interactive surfaces — prefer this over ad-hoc light/dark face switching. */
export const uiFont = sansFont;

export function readingFamily(loaded: boolean) {
  return loaded ? fonts.reading : (fallbackSerif ?? 'serif');
}

export function readingItalicFamily(loaded: boolean) {
  return loaded ? fonts.readingItalic : (fallbackSerif ?? 'serif');
}

export function readingMediumFamily(loaded: boolean) {
  return loaded ? fonts.readingMedium : (fallbackSerif ?? 'serif');
}

/**
 * Tight scale on purpose: display (brand) → title → body → label → meta.
 * Avoid hero vs caption extremes; meta stays readable (≥13).
 */
export function buildType(
  colors: Palette,
  serif: string,
  serifItalic: string = serif,
  serifMedium: string = serif,
) {
  return {
    display: {
      fontFamily: serif,
      fontSize: 40,
      lineHeight: 44,
      letterSpacing: -1.1,
      fontWeight: '400',
      color: colors.text,
    },
    title: {
      fontFamily: serif,
      fontSize: 26,
      lineHeight: 32,
      letterSpacing: -0.3,
      fontWeight: '400',
      color: colors.text,
    },
    body: {
      fontFamily: serif,
      fontSize: 17,
      lineHeight: 26,
      color: colors.text,
    },
    bodyItalic: {
      fontFamily: serifItalic,
      fontSize: 17,
      lineHeight: 26,
      fontStyle: 'italic',
      color: colors.text,
    },
    /** Opening question / pull-quote — one step above body, not a second page title. */
    quote: {
      fontFamily: serifItalic,
      fontSize: 22,
      lineHeight: 30,
      fontStyle: 'italic',
      letterSpacing: -0.3,
      color: colors.text,
    },
    emphasis: {
      fontFamily: serifMedium,
      fontSize: 17,
      lineHeight: 26,
      fontWeight: '600',
      color: colors.text,
    },
    label: {
      fontFamily: sansFont,
      fontSize: 13,
      lineHeight: 18,
      letterSpacing: 0.5,
      fontWeight: '600',
      color: colors.textMuted,
    },
    meta: {
      fontFamily: sansFont,
      fontSize: 14,
      lineHeight: 20,
      color: colors.textMuted,
    },
    kicker: {
      fontFamily: sansFont,
      fontSize: 13,
      lineHeight: 18,
      letterSpacing: 0.2,
      color: colors.textMuted,
    },
  } as const satisfies Record<string, TextStyle>;
}

export const layout = {
  maxWidth: 640,
  horizontalPadding: 24,
} as const;

export type AppearancePreference = 'system' | 'light' | 'dark';
