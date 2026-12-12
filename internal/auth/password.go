package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"

	"github.com/ifaisalabid1/cura-sathi/internal/validation"
)

// The OWASP baseline for Argon2id. It needs 19 MiB for each sign-in.
const (
	argonMemory  = 19 * 1024 // KiB
	argonTime    = 2
	argonThreads = 1
	argonSaltLen = 16
	argonKeyLen  = 32
)

const (
	minPasswordLength = 12
	maxPasswordLength = 128
)

const (
	maxPasswordJobs = 3
	passwordJobWait = 5 * time.Second
)

// ErrBusy means too many passwords are being checked at once.
var ErrBusy = errors.New("too many sign-ins at once")

var errMalformedHash = errors.New("malformed password hash")

func validatePassword(password string, errs validation.Errors) {
	errs.Required("password", password)
	errs.MinLength("password", password, minPasswordLength)
	errs.MaxLength("password", password, maxPasswordLength)
}

// passwordHasher limits how many hashes are computed at once, because each one
// needs a lot of memory.
type passwordHasher struct {
	slots chan struct{}
}

func newPasswordHasher() passwordHasher {
	return passwordHasher{slots: make(chan struct{}, maxPasswordJobs)}
}

func (h passwordHasher) acquire(ctx context.Context) (release func(), err error) {
	timer := time.NewTimer(passwordJobWait)
	defer timer.Stop()

	select {
	case h.slots <- struct{}{}:
		return func() { <-h.slots }, nil
	case <-timer.C:
		return nil, ErrBusy
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (h passwordHasher) hash(ctx context.Context, password string) (string, error) {
	release, err := h.acquire(ctx)
	if err != nil {
		return "", err
	}
	defer release()

	return hashPassword(password), nil
}

func (h passwordHasher) verify(ctx context.Context, password, hash string) (bool, error) {
	release, err := h.acquire(ctx)
	if err != nil {
		return false, err
	}
	defer release()

	return verifyPassword(password, hash)
}

// hashPassword returns an Argon2id hash in the standard PHC text format, which
// carries its own settings.
func hashPassword(password string) string {
	salt := make([]byte, argonSaltLen)
	_, _ = rand.Read(salt) // Never fails, see crypto/rand.

	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	)
}

// verifyPassword reports whether password matches hash. It uses the settings
// stored in hash, so old hashes keep working if the constants above change.
func verifyPassword(password, hash string) (bool, error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errMalformedHash
	}

	var (
		version        int
		memory, passes uint32
		threads        uint8
	)

	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errMalformedHash
	}

	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &passes, &threads); err != nil {
		return false, errMalformedHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, errMalformedHash
	}

	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) == 0 {
		return false, errMalformedHash
	}

	got := argon2.IDKey([]byte(password), salt, passes, memory, threads, uint32(len(want)))

	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
