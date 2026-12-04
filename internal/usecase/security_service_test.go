package usecase

import (
	"context"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	"ticket-system/internal/domain"
)

type passwordPolicyRepository struct {
	domain.SecurityRepository
	users   []domain.User
	hashes  map[string]string
	created int
	updated int
}

func (r *passwordPolicyRepository) ListUsers(context.Context) ([]domain.User, error) {
	return r.users, nil
}

func (r *passwordPolicyRepository) FindUserByUsername(_ context.Context, username string) (domain.User, string, error) {
	for _, user := range r.users {
		if user.Username == username {
			return user, r.hashes[username], nil
		}
	}
	return domain.User{}, "", domain.ErrNotFound
}

func (r *passwordPolicyRepository) CreateUser(_ context.Context, input domain.UserInput, _ string) (domain.User, error) {
	r.created++
	return domain.User{Username: input.Username, DisplayName: input.DisplayName, Role: input.Role, Active: input.Active}, nil
}

func (r *passwordPolicyRepository) UpdateUser(_ context.Context, id uint, input domain.UserUpdate, _ string) (domain.User, error) {
	r.updated++
	return domain.User{ID: id, DisplayName: input.DisplayName, Role: input.Role, Active: input.Active}, nil
}

func TestVerifyTOTPMatchesRFC6238SixDigitCode(t *testing.T) {
	// RFC 6238's SHA-1 test secret produces 94287082 in eight-digit mode;
	// this application displays six digits, so the expected code is 287082.
	secret := "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	if !verifyTOTP(secret, "287082", time.Unix(59, 0).UTC()) {
		t.Fatal("expected the current RFC 6238 TOTP code to validate")
	}
	if verifyTOTP(secret, "000000", time.Unix(59, 0).UTC()) {
		t.Fatal("did not expect an incorrect TOTP code to validate")
	}
}

func TestPasswordHashSupportsLongPassphrases(t *testing.T) {
	password := strings.Repeat("correct-horse-battery-staple-", 20)
	if len(password) <= 72 {
		t.Fatal("test password must exceed bcrypt's 72-byte limit")
	}
	encoded, err := hashPassword(password)
	if err != nil {
		t.Fatalf("hashPassword() error = %v", err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$") {
		t.Fatalf("hashPassword() prefix = %q, want Argon2id", encoded[:min(len(encoded), 16)])
	}
	if !verifyPassword(encoded, password) {
		t.Fatal("verifyPassword() rejected the correct long passphrase")
	}
	if verifyPassword(encoded, password+"x") {
		t.Fatal("verifyPassword() accepted an incorrect passphrase")
	}
}

func TestPasswordVerificationSupportsExistingBcryptHashes(t *testing.T) {
	const password = "existing-password"
	encoded, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("GenerateFromPassword() error = %v", err)
	}
	if !verifyPassword(string(encoded), password) {
		t.Fatal("verifyPassword() rejected a legacy bcrypt hash")
	}
}

func TestProductionPasswordPolicyChecksStoredAccounts(t *testing.T) {
	defaultHash, err := hashPassword("admin")
	if err != nil {
		t.Fatalf("hashPassword(default) error = %v", err)
	}
	strongHash, err := hashPassword("a-long-unique-production-passphrase")
	if err != nil {
		t.Fatalf("hashPassword(strong) error = %v", err)
	}
	user := domain.User{ID: 1, Username: "admin", Role: RoleAdmin, Active: true}

	service := NewSecurityService(&passwordPolicyRepository{
		users: []domain.User{user}, hashes: map[string]string{"admin": defaultHash},
	})
	if err := service.ValidateProductionPasswords(context.Background()); err == nil {
		t.Fatal("expected production validation to reject a stored default password")
	}

	service = NewSecurityService(&passwordPolicyRepository{
		users: []domain.User{user}, hashes: map[string]string{"admin": strongHash},
	})
	if err := service.ValidateProductionPasswords(context.Background()); err != nil {
		t.Fatalf("ValidateProductionPasswords() rejected a strong stored password: %v", err)
	}
}

func TestProductionPasswordPolicyRejectsNewWeakPasswordsOnlyInProduction(t *testing.T) {
	repository := &passwordPolicyRepository{}
	service := NewSecurityService(repository)
	if err := service.validateNewPassword("admin"); err != nil {
		t.Fatalf("development mode should preserve the local password policy: %v", err)
	}
	service.RequireProductionPasswordPolicy()
	for _, password := range []string{"admin", "Admin", "short-password"} {
		if err := service.validateNewPassword(password); err != ErrProductionPasswordPolicy {
			t.Errorf("validateNewPassword(%q) = %v, want production password policy error", password, err)
		}
	}
	if err := service.validateNewPassword("a-long-unique-production-passphrase"); err != nil {
		t.Fatalf("production policy rejected a sufficiently long, non-default password: %v", err)
	}

	input := domain.UserInput{Username: "qa-agent", DisplayName: "QA Agent", Role: RoleAgent, Password: "admin"}
	if _, err := service.CreateUser(context.Background(), input); err != ErrProductionPasswordPolicy || repository.created != 0 {
		t.Fatalf("CreateUser() = %v (created=%d), want production policy rejection", err, repository.created)
	}
	input.Password = "a-long-unique-production-passphrase"
	if _, err := service.CreateUser(context.Background(), input); err != nil || repository.created != 1 {
		t.Fatalf("CreateUser(strong password) = %v (created=%d), want success", err, repository.created)
	}

	update := domain.UserUpdate{DisplayName: "QA Agent", Role: RoleAgent, Active: true, Password: "admin"}
	if _, err := service.UpdateUser(context.Background(), 1, update); err != ErrProductionPasswordPolicy || repository.updated != 0 {
		t.Fatalf("UpdateUser() = %v (updated=%d), want production policy rejection", err, repository.updated)
	}
}

func TestMFASecretEncryptionRoundTripsAndRejectsWrongKey(t *testing.T) {
	key := []byte("01234567890123456789012345678901")
	service := &SecurityService{mfaKey: key}
	ciphertext, err := service.encryptMFASecret("JBSWY3DPEHPK3PXP")
	if err != nil {
		t.Fatalf("encryptMFASecret() error = %v", err)
	}
	got, err := service.decryptMFASecret(ciphertext)
	if err != nil || got != "JBSWY3DPEHPK3PXP" {
		t.Fatalf("decryptMFASecret() = %q, %v; want original secret", got, err)
	}

	wrongKey := &SecurityService{mfaKey: []byte("11234567890123456789012345678901")}
	if _, err := wrongKey.decryptMFASecret(ciphertext); err == nil {
		t.Fatal("expected encrypted MFA secret to reject a different key")
	}
}
