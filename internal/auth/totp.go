package auth

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"image/png"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

const (
	totpIssuer     = "Cura Sathi"
	totpSecretSize = 20
	totpDigits     = 6
	totpPeriod     = 30 // Seconds.
	totpSkew       = 1  // Codes accepted either side of the current one.
	qrCodeSize     = 240
)

func newTOTPSecret() []byte {
	secret := make([]byte, totpSecretSize)
	_, _ = rand.Read(secret) // Never fails, see crypto/rand.

	return secret
}

func newTOTPKey(email string, secret []byte) (*otp.Key, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      totpIssuer,
		AccountName: email,
		Period:      totpPeriod,
		Secret:      secret,
		Digits:      otp.Digits(totpDigits),
		Algorithm:   otp.AlgorithmSHA1, // The only one every app supports.
	})
	if err != nil {
		return nil, fmt.Errorf("generate totp key: %w", err)
	}

	return key, nil
}

func qrCode(key *otp.Key) ([]byte, error) {
	img, err := key.Image(qrCodeSize, qrCodeSize)
	if err != nil {
		return nil, fmt.Errorf("draw qr code: %w", err)
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("encode qr code: %w", err)
	}

	return buf.Bytes(), nil
}

// matchTOTP finds the time step that code belongs to. The caller must refuse a
// step that was used before, because a code stays valid for over a minute.
func matchTOTP(key *otp.Key, code string, now time.Time) (step int64, ok bool, err error) {
	current := now.Unix() / totpPeriod

	for step := current - totpSkew; step <= current+totpSkew; step++ {
		want, err := totp.GenerateCodeCustom(key.Secret(), time.Unix(step*totpPeriod, 0), totp.ValidateOpts{
			Period:    totpPeriod,
			Digits:    key.Digits(),
			Algorithm: key.Algorithm(),
		})
		if err != nil {
			return 0, false, fmt.Errorf("generate totp code: %w", err)
		}

		if subtle.ConstantTimeCompare([]byte(code), []byte(want)) == 1 {
			return step, true, nil
		}
	}

	return 0, false, nil
}
