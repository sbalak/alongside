import { useRouter } from 'expo-router';

import { ChildForm } from '@/components/child-form';
import { Screen } from '@/components/screen';
import { useFamily } from '@/lib/family';

export default function NewChildScreen() {
  const family = useFamily();
  const router = useRouter();
  const first = family.children.length === 0;

  return (
    <Screen title={first ? 'Add a child' : 'Another child'}>
      <ChildForm
        submitLabel="Save"
        onSubmit={async (value) => {
          const child = await family.createChild(value);
          router.replace(`/children/${child.id}/interests` as never);
        }}
      />
    </Screen>
  );
}
