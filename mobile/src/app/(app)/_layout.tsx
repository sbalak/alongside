import { Feather } from '@expo/vector-icons';
import { Redirect, Tabs, usePathname, useRouter } from 'expo-router';
import { View } from 'react-native';

import { ChildSwitcher } from '@/components/switcher';
import { SplashGate } from '@/components/splash-gate';
import { useAuth } from '@/lib/auth';
import { useFamily } from '@/lib/family';
import { uiFont } from '@/lib/theme';
import { useTheme } from '@/lib/theme/provider';

export const unstable_settings = {
  anchor: 'today',
};

export default function AppLayout() {
  const auth = useAuth();
  const family = useFamily();
  const pathname = usePathname();
  const router = useRouter();
  const { colors } = useTheme();

  if (auth.status === 'loading') {
    return <SplashGate notice="Opening" />;
  }
  if (auth.status !== 'ready') {
    return <Redirect href="/" />;
  }
  if (
    family.status === 'ready' &&
    family.children.length === 0 &&
    pathname !== '/children/new' &&
    pathname !== '/settings'
  ) {
    return <Redirect href={'/children/new' as never} />;
  }

  return (
    <View style={{ flex: 1, backgroundColor: colors.background }}>
      <ChildSwitcher />
      <Tabs
        backBehavior="initialRoute"
        screenOptions={{
          headerShown: false,
          tabBarActiveTintColor: colors.text,
          tabBarInactiveTintColor: colors.textMuted,
          tabBarStyle: {
            backgroundColor: colors.background,
            borderTopColor: colors.divider,
            borderTopWidth: 1,
            elevation: 0,
            shadowOpacity: 0,
            height: 68,
            paddingTop: 4,
            paddingBottom: 6,
          },
          tabBarItemStyle: {
            paddingVertical: 4,
            justifyContent: 'center',
            alignItems: 'center',
          },
          tabBarIconStyle: {
            height: 22,
            width: 22,
          },
          tabBarLabelStyle: {
            fontFamily: uiFont,
            fontSize: 13,
            lineHeight: 18,
            flexShrink: 0,
            marginTop: 2,
            marginBottom: 0,
          },
        }}
      >
        <Tabs.Screen
          name="today"
          options={{
            title: 'Today',
            tabBarIcon: ({ color, size }) => (
              <Feather name="sun" size={Math.min(size, 20)} color={typeof color === 'string' ? color : colors.text} />
            ),
          }}
        />
        <Tabs.Screen
          name="journey"
          options={{
            title: 'Journey',
            tabBarIcon: ({ color, size }) => (
              <Feather
                name="book-open"
                size={Math.min(size, 20)}
                color={typeof color === 'string' ? color : colors.text}
              />
            ),
          }}
        />
        <Tabs.Screen
          name="children"
          listeners={{
            // Nested profile/interests/rhythm stay mounted; always land on the list.
            tabPress: (event) => {
              if (pathname === '/children' || pathname === '/children/') {
                return;
              }
              event.preventDefault();
              router.navigate('/children' as never);
            },
          }}
          options={{
            title: 'Children',
            href: '/children',
            tabBarIcon: ({ color, size }) => (
              <Feather name="users" size={Math.min(size, 20)} color={typeof color === 'string' ? color : colors.text} />
            ),
          }}
        />
        <Tabs.Screen
          name="settings"
          options={{
            title: 'Settings',
            tabBarIcon: ({ color, size }) => (
              <Feather
                name="sliders"
                size={Math.min(size, 20)}
                color={typeof color === 'string' ? color : colors.text}
              />
            ),
          }}
        />
      </Tabs>
    </View>
  );
}
