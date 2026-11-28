// Package argon2id hashes and verifies the passwords of members with Argon2id, in the PHC string format.
package argon2id

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// The parameters of OWASP ASVS 5.0, Appendix C: 19 MiB, 2 iterations and 1 degree of parallelism.
const (
	memoryKiB   = 19 * 1024
	iterations  = 2
	parallelism = 1
	saltBytes   = 16
	keyBytes    = 32
)

var errNotAHash = errors.New("the value is not an Argon2id PHC string")

type Hasher struct{}

// Hash gives $argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>, with base64 that has no padding.
func (Hasher) Hash(password string) (string, error) {
	salt := make([]byte, saltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("make the salt: %w", err)
	}

	return encode(memoryKiB, iterations, parallelism, salt, password), nil
}

func encode(memory uint32, time uint32, threads uint8, salt []byte, password string) string {
	key := argon2.IDKey([]byte(password), salt, time, memory, threads, keyBytes)

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, memory, time, threads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key))
}

// Verify uses the parameters of the hash, so that a hash with earlier parameters still verifies.
func Verify(hash, password string) (bool, error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return false, errNotAHash
	}

	var (
		memory, time uint32
		threads      uint8
	)

	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil {
		return false, errNotAHash
	}

	salt, err := base64.RawStdEncoding.Strict().DecodeString(parts[4])
	if err != nil {
		return false, errNotAHash
	}

	key, err := base64.RawStdEncoding.Strict().DecodeString(parts[5])
	if err != nil || len(key) == 0 {
		return false, errNotAHash
	}

	got := argon2.IDKey([]byte(password), salt, time, memory, threads, uint32(len(key))) //nolint:gosec // G115: a key has 32 bytes.

	return subtle.ConstantTimeCompare(got, key) == 1, nil
}
