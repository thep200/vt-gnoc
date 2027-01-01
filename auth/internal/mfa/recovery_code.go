package mfa

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
)

const (
	recoveryCodeCount = 6
)

func GenerateRecoveryCodes() (plain []string, hashed []string, err error) {
	plain = make([]string, 0, recoveryCodeCount)
	hashed = make([]string, 0, recoveryCodeCount)

	for len(plain) < recoveryCodeCount {
		b := make([]byte, 4)
		if _, err := rand.Read(b); err != nil {
			return nil, nil, err
		}
		raw := hex.EncodeToString(b)
		code := fmt.Sprintf("%s-%s", raw[:4], raw[4:])
		if slices.Contains(plain, code) {
			continue
		}

		plain = append(plain, code)
		hashed = append(hashed, HashRecoveryCode(code))
	}
	return plain, hashed, nil
}

func HashRecoveryCode(code string) string {
	clean := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
	sum := sha256.Sum256([]byte(clean))
	return hex.EncodeToString(sum[:])
}
