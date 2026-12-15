package service

import (
	"context"
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/harlew-dev/lewbox/internal/db"
)

// legacyHash builds a hash the way Lewbox stored passwords before Argon2id.
func legacyHash(t *testing.T, password string) string {
	t.Helper()
	salt := []byte("0123456789abcdef")
	key, err := pbkdf2.Key(sha256.New, password, salt, legacyPasswordIterations, passwordKeyLength)
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", legacyPasswordIterations,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key))
}

func setStoredHash(t *testing.T, s *Service, userID, hash string) {
	t.Helper()
	if err := s.q.SetUserPassword(context.Background(), db.SetUserPasswordParams{PasswordHash: hash, ID: userID}); err != nil {
		t.Fatal(err)
	}
}

func storedHash(t *testing.T, s *Service, userID string) string {
	t.Helper()
	row, err := s.q.GetUserByID(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	return row.PasswordHash
}

// fillPasswordSlots makes every hashing slot busy until the test ends.
func fillPasswordSlots(t *testing.T) {
	t.Helper()
	saved := passwordWait
	passwordWait = 10 * time.Millisecond
	for range passwordConcurrency {
		passwordSlots <- struct{}{}
	}
	t.Cleanup(func() {
		passwordWait = saved
		for range passwordConcurrency {
			<-passwordSlots
		}
	})
}

// The cost in production, which TestMain lowers for every other test.
func TestPasswordParamsInHash(t *testing.T) {
	saved := passwordParams
	passwordParams = argon2Params{memory: 19456, time: 2, threads: 1}
	t.Cleanup(func() { passwordParams = saved })
	hash, err := hashPassword(context.Background(), testPassword)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("hash = %q", hash)
	}
}

// Signing in replaces a PBKDF2 hash, and an Argon2id hash that cost less than
// today's. A failed sign-in changes nothing.
func TestSignInRehashesOldPasswords(t *testing.T) {
	weak := passwordParams
	passwordParams.time = 2
	t.Cleanup(func() { passwordParams = weak })

	for name, old := range map[string]func() string{
		"pbkdf2": func() string { return legacyHash(t, testPassword) },
		"weak argon2id": func() string {
			strong := passwordParams
			passwordParams = weak
			defer func() { passwordParams = strong }()
			hash, err := hashPassword(context.Background(), testPassword)
			if err != nil {
				t.Fatal(err)
			}
			return hash
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := newTestService(t)
			u := createUser(t, s, "ada@example.com", false)
			before := old()
			setStoredHash(t, s, u.ID, before)

			_, err := s.Login(context.Background(), LoginRequest{Email: u.Email, Password: "not-" + testPassword})
			wantCode(t, err, CodeUnauthorized)
			if storedHash(t, s, u.ID) != before {
				t.Fatal("a failed sign-in changed the hash")
			}

			loginUser(t, s, u.Email, testPassword)
			after := storedHash(t, s, u.ID)
			if !strings.HasPrefix(after, "$argon2id$v=19$m=64,t=2,p=1$") {
				t.Fatalf("hash not upgraded: %q", after)
			}
			loginUser(t, s, u.Email, testPassword)
			if storedHash(t, s, u.ID) != after {
				t.Error("a current hash was replaced")
			}
		})
	}
}

// While a PBKDF2 hash is stored, a failed sign-in costs at least one PBKDF2
// key whichever kind of account the email has, or none. Otherwise the slow
// answers would be the accounts that have not signed in since the upgrade.
func TestSignInWorkDoesNotRevealOldAccounts(t *testing.T) {
	saved := legacyPasswordIterations
	legacyPasswordIterations = 100000
	t.Cleanup(func() { legacyPasswordIterations = saved })

	s := newTestService(t)
	old := createUser(t, s, "old@example.com", false)
	createUser(t, s, "new@example.com", false)

	var hash string
	cost := time.Hour
	for range 3 { // the fastest of three, so a busy machine can't inflate it
		start := time.Now()
		hash = legacyHash(t, testPassword)
		cost = min(cost, time.Since(start))
	}
	setStoredHash(t, s, old.ID, hash)

	for _, email := range []string{"old@example.com", "new@example.com", "nobody@example.com"} {
		start := time.Now()
		_, err := s.Login(context.Background(), LoginRequest{Email: email, Password: "not-" + testPassword})
		took := time.Since(start)
		wantCode(t, err, CodeUnauthorized)
		if took < cost/2 {
			t.Errorf("%s answered in %s; a PBKDF2 key takes %s", email, took, cost)
		}
	}
}

// With every hashing slot taken, a sign-in is refused the same way whether or
// not the email has an account, and nothing is recorded as a wrong password.
func TestSignInBusyDoesNotRevealAccounts(t *testing.T) {
	s := newTestService(t)
	createUser(t, s, "ada@example.com", false)
	fillPasswordSlots(t)

	_, known := s.Login(context.Background(), LoginRequest{Email: "ada@example.com", Password: testPassword})
	_, unknown := s.Login(context.Background(), LoginRequest{Email: "nobody@example.com", Password: testPassword})
	a, b := wantCode(t, known, CodeUnavailable), wantCode(t, unknown, CodeUnavailable)
	if a.Message != b.Message || fmt.Sprint(a.Details) != fmt.Sprint(b.Details) {
		t.Errorf("answers differ: %+v vs %+v", a, b)
	}
}

// Passwords of up to 256 bytes were allowed before, so their owners can still
// sign in. Anything longer is refused without taking a hashing slot.
func TestSignInPasswordLength(t *testing.T) {
	s := newTestService(t)
	u := createUser(t, s, "ada@example.com", false)
	long := strings.Repeat("a", passwordMaxVerifyBytes)
	setStoredHash(t, s, u.ID, legacyHash(t, long))
	loginUser(t, s, u.Email, long)

	fillPasswordSlots(t)
	for _, email := range []string{u.Email, "nobody@example.com"} {
		_, err := s.Login(context.Background(), LoginRequest{Email: email, Password: long + "a"})
		wantCode(t, err, CodeUnauthorized)
	}
}
