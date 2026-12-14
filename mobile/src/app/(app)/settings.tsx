import { useCallback, useEffect, useState } from 'react';
import { Text, View } from 'react-native';

import { Button, Choice, Field, type IconName, TextButton } from '@/components/form';
import { Screen } from '@/components/screen';
import { api, ApiError } from '@/lib/api/client';
import { useAuth, type FamilyMember, type ParentInvite } from '@/lib/auth';
import { useTheme } from '@/lib/theme/provider';
import type { AppearancePreference } from '@/lib/theme';

const appearances: { value: AppearancePreference; label: string; icon: IconName }[] = [
  { value: 'system', label: 'Match this device', icon: 'monitor' },
  { value: 'light', label: 'Light paper', icon: 'sun' },
  { value: 'dark', label: 'Dark paper', icon: 'moon' },
];

export default function SettingsScreen() {
  const auth = useAuth();
  const { preference, setPreference, colors, type } = useTheme();
  const isOwner = (auth.parent?.role ?? 'owner') === 'owner';

  const [members, setMembers] = useState<FamilyMember[]>([]);
  const [invites, setInvites] = useState<ParentInvite[]>([]);
  const [inviteEmail, setInviteEmail] = useState('');
  const [familyProblem, setFamilyProblem] = useState<string | null>(null);
  const [familyNotice, setFamilyNotice] = useState<string | null>(null);
  const [savingInvite, setSavingInvite] = useState(false);
  const [loadingFamily, setLoadingFamily] = useState(true);

  const loadFamily = useCallback(async () => {
    setLoadingFamily(true);
    setFamilyProblem(null);
    try {
      const [memberData, inviteData] = await Promise.all([
        api<{ members: FamilyMember[] }>('/family/members'),
        api<{ invites: ParentInvite[] }>('/family/invites'),
      ]);
      setMembers(memberData.members);
      setInvites(inviteData.invites);
    } catch (error) {
      setFamilyProblem(error instanceof Error ? error.message : 'Could not load family details.');
    } finally {
      setLoadingFamily(false);
    }
  }, []);

  useEffect(() => {
    let cancelled = false;
    void Promise.resolve().then(() => {
      if (!cancelled) {
        void loadFamily();
      }
    });
    return () => {
      cancelled = true;
    };
  }, [loadFamily]);

  const sendInvite = async () => {
    if (!inviteEmail.trim() || savingInvite) return;
    setSavingInvite(true);
    setFamilyProblem(null);
    setFamilyNotice(null);
    try {
      await api('/family/invites', { method: 'POST', body: { email: inviteEmail.trim() } });
      setInviteEmail('');
      setFamilyNotice('Invite saved. Ask them to create an account with that same email.');
      await loadFamily();
    } catch (error) {
      const message =
        error instanceof ApiError
          ? error.message
          : error instanceof Error
            ? error.message
            : 'Could not send that invite.';
      setFamilyProblem(message);
    } finally {
      setSavingInvite(false);
    }
  };

  const revokeInvite = async (inviteId: string) => {
    setFamilyProblem(null);
    setFamilyNotice(null);
    try {
      await api(`/family/invites/${inviteId}`, { method: 'DELETE' });
      setFamilyNotice('Invite revoked.');
      await loadFamily();
    } catch (error) {
      setFamilyProblem(error instanceof Error ? error.message : 'Could not revoke that invite.');
    }
  };

  const pendingInvites = invites.filter((invite) => invite.status === 'pending');

  return (
    <Screen kicker="Account" title="Settings" notice={auth.parent?.email ?? undefined}>
      <Text style={type.label}>Family</Text>
      {loadingFamily ? (
        <Text style={type.meta}>Loading family…</Text>
      ) : (
        <View style={{ gap: 12 }}>
          <Text style={type.body}>
            Co-parents share the same children, Today questions, and Journey. Invite by email — they join when they
            create an account with that address.
          </Text>
          {members.map((member) => (
            <View
              key={member.userId}
              style={{
                borderWidth: 1,
                borderColor: colors.divider,
                borderRadius: 10,
                paddingVertical: 12,
                paddingHorizontal: 14,
                gap: 2,
              }}
            >
              <Text style={type.emphasis}>{member.email}</Text>
              <Text style={type.meta}>
                {member.role === 'owner' ? 'Owner' : 'Co-parent'}
                {member.userId === auth.parent?.id ? ' · you' : ''}
              </Text>
            </View>
          ))}

          {isOwner ? (
            <View style={{ gap: 10 }}>
              <Field
                label="Invite co-parent email"
                value={inviteEmail}
                onChangeText={setInviteEmail}
                placeholder="them@example.com"
                inputMode="email"
                icon="mail"
              />
              <Button
                label={savingInvite ? 'Saving…' : 'Invite co-parent'}
                icon="user-plus"
                disabled={savingInvite || !inviteEmail.trim()}
                onPress={() => void sendInvite()}
              />
            </View>
          ) : (
            <Text style={type.meta}>Only the family owner can send invites.</Text>
          )}

          {pendingInvites.length > 0 ? (
            <View style={{ gap: 8 }}>
              <Text style={type.label}>Pending invites</Text>
              {pendingInvites.map((invite) => (
                <View
                  key={invite.id}
                  style={{
                    borderWidth: 1,
                    borderColor: colors.divider,
                    borderRadius: 10,
                    paddingVertical: 12,
                    paddingHorizontal: 14,
                    gap: 6,
                  }}
                >
                  <Text style={type.emphasis}>{invite.email}</Text>
                  <Text style={type.meta}>Waiting for them to register with this email.</Text>
                  {isOwner ? (
                    <TextButton label="Revoke" icon="x" muted onPress={() => void revokeInvite(invite.id)} />
                  ) : null}
                </View>
              ))}
            </View>
          ) : null}

          {familyNotice ? <Text style={type.meta}>{familyNotice}</Text> : null}
          {familyProblem ? <Text style={[type.meta, { color: colors.text }]}>{familyProblem}</Text> : null}
        </View>
      )}

      <Text style={type.label}>Appearance</Text>
      <Text style={type.body}>The page can follow the device, or stay on light or dark paper.</Text>
      <View style={{ gap: 10 }}>
        {appearances.map((choice) => (
          <Choice
            key={choice.value}
            label={choice.label}
            icon={choice.icon}
            fullWidth
            selected={preference === choice.value}
            onPress={() => setPreference(choice.value)}
          />
        ))}
      </View>
      <TextButton label="Sign out" icon="log-out" onPress={() => void auth.signOut()} />
    </Screen>
  );
}
