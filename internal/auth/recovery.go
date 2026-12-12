package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"strings"
)

const (
	recoveryCodeCount = 10
	// recoveryCodeLength gives 80 random bits, too many to guess even with a
	// copy of the hashes. That is why a fast hash is enough.
	recoveryCodeLength = 16
)

// newRecoveryCodes returns codes such as "ABCD-EFGH-IJKL-MNOP" and their hashes.
func newRecoveryCodes() (codes []string, hashes [][]byte) {
	for range recoveryCodeCount {
		raw := rand.Text()[:recoveryCodeLength]

		codes = append(codes, raw[:4]+"-"+raw[4:8]+"-"+raw[8:12]+"-"+raw[12:])
		hashes = append(hashes, hashRecoveryCode(raw))
	}

	return codes, hashes
}

// hashRecoveryCode ignores case, spaces and dashes, so typing a code back in is
// forgiving.
func hashRecoveryCode(code string) []byte {
	code = strings.NewReplacer("-", "", " ", "").Replace(strings.ToUpper(code))
	sum := sha256.Sum256([]byte(code))

	return sum[:]
}
