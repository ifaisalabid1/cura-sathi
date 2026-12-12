package auth

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"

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

func validatePassword(password string, errs validation.Errors) {
	errs.Required("password", password)
	errs.MinLength("password", password, minPasswordLength)
	errs.MaxLength("password", password, maxPasswordLength)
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
