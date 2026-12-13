package family

import (
	"context"
	"time"
)

// NewMemoryStore returns an in-memory store for tests.
func NewMemoryStore() Store {
	return newMemory()
}

type memoryStore struct {
	parents    map[string]Parent
	byEmail    map[string]string
	passwords  map[string]string
	sessions   map[string]sessionRow
	magicLinks map[string]magicLinkRow
	invites    map[string]ParentInvite
	inviteHash map[string][]byte
	children   map[string]Child
	interests  map[string]Interest
	normalized map[string]string
	rhythm     map[string][]RhythmSlot
}

type magicLinkRow struct {
	link     MagicLink
	consumed bool
}

type sessionRow struct {
	userID  string
	expires time.Time
}

func newMemory() *memoryStore {
	return &memoryStore{
		parents:    map[string]Parent{},
		byEmail:    map[string]string{},
		passwords:  map[string]string{},
		sessions:   map[string]sessionRow{},
		magicLinks: map[string]magicLinkRow{},
		invites:    map[string]ParentInvite{},
		inviteHash: map[string][]byte{},
		children:   map[string]Child{},
		interests:  map[string]Interest{},
		normalized: map[string]string{},
		rhythm:     map[string][]RhythmSlot{},
	}
}

func (m *memoryStore) EnsureParent(ctx context.Context, email, displayName, timeZone string, now time.Time) (Parent, error) {
	if id, ok := m.byEmail[email]; ok {
		parent := m.parents[id]
		if displayName != "" {
			parent.DisplayName = displayName
			m.parents[id] = parent
		}
		if parent.FamilyID == "" {
			m.attachFamily(parent.ID, email, timeZone, now)
			parent = m.parents[parent.ID]
		}
		return parent, nil
	}
	parent := Parent{
		ID: newID(), Email: email, DisplayName: displayName, TimeZone: timeZone,
	}
	m.parents[parent.ID] = parent
	m.byEmail[email] = parent.ID
	m.attachFamily(parent.ID, email, timeZone, now)
	return m.parents[parent.ID], nil
}

func (m *memoryStore) attachFamily(userID, email, timeZone string, now time.Time) {
	parent := m.parents[userID]
	for _, invite := range m.invites {
		if invite.Email == email && invite.AcceptedAt == nil && invite.ExpiresAt.After(now) {
			parent.FamilyID = invite.FamilyID
			parent.Role = invite.Role
			if parent.Role == "" {
				parent.Role = "parent"
			}
			parent.TimeZone = timeZone
			accepted := now
			invite.AcceptedAt = &accepted
			invite.AcceptedUserID = userID
			m.invites[invite.ID] = invite
			m.parents[userID] = parent
			return
		}
	}
	parent.FamilyID = newID()
	parent.Role = "owner"
	parent.TimeZone = timeZone
	m.parents[userID] = parent
}

func (m *memoryStore) ParentByID(ctx context.Context, userID string) (Parent, error) {
	parent, ok := m.parents[userID]
	if !ok {
		return Parent{}, ErrNotFound
	}
	return parent, nil
}

func (m *memoryStore) ParentCredentialsByEmail(_ context.Context, email string) (Parent, string, error) {
	id, ok := m.byEmail[email]
	if !ok {
		return Parent{}, "", ErrNotFound
	}
	return m.parents[id], m.passwords[id], nil
}

func (m *memoryStore) RegisterParentWithPassword(ctx context.Context, email, passwordHash, timeZone string, now time.Time) (Parent, error) {
	if id, ok := m.byEmail[email]; ok {
		if m.passwords[id] != "" {
			return Parent{}, ErrConflict
		}
		m.passwords[id] = passwordHash
		parent := m.parents[id]
		if parent.FamilyID == "" {
			m.attachFamily(id, email, timeZone, now)
		}
		return m.parents[id], nil
	}
	parent, err := m.EnsureParent(ctx, email, "", timeZone, now)
	if err != nil {
		return Parent{}, err
	}
	m.passwords[parent.ID] = passwordHash
	return parent, nil
}

func (m *memoryStore) SaveSession(ctx context.Context, userID string, tokenHash []byte, now, expires time.Time) error {
	m.sessions[string(tokenHash)] = sessionRow{userID: userID, expires: expires}
	return nil
}

func (m *memoryStore) DeleteSession(ctx context.Context, tokenHash []byte) error {
	delete(m.sessions, string(tokenHash))
	return nil
}

func (m *memoryStore) ParentBySession(ctx context.Context, tokenHash []byte, now time.Time) (Parent, error) {
	row, ok := m.sessions[string(tokenHash)]
	if !ok || !row.expires.After(now) {
		return Parent{}, ErrUnauthenticated
	}
	return m.ParentByID(ctx, row.userID)
}

func (m *memoryStore) SaveMagicLink(_ context.Context, link MagicLink) error {
	m.magicLinks[string(link.TokenHash)] = magicLinkRow{link: link}
	return nil
}

func (m *memoryStore) ConsumeMagicLink(_ context.Context, tokenHash []byte, now time.Time) (MagicLink, error) {
	row, ok := m.magicLinks[string(tokenHash)]
	if !ok || row.consumed || !row.link.ExpiresAt.After(now) {
		return MagicLink{}, ErrUnauthenticated
	}
	row.consumed = true
	m.magicLinks[string(tokenHash)] = row
	return row.link, nil
}

func (m *memoryStore) UpdateFamily(ctx context.Context, familyID string, name *string, timeZone string, now time.Time) error {
	for id, parent := range m.parents {
		if parent.FamilyID == familyID {
			if name != nil {
				parent.FamilyName = *name
			}
			parent.TimeZone = timeZone
			m.parents[id] = parent
		}
	}
	return nil
}

func (m *memoryStore) ListChildren(ctx context.Context, familyID string) ([]Child, error) {
	var children []Child
	for _, child := range m.children {
		if child.FamilyID == familyID && child.IsActive {
			children = append(children, child)
		}
	}
	return children, nil
}

func (m *memoryStore) ChildByID(ctx context.Context, childID string) (Child, error) {
	child, ok := m.children[childID]
	if !ok {
		return Child{}, ErrNotFound
	}
	return child, nil
}

func (m *memoryStore) InsertChild(ctx context.Context, child Child, now time.Time) error {
	m.children[child.ID] = child
	return nil
}

func (m *memoryStore) UpdateChild(ctx context.Context, child Child, now time.Time) error {
	if _, ok := m.children[child.ID]; !ok {
		return ErrNotFound
	}
	m.children[child.ID] = child
	return nil
}

func (m *memoryStore) ListInterests(ctx context.Context, childID string) ([]Interest, error) {
	var interests []Interest
	for _, interest := range m.interests {
		if interest.ChildID == childID {
			interests = append(interests, interest)
		}
	}
	return interests, nil
}

func (m *memoryStore) InterestByID(ctx context.Context, interestID string) (Interest, error) {
	interest, ok := m.interests[interestID]
	if !ok {
		return Interest{}, ErrNotFound
	}
	return interest, nil
}

func (m *memoryStore) InsertInterest(ctx context.Context, interest Interest, normalized string, now time.Time) error {
	m.interests[interest.ID] = interest
	m.normalized[interest.ID] = normalized
	return nil
}

func (m *memoryStore) UpdateInterest(ctx context.Context, interest Interest, normalized string) error {
	if _, ok := m.interests[interest.ID]; !ok {
		return ErrNotFound
	}
	m.interests[interest.ID] = interest
	m.normalized[interest.ID] = normalized
	return nil
}

func (m *memoryStore) ListRhythmSlots(ctx context.Context, childID string) ([]RhythmSlot, error) {
	stored := m.rhythm[childID]
	out := make([]RhythmSlot, len(stored))
	for i, slot := range stored {
		copySlot := slot
		if slot.PinnedWeekday != nil {
			day := *slot.PinnedWeekday
			copySlot.PinnedWeekday = &day
		}
		out[i] = copySlot
	}
	return out, nil
}

func (m *memoryStore) ReplaceRhythmSlots(ctx context.Context, childID string, slots []RhythmSlot, now time.Time) error {
	out := make([]RhythmSlot, len(slots))
	for i, slot := range slots {
		copySlot := slot
		if slot.PinnedWeekday != nil {
			day := *slot.PinnedWeekday
			copySlot.PinnedWeekday = &day
		}
		out[i] = copySlot
	}
	m.rhythm[childID] = out
	return nil
}

func (m *memoryStore) MemberRole(_ context.Context, familyID, userID string) (string, error) {
	parent, ok := m.parents[userID]
	if !ok || parent.FamilyID != familyID {
		return "", ErrNotFound
	}
	if parent.Role == "" {
		return "owner", nil
	}
	return parent.Role, nil
}

func (m *memoryStore) ListFamilyMembers(_ context.Context, familyID string) ([]FamilyMember, error) {
	var members []FamilyMember
	for _, parent := range m.parents {
		if parent.FamilyID != familyID {
			continue
		}
		role := parent.Role
		if role == "" {
			role = "owner"
		}
		members = append(members, FamilyMember{
			UserID: parent.ID, Email: parent.Email, DisplayName: parent.DisplayName, Role: role,
		})
	}
	return members, nil
}

func (m *memoryStore) CountChildrenInFamily(_ context.Context, familyID string) (int, error) {
	count := 0
	for _, child := range m.children {
		if child.FamilyID == familyID && child.IsActive {
			count++
		}
	}
	return count, nil
}

func (m *memoryStore) FindPendingInviteByEmail(_ context.Context, email string, now time.Time) (ParentInvite, error) {
	for _, invite := range m.invites {
		if invite.Email == email && invite.AcceptedAt == nil && invite.ExpiresAt.After(now) {
			return invite, nil
		}
	}
	return ParentInvite{}, ErrNotFound
}

func (m *memoryStore) InsertParentInvite(_ context.Context, invite ParentInvite, tokenHash []byte) error {
	m.invites[invite.ID] = invite
	m.inviteHash[invite.ID] = tokenHash
	return nil
}

func (m *memoryStore) ListFamilyInvites(_ context.Context, familyID string) ([]ParentInvite, error) {
	var invites []ParentInvite
	for _, invite := range m.invites {
		if invite.FamilyID == familyID {
			invites = append(invites, invite)
		}
	}
	return invites, nil
}

func (m *memoryStore) ParentInviteByID(_ context.Context, inviteID string) (ParentInvite, error) {
	invite, ok := m.invites[inviteID]
	if !ok {
		return ParentInvite{}, ErrNotFound
	}
	return invite, nil
}

func (m *memoryStore) DeletePendingInvite(_ context.Context, inviteID, familyID string) error {
	invite, ok := m.invites[inviteID]
	if !ok || invite.FamilyID != familyID || invite.AcceptedAt != nil {
		return ErrNotFound
	}
	delete(m.invites, inviteID)
	delete(m.inviteHash, inviteID)
	return nil
}

func (m *memoryStore) AcceptPendingInviteForUser(_ context.Context, userID, email string, now time.Time) (bool, error) {
	parent, ok := m.parents[userID]
	if !ok {
		return false, ErrNotFound
	}
	var pending *ParentInvite
	for id, invite := range m.invites {
		if invite.Email == email && invite.AcceptedAt == nil && invite.ExpiresAt.After(now) {
			copyInvite := invite
			copyInvite.ID = id
			pending = &copyInvite
			break
		}
	}
	if pending == nil {
		return false, nil
	}
	if parent.FamilyID == pending.FamilyID {
		return false, nil
	}
	if parent.FamilyID != "" {
		count := 0
		for _, child := range m.children {
			if child.FamilyID == parent.FamilyID && child.IsActive {
				count++
			}
		}
		if count > 0 {
			return false, ValidationError{Message: "This email already belongs to a family with children, so the invite cannot be accepted."}
		}
	}
	accepted := now
	pending.AcceptedAt = &accepted
	pending.AcceptedUserID = userID
	m.invites[pending.ID] = *pending
	parent.FamilyID = pending.FamilyID
	parent.Role = pending.Role
	if parent.Role == "" {
		parent.Role = "parent"
	}
	m.parents[userID] = parent
	return true, nil
}
