import { useLocalSearchParams, useRouter } from 'expo-router';
import { Text } from 'react-native';

import { ChildForm } from '@/components/child-form';
import { TextButton } from '@/components/form';
import { Screen } from '@/components/screen';
import { useFamily } from '@/lib/family';
import { useTheme } from '@/lib/theme/provider';

export default function ChildProfileScreen() {
  const { childId } = useLocalSearchParams<{ childId: string }>();
  const family = useFamily();
  const router = useRouter();
  const { type } = useTheme();
  const child = family.children.find((item) => item.id.toLowerCase() === childId?.toLowerCase());

  if (!child) {
    return (
      <Screen title="Child">
        <Text style={type.body}>That child is not in this family.</Text>
      </Screen>
    );
  }

  return (
    <Screen kicker="Profile" title={child.name}>
      <ChildForm
        initialName={child.name}
        initialDate={child.dateOfBirth}
        initialGender={child.gender ?? ''}
        submitLabel="Save"
        onSubmit={async (value) => {
          await family.updateChild(child.id, value);
        }}
      />
      <TextButton
        label="Interests"
        icon="compass"
        onPress={() => router.push(`/children/${child.id}/interests` as never)}
      />
      <TextButton
        label="Learning rhythm"
        icon="calendar"
        onPress={() => router.push(`/children/${child.id}/rhythm` as never)}
      />
    </Screen>
  );
}
