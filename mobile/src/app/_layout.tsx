import { Stack } from 'expo-router';
import Head from 'expo-router/head';
import * as SplashScreen from 'expo-splash-screen';
import { StatusBar } from 'expo-status-bar';
import { useEffect } from 'react';

import { AuthProvider } from '@/lib/auth';
import { brand } from '@/lib/brand';
import { FamilyProvider } from '@/lib/family';
import { ThemeProvider, useTheme } from '@/lib/theme/provider';
import '../global.css';

SplashScreen.preventAutoHideAsync();

export default function RootLayout() {
  return (
    <ThemeProvider>
      <AuthProvider>
        <FamilyProvider>
          <RootStack />
        </FamilyProvider>
      </AuthProvider>
    </ThemeProvider>
  );
}

function RootStack() {
  const { colors, fontsReady, mode } = useTheme();
  useEffect(() => {
    if (fontsReady) {
      SplashScreen.hideAsync().catch(() => undefined);
    }
  }, [fontsReady]);

  return (
    <>
      <Head>
        <title>{brand.shortName}</title>
        <meta name="description" content={brand.description} />
        <meta property="og:site_name" content={brand.shortName} />
        <meta property="og:description" content={brand.description} />
        <meta name="theme-color" content={colors.background} />
      </Head>
      <StatusBar style={mode === 'dark' ? 'light' : 'dark'} />
      <Stack
        screenOptions={{
          headerShown: false,
          animation: 'none',
          contentStyle: { backgroundColor: colors.background },
        }}
      />
    </>
  );
}
