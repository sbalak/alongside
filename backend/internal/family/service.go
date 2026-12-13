package family

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/sbalak/alongside/backend/internal/age"

	_ "time/tzdata"
)

const (
	sessionLength    = 30 * 24 * time.Hour
	magicLinkLength  = 15 * time.Minute
	maxInterests     = 40
	bcryptCost       = 12
	minPasswordRunes = 8
	maxPasswordBytes = 72
)

// Precomputed bcrypt hash used only to keep login timing similar when an email is unknown.
var dummyPasswordHash = mustHashPassword("alongside-dummy-password-value")

// Service applies family rules. It does not trust a family id from the client.
type Service struct {
	store Store
	now   func() time.Time
}

// NewService returns a service that uses the current time.
func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now}
}

// Register creates a password account (or upgrades a legacy password-less row) and opens a session.
func (s *Service) Register(ctx context.Context, email, password, timeZone string) (string, Parent, error) {
	email, err := cleanEmail(email)
	if err != nil {
		return "", Parent{}, err
	}
	if err := validatePassword(password); err != nil {
		return "", Parent{}, err
	}
	timeZone, err = cleanTimeZone(timeZone)
	if err != nil {
		return "", Parent{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", Parent{}, err
	}
	now := s.now().UTC()
	parent, err := s.store.RegisterParentWithPassword(ctx, email, string(hash), timeZone, now)
	if err != nil {
		return "", Parent{}, err
	}
	return s.openSession(ctx, parent)
}

// Login verifies email/password and opens a session.
func (s *Service) Login(ctx context.Context, email, password, timeZone string) (string, Parent, error) {
	email, err := cleanEmail(email)
	if err != nil {
		return "", Parent{}, err
	}
	if err := validatePassword(password); err != nil {
		return "", Parent{}, ValidationError{Message: "Email or password is incorrect."}
	}
	parent, passwordHash, err := s.store.ParentCredentialsByEmail(ctx, email)
	if err != nil {
		_ = bcrypt.CompareHashAndPassword([]byte(dummyPasswordHash), []byte(password))
		return "", Parent{}, ValidationError{Message: "Email or password is incorrect."}
	}
	if strings.TrimSpace(passwordHash) == "" {
		return "", Parent{}, ErrPasswordSetupRequired
	}
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		return "", Parent{}, ValidationError{Message: "Email or password is incorrect."}
	}
	now := s.now().UTC()
	if _, err := s.store.AcceptPendingInviteForUser(ctx, parent.ID, parent.Email, now); err != nil {
		return "", Parent{}, err
	}
	parent, err = s.store.ParentByID(ctx, parent.ID)
	if err != nil {
		return "", Parent{}, err
	}
	if strings.TrimSpace(timeZone) != "" {
		if zone, zoneErr := cleanTimeZone(timeZone); zoneErr == nil && zone != parent.TimeZone {
			_ = s.store.UpdateFamily(ctx, parent.FamilyID, nil, zone, s.now().UTC())
			parent.TimeZone = zone
		}
	}
	return s.openSession(ctx, parent)
}

func (s *Service) openSession(ctx context.Context, parent Parent) (string, Parent, error) {
	token, hash, err := newToken()
	if err != nil {
		return "", Parent{}, err
	}
	now := s.now().UTC()
	if err := s.store.SaveSession(ctx, parent.ID, hash, now, now.Add(sessionLength)); err != nil {
		return "", Parent{}, err
	}
	return token, parent, nil
}

func validatePassword(password string) error {
	if utf8.RuneCountInString(password) < minPasswordRunes {
		return ValidationError{Message: "Password must be at least 8 characters."}
	}
	if len(password) > maxPasswordBytes {
		return ValidationError{Message: "Password must be at most 72 bytes."}
	}
	return nil
}

func mustHashPassword(password string) string {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		panic(err)
	}
	return string(hash)
}

// IssueMagicLink creates a one-time sign-in token for email.
// The raw token is returned once; only its hash is stored.
func (s *Service) IssueMagicLink(ctx context.Context, email, timeZone string) (string, error) {
	email, err := cleanEmail(email)
	if err != nil {
		return "", err
	}
	timeZone, err = cleanTimeZone(timeZone)
	if err != nil {
		return "", err
	}
	token, hash, err := newToken()
	if err != nil {
		return "", err
	}
	now := s.now().UTC()
	if err := s.store.SaveMagicLink(ctx, MagicLink{
		ID:        newID(),
		Email:     email,
		TokenHash: hash,
		TimeZone:  timeZone,
		CreatedAt: now,
		ExpiresAt: now.Add(magicLinkLength),
	}); err != nil {
		return "", err
	}
	return token, nil
}

// CompleteMagicLink consumes a one-time token, ensures the parent exists, and opens a session.
func (s *Service) CompleteMagicLink(ctx context.Context, rawToken string) (string, Parent, error) {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return "", Parent{}, ErrUnauthenticated
	}
	now := s.now().UTC()
	link, err := s.store.ConsumeMagicLink(ctx, hashToken(rawToken), now)
	if err != nil {
		return "", Parent{}, ErrUnauthenticated
	}
	parent, err := s.store.EnsureParent(ctx, link.Email, "", link.TimeZone, now)
	if err != nil {
		return "", Parent{}, err
	}
	token, hash, err := newToken()
	if err != nil {
		return "", Parent{}, err
	}
	if err := s.store.SaveSession(ctx, parent.ID, hash, now, now.Add(sessionLength)); err != nil {
		return "", Parent{}, err
	}
	return token, parent, nil
}

// BeginDevSession finds or creates a parent and returns a new session token.
// The token is shown once. Only its hash is stored.
func (s *Service) BeginDevSession(ctx context.Context, email, displayName, timeZone string) (string, Parent, error) {
	email, err := cleanEmail(email)
	if err != nil {
		return "", Parent{}, err
	}
	displayName, err = cleanOptional(displayName, 150, "A name can be at most 150 characters.")
	if err != nil {
		return "", Parent{}, err
	}
	timeZone, err = cleanTimeZone(timeZone)
	if err != nil {
		return "", Parent{}, err
	}
	now := s.now().UTC()
	parent, err := s.store.EnsureParent(ctx, email, displayName, timeZone, now)
	if err != nil {
		return "", Parent{}, err
	}
	token, hash, err := newToken()
	if err != nil {
		return "", Parent{}, err
	}
	if err := s.store.SaveSession(ctx, parent.ID, hash, now, now.Add(sessionLength)); err != nil {
		return "", Parent{}, err
	}
	return token, parent, nil
}

// EndSession removes the session for this token.
func (s *Service) EndSession(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.store.DeleteSession(ctx, hashToken(token))
}

// ParentFromToken loads the parent for a session token.
func (s *Service) ParentFromToken(ctx context.Context, token string) (Parent, error) {
	if token == "" {
		return Parent{}, ErrUnauthenticated
	}
	parent, err := s.store.ParentBySession(ctx, hashToken(token), s.now().UTC())
	if err != nil {
		return Parent{}, ErrUnauthenticated
	}
	return parent, nil
}

// CurrentParent loads the signed-in parent by id.
func (s *Service) CurrentParent(ctx context.Context, userID string) (Parent, error) {
	parent, err := s.store.ParentByID(ctx, userID)
	if err != nil {
		return Parent{}, ErrUnauthenticated
	}
	return parent, nil
}

// UpdateFamily changes the signed-in parent's family.
func (s *Service) UpdateFamily(ctx context.Context, userID string, name *string, timeZone string) (Parent, error) {
	parent, err := s.ownedParent(ctx, userID)
	if err != nil {
		return Parent{}, err
	}
	var cleanedName *string
	if name != nil {
		value, err := cleanOptional(*name, 150, "A family name can be at most 150 characters.")
		if err != nil {
			return Parent{}, err
		}
		cleanedName = &value
	}
	zone := parent.TimeZone
	if strings.TrimSpace(timeZone) != "" {
		zone, err = cleanTimeZone(timeZone)
		if err != nil {
			return Parent{}, err
		}
	}
	if err := s.store.UpdateFamily(ctx, parent.FamilyID, cleanedName, zone, s.now().UTC()); err != nil {
		return Parent{}, err
	}
	return s.store.ParentByID(ctx, userID)
}

// ListChildren returns the active children in the signed-in parent's family.
func (s *Service) ListChildren(ctx context.Context, userID string) ([]Child, error) {
	parent, err := s.ownedParent(ctx, userID)
	if err != nil {
		return nil, err
	}
	children, err := s.store.ListChildren(ctx, parent.FamilyID)
	if err != nil {
		return nil, err
	}
	for i := range children {
		s.decorate(&children[i], parent.TimeZone)
	}
	return children, nil
}

// GetChild returns one child after checking family membership.
func (s *Service) GetChild(ctx context.Context, userID, childID string) (Child, error) {
	parent, child, err := s.ownedChild(ctx, userID, childID)
	if err != nil {
		return Child{}, err
	}
	s.decorate(&child, parent.TimeZone)
	return child, nil
}

// CreateChild adds a child to the signed-in parent's family.
func (s *Service) CreateChild(ctx context.Context, userID string, input ChildInput) (Child, error) {
	parent, err := s.ownedParent(ctx, userID)
	if err != nil {
		return Child{}, err
	}
	child, err := s.validatedChild(parent, Child{}, input, true)
	if err != nil {
		return Child{}, err
	}
	child.ID = newID()
	child.FamilyID = parent.FamilyID
	child.IsActive = true
	if err := s.store.InsertChild(ctx, child, s.now().UTC()); err != nil {
		return Child{}, err
	}
	s.decorate(&child, parent.TimeZone)
	return child, nil
}

// UpdateChild edits a child in the signed-in parent's family.
func (s *Service) UpdateChild(ctx context.Context, userID, childID string, input ChildInput) (Child, error) {
	parent, current, err := s.ownedChild(ctx, userID, childID)
	if err != nil {
		return Child{}, err
	}
	child, err := s.validatedChild(parent, current, input, false)
	if err != nil {
		return Child{}, err
	}
	if err := s.store.UpdateChild(ctx, child, s.now().UTC()); err != nil {
		return Child{}, err
	}
	s.decorate(&child, parent.TimeZone)
	return child, nil
}

// ListInterests returns interests for a child in the signed-in parent's family.
func (s *Service) ListInterests(ctx context.Context, userID, childID string) ([]Interest, error) {
	if _, _, err := s.ownedChild(ctx, userID, childID); err != nil {
		return nil, err
	}
	return s.store.ListInterests(ctx, childID)
}

// AddInterest adds or reactivates an interest on a child in this family.
func (s *Service) AddInterest(ctx context.Context, userID, childID, name string) (Interest, error) {
	if _, _, err := s.ownedChild(ctx, userID, childID); err != nil {
		return Interest{}, err
	}
	display, normalized, err := cleanInterest(name)
	if err != nil {
		return Interest{}, err
	}
	existing, err := s.store.ListInterests(ctx, childID)
	if err != nil {
		return Interest{}, err
	}
	for _, interest := range existing {
		if normalizeInterest(interest.Name) == normalized {
			interest.Name = display
			interest.IsActive = true
			if err := s.store.UpdateInterest(ctx, interest, normalized); err != nil {
				return Interest{}, err
			}
			return interest, nil
		}
	}
	active := 0
	for _, interest := range existing {
		if interest.IsActive {
			active++
		}
	}
	if active >= maxInterests {
		return Interest{}, ValidationError{Message: "This child already has 40 interests."}
	}
	interest := Interest{ID: newID(), ChildID: childID, Name: display, IsActive: true}
	if err := s.store.InsertInterest(ctx, interest, normalized, s.now().UTC()); err != nil {
		return Interest{}, err
	}
	return interest, nil
}

// UpdateInterest changes the label or active flag for an interest in this family.
func (s *Service) UpdateInterest(ctx context.Context, userID, childID, interestID string, name *string, active *bool) (Interest, error) {
	if _, _, err := s.ownedChild(ctx, userID, childID); err != nil {
		return Interest{}, err
	}
	interest, err := s.store.InterestByID(ctx, interestID)
	if err != nil || interest.ChildID != childID {
		return Interest{}, ErrNotFound
	}
	normalized := normalizeInterest(interest.Name)
	if name != nil {
		display, next, err := cleanInterest(*name)
		if err != nil {
			return Interest{}, err
		}
		existing, err := s.store.ListInterests(ctx, childID)
		if err != nil {
			return Interest{}, err
		}
		for _, other := range existing {
			if other.ID != interest.ID && normalizeInterest(other.Name) == next {
				return Interest{}, ValidationError{Message: "This child already has that interest."}
			}
		}
		interest.Name = display
		normalized = next
	}
	if active != nil {
		interest.IsActive = *active
	}
	if err := s.store.UpdateInterest(ctx, interest, normalized); err != nil {
		return Interest{}, err
	}
	return interest, nil
}

// DeactivateInterest keeps the interest and stops using it.
func (s *Service) DeactivateInterest(ctx context.Context, userID, childID, interestID string) error {
	active := false
	_, err := s.UpdateInterest(ctx, userID, childID, interestID, nil, &active)
	return err
}

func (s *Service) ownedParent(ctx context.Context, userID string) (Parent, error) {
	if !validID(userID) {
		return Parent{}, ErrUnauthenticated
	}
	parent, err := s.store.ParentByID(ctx, userID)
	if err != nil {
		return Parent{}, ErrUnauthenticated
	}
	return parent, nil
}

func (s *Service) ownedChild(ctx context.Context, userID, childID string) (Parent, Child, error) {
	parent, err := s.ownedParent(ctx, userID)
	if err != nil {
		return Parent{}, Child{}, err
	}
	if !validID(childID) {
		return Parent{}, Child{}, ErrNotFound
	}
	child, err := s.store.ChildByID(ctx, childID)
	if err != nil || child.FamilyID != parent.FamilyID {
		return Parent{}, Child{}, ErrNotFound
	}
	return parent, child, nil
}

func (s *Service) validatedChild(parent Parent, current Child, input ChildInput, creating bool) (Child, error) {
	name := current.Name
	if creating || input.Name != "" {
		var err error
		name, err = cleanRequired(input.Name, 100, "Enter the child's name.", "A name can be at most 100 characters.")
		if err != nil {
			return Child{}, err
		}
	}
	dob := current.DateOfBirth
	if creating || input.DateOfBirth != "" {
		dob = strings.TrimSpace(input.DateOfBirth)
		if _, err := time.Parse("2006-01-02", dob); err != nil {
			return Child{}, ValidationError{Message: "Enter the date of birth as YYYY-MM-DD."}
		}
		today := s.today(parent.TimeZone)
		if _, _, ok := age.Window(dob, today); !ok {
			parsed, _ := time.Parse("2006-01-02", dob)
			if parsed.After(today) {
				return Child{}, ValidationError{Message: "The date of birth is in the future."}
			}
			return Child{}, ValidationError{Message: "A child here is from the third birthday until the eighteenth."}
		}
	}
	gender := current.Gender
	if creating || input.GenderSet {
		var err error
		gender, err = cleanGender(input.Gender)
		if err != nil {
			return Child{}, err
		}
	}
	active := current.IsActive
	if creating {
		active = true
	} else if input.IsActiveSet {
		active = input.IsActive
	}
	current.Name = name
	current.DateOfBirth = dob
	current.Gender = gender
	current.IsActive = active
	return current, nil
}

func (s *Service) decorate(child *Child, timeZone string) {
	label, years, ok := age.Window(child.DateOfBirth, s.today(timeZone))
	child.AgeYears = years
	if ok {
		child.AgeWindow = label
	} else {
		child.AgeWindow = ""
	}
}

func (s *Service) today(timeZone string) time.Time {
	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		loc = time.UTC
	}
	local := s.now().In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}

func cleanEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	local, domain, ok := strings.Cut(email, "@")
	if !ok || local == "" || domain == "" || strings.ContainsAny(email, " \t\r\n") || strings.Contains(domain, "@") || len(email) > 320 {
		return "", ValidationError{Message: "Enter an email address."}
	}
	return email, nil
}

func cleanTimeZone(zone string) (string, error) {
	zone = strings.TrimSpace(zone)
	if zone == "" {
		zone = "UTC"
	}
	if _, err := time.LoadLocation(zone); err != nil {
		return "", ValidationError{Message: "Enter a timezone such as Asia/Kolkata."}
	}
	return zone, nil
}

func cleanRequired(value string, max int, empty, tooLong string) (string, error) {
	value = strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
	if value == "" {
		return "", ValidationError{Message: empty}
	}
	if utf8.RuneCountInString(value) > max {
		return "", ValidationError{Message: tooLong}
	}
	return value, nil
}

func cleanOptional(value string, max int, tooLong string) (string, error) {
	value = strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
	if utf8.RuneCountInString(value) > max {
		return "", ValidationError{Message: tooLong}
	}
	return value, nil
}

func cleanGender(value string) (string, error) {
	value = strings.TrimSpace(value)
	switch value {
	case "", "not_specified":
		return "", nil
	case "male", "female", "other", "prefer_not_to_say":
		return value, nil
	default:
		return "", ValidationError{Message: "Choose a gender from the list, or leave it unset."}
	}
}

func cleanInterest(name string) (string, string, error) {
	display, err := cleanRequired(name, 100, "Enter an interest.", "An interest can be at most 100 characters.")
	if err != nil {
		return "", "", err
	}
	return display, strings.ToLower(display), nil
}

func normalizeInterest(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(name)), " "))
}

func newToken() (string, []byte, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", nil, err
	}
	token := hexEncode(raw[:])
	sum := hashToken(token)
	return token, sum, nil
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func hexEncode(value []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, len(value)*2)
	for i, b := range value {
		out[i*2] = digits[b>>4]
		out[i*2+1] = digits[b&0x0f]
	}
	return string(out)
}

func newID() string {
	var raw [16]byte
	_, _ = rand.Read(raw[:])
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	encoded := hexEncode(raw[:])
	return encoded[0:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:32]
}

func validID(id string) bool {
	if len(id) != 36 {
		return false
	}
	for i := 0; i < len(id); i++ {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if id[i] != '-' {
				return false
			}
			continue
		}
		c := id[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}
