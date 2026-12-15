package service

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	passwordMinLength = 12

	// passwordMaxBytes limits a new password. Accounts made before Argon2id
	// could choose up to passwordMaxVerifyBytes, so checking a password allows
	// that much and nobody is locked out.
	passwordMaxBytes       = 128
	passwordMaxVerifyBytes = 256

	passwordSaltLength = 16
	passwordKeyLength  = 32

	// legacyPasswordPrefix marks the PBKDF2 hashes Lewbox stored before
	// Argon2id. They still verify, and the next sign-in replaces them.
	legacyPasswordPrefix = "pbkdf2-sha256"

	// passwordConcurrency caps how many password hashes run at once in this
	// process: each Argon2id hash holds 19 MiB.
	passwordConcurrency = 4

	sessionTokenPrefix = "lbs_"
	sessionTokenBytes  = 32
	sessionLifetime    = 30 * 24 * time.Hour

	// Browser sessions are shorter than CLI tokens and end after a quiet
	// spell even when the absolute lifetime has not run out.
	webSessionLifetime = 7 * 24 * time.Hour
	webSessionIdle     = 12 * time.Hour
)

// argon2Params are the cost parameters of an Argon2id hash. They are stored
// in the hash, so they can be raised without breaking stored hashes.
type argon2Params struct {
	memory  uint32 // KiB
	time    uint32
	threads uint8
}

func (p argon2Params) String() string {
	return fmt.Sprintf("m=%d,t=%d,p=%d", p.memory, p.time, p.threads)
}

// These are variables so tests can lower them.
var (
	// passwordParams is the OWASP minimum for Argon2id. Before raising it,
	// make checkSignInPassword match the work of hashes at the old cost, as
	// it does for PBKDF2: they would otherwise answer faster than an unknown
	// email does.
	passwordParams = argon2Params{memory: 19456, time: 2, threads: 1}

	// legacyPasswordIterations is the cost of the PBKDF2 hashes still stored.
	legacyPasswordIterations = 600000

	// passwordWait is how long a request queues for a hashing slot.
	passwordWait = 2 * time.Second
)

// passwordSlots holds one token for every password hash now running.
var passwordSlots = make(chan struct{}, passwordConcurrency)

var errBadPasswordHash = errors.New("malformed password hash")

// validatePassword enforces the length limits on a new password.
func validatePassword(password string) error {
	if utf8.RuneCountInString(password) < passwordMinLength {
		return invalidField("password", "password must be at least %d characters", passwordMinLength)
	}
	if len(password) > passwordMaxBytes {
		return invalidField("password", "password must be at most %d bytes", passwordMaxBytes)
	}
	return nil
}

// withPasswordSlot runs fn while holding a hashing slot. When none comes free
// in time it refuses, with the same answer for every caller.
func withPasswordSlot(ctx context.Context, fn func()) error {
	timer := time.NewTimer(passwordWait)
	defer timer.Stop()
	select {
	case passwordSlots <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return &Error{
			Code:    CodeUnavailable,
			Message: "the server is busy; try again in a moment",
			Details: map[string]any{"retry_after_seconds": 2},
		}
	}
	defer func() { <-passwordSlots }()
	fn()
	return nil
}

// hashPassword returns an Argon2id hash as a PHC string.
func hashPassword(ctx context.Context, password string) (string, error) {
	salt := make([]byte, passwordSaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("read salt: %w", err)
	}
	params := passwordParams
	var key []byte
	if err := withPasswordSlot(ctx, func() {
		key = argon2.IDKey([]byte(password), salt, params.time, params.memory, params.threads, passwordKeyLength)
	}); err != nil {
		return "", err
	}
	return fmt.Sprintf("$argon2id$v=%d$%s$%s$%s",
		argon2.Version,
		params,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// verifyPassword checks password against an encoded hash, using the scheme and
// cost stored in it.
func verifyPassword(ctx context.Context, encoded, password string) (bool, error) {
	if isLegacyPasswordHash(encoded) {
		return verifyLegacyPassword(ctx, encoded, password)
	}
	params, salt, want, err := parseArgon2Hash(encoded)
	if err != nil {
		return false, err
	}
	var got []byte
	if err := withPasswordSlot(ctx, func() {
		got = argon2.IDKey([]byte(password), salt, params.time, params.memory, params.threads, uint32(len(want)))
	}); err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

// parseArgon2Hash reads a PHC string written by hashPassword.
func parseArgon2Hash(encoded string) (params argon2Params, salt, key []byte, err error) {
	fail := func() (argon2Params, []byte, []byte, error) {
		return argon2Params{}, nil, nil, errBadPasswordHash
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return fail()
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &params.memory, &params.time, &params.threads); err != nil {
		return fail()
	}
	// Sscanf ignores what follows the last number, and argon2 panics on a
	// zero cost.
	if params.String() != parts[3] || params.memory == 0 || params.time == 0 || params.threads == 0 {
		return fail()
	}
	// Far above anything hashPassword writes. A damaged row must not make a
	// sign-in allocate terabytes or run for hours.
	if params.memory > 1<<20 || params.time > 64 {
		return fail()
	}
	if salt, err = base64.RawStdEncoding.DecodeString(parts[4]); err != nil || len(salt) == 0 {
		return fail()
	}
	if key, err = base64.RawStdEncoding.DecodeString(parts[5]); err != nil || len(key) == 0 {
		return fail()
	}
	return params, salt, key, nil
}

func isLegacyPasswordHash(encoded string) bool {
	return strings.HasPrefix(encoded, legacyPasswordPrefix+"$")
}

// verifyLegacyPassword checks a PBKDF2-HMAC-SHA256 hash, which stores its
// iteration count: pbkdf2-sha256$<iterations>$<salt>$<key>.
func verifyLegacyPassword(ctx context.Context, encoded, password string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 {
		return false, errBadPasswordHash
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter <= 0 {
		return false, errBadPasswordHash
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil || len(salt) == 0 {
		return false, errBadPasswordHash
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil || len(want) == 0 {
		return false, errBadPasswordHash
	}
	got, err := legacyPasswordKey(ctx, password, salt, iter, len(want))
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

func legacyPasswordKey(ctx context.Context, password string, salt []byte, iter, length int) ([]byte, error) {
	var key []byte
	var keyErr error
	if err := withPasswordSlot(ctx, func() {
		key, keyErr = pbkdf2.Key(sha256.New, password, salt, iter, length)
	}); err != nil {
		return nil, err
	}
	if keyErr != nil {
		return nil, fmt.Errorf("hash password: %w", keyErr)
	}
	return key, nil
}

// checkSignInPassword checks password for a sign-in. An empty encoded means
// no such account: it does the same work and answers false.
//
// A PBKDF2 hash takes several times longer than an Argon2id one. So while any
// account still has one (legacyStored), every attempt does both, or the time
// taken would show which emails have an account.
func checkSignInPassword(ctx context.Context, encoded, password string, legacyStored bool) (bool, error) {
	var ok bool
	var err error
	if encoded == "" {
		_, err = hashPassword(ctx, password)
	} else {
		ok, err = verifyPassword(ctx, encoded, password)
	}
	if err != nil || !legacyStored {
		return ok, err
	}
	if isLegacyPasswordHash(encoded) {
		_, err = hashPassword(ctx, password)
	} else {
		_, err = legacyPasswordKey(ctx, password, make([]byte, passwordSaltLength), legacyPasswordIterations, passwordKeyLength)
	}
	return ok && err == nil, err
}

// passwordNeedsRehash reports whether an encoded hash is PBKDF2 or cost less
// than passwordParams, so a successful sign-in should store a new one.
func passwordNeedsRehash(encoded string) bool {
	if isLegacyPasswordHash(encoded) {
		return true
	}
	params, _, _, err := parseArgon2Hash(encoded)
	return err == nil && (params.memory < passwordParams.memory || params.time < passwordParams.time)
}

// newSessionToken returns a bearer token and the SHA-256 hex digest that is
// stored in the database.
func newSessionToken() (token, digest string, err error) {
	b := make([]byte, sessionTokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", "", fmt.Errorf("read token: %w", err)
	}
	token = sessionTokenPrefix + hex.EncodeToString(b)
	return token, tokenDigest(token), nil
}

// tokenDigest is the hex SHA-256 of a bearer token.
func tokenDigest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// validSessionToken reports whether token has the exact shape newSessionToken
// produces: lbs_ followed by 64 lowercase hex characters.
func validSessionToken(token string) bool {
	rest, ok := strings.CutPrefix(token, sessionTokenPrefix)
	if !ok || len(rest) != sessionTokenBytes*2 {
		return false
	}
	for _, c := range rest {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
