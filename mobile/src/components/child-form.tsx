import { useState } from 'react';
import { Text, View } from 'react-native';

import { DatePickerField } from '@/components/date-picker-field';
import { Button, Choice, Field } from '@/components/form';
import { useTheme } from '@/lib/theme/provider';

const genders = [
  { value: '', label: 'Leave unset' },
  { value: 'female', label: 'Female' },
  { value: 'male', label: 'Male' },
  { value: 'other', label: 'Other' },
  { value: 'prefer_not_to_say', label: 'Prefer not to say' },
];

export function ChildForm({
  initialName = '',
  initialDate = '',
  initialGender = '',
  submitLabel,
  onSubmit,
}: {
  initialName?: string;
  initialDate?: string;
  initialGender?: string;
  submitLabel: string;
  onSubmit: (value: { name: string; dateOfBirth: string; gender: string }) => Promise<void>;
}) {
  const { type } = useTheme();
  const [name, setName] = useState(initialName);
  const [dateOfBirth, setDateOfBirth] = useState(initialDate);
  const [gender, setGender] = useState(initialGender);
  const [problem, setProblem] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  return (
    <View style={{ gap: 20 }}>
      <Field label="Name" value={name} onChangeText={setName} icon="user" placeholder="Child's name" />
      <DatePickerField
        label="Date of birth"
        value={dateOfBirth}
        onChange={setDateOfBirth}
        hint="Used to pick age-appropriate questions"
      />
      <View style={{ gap: 8 }}>
        <Text style={type.label}>Gender</Text>
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8 }}>
          {genders.map((choice) => (
            <Choice
              key={choice.label}
              label={choice.label}
              selected={gender === choice.value}
              onPress={() => setGender(choice.value)}
            />
          ))}
        </View>
      </View>
      {problem ? <Text style={type.meta}>{problem}</Text> : null}
      <Button
        label={saving ? 'Saving' : submitLabel}
        icon="check"
        disabled={saving}
        onPress={() => {
          if (!/^\d{4}-\d{2}-\d{2}$/.test(dateOfBirth.trim())) {
            setProblem('Choose the month, day, and year of birth.');
            return;
          }
          setSaving(true);
          setProblem(null);
          void onSubmit({ name: name.trim(), dateOfBirth: dateOfBirth.trim(), gender })
            .catch((error: unknown) => {
              setProblem(error instanceof Error ? error.message : 'Something went wrong. Please try again.');
            })
            .finally(() => setSaving(false));
        }}
      />
    </View>
  );
}
