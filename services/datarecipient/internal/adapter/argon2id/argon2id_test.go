package argon2id_test

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/argon2"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/argon2id"
)

const password = "correct horse battery staple"

// Verifies: DR-0318
func TestTheHashIsArgon2idWith19MiB2IterationsParallelism1AndASaltOf16Bytes(t *testing.T) {
	hash, err := argon2id.Hasher{}.Hash(password)
	require.NoError(t, err)

	// 16 bytes of salt are 22 characters of base64 with no padding, and 32 bytes of key are 43.
	assert.Regexp(
		t,
		`^\$argon2id\$v=19\$m=19456,t=2,p=1\$[A-Za-z0-9+/]{22}\$[A-Za-z0-9+/]{43}$`,
		hash,
	)
	assert.NotContains(t, hash, password)

	other, err := argon2id.Hasher{}.Hash(password)
	require.NoError(t, err)
	assert.NotEqual(t, hash, other, "each hash has a random salt")
}

func TestAHashVerifiesOnlyItsPassword(t *testing.T) {
	hash, err := argon2id.Hasher{}.Hash(password)
	require.NoError(t, err)

	ok, err := argon2id.Hasher{}.Verify(hash, password)
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = argon2id.Hasher{}.Verify(hash, password+" ")
	require.NoError(t, err)
	assert.False(t, ok)
}

// A hash with parameters that are different from the current parameters.
// Verifies: DR-0319
func TestAHashWithOtherParametersStillVerifies(t *testing.T) {
	salt := []byte("somesalt-16bytes")
	key := argon2.IDKey([]byte(password), salt, 3, 4096, 1, 32)
	hash := "$argon2id$v=19$m=4096,t=3,p=1$" + base64.RawStdEncoding.EncodeToString(salt) + "$" +
		base64.RawStdEncoding.EncodeToString(key)

	ok, err := argon2id.Hasher{}.Verify(hash, password)

	require.NoError(t, err)
	assert.True(t, ok)
}

func TestAValueThatIsNotAHashIsAnError(t *testing.T) {
	for _, hash := range []string{
		"", "plain", "$argon2i$v=19$m=4096,t=3,p=1$c29tZXNhbHQ$aGFzaA", "$argon2id$v=19$m=x$c29tZXNhbHQ$aGFzaA",
	} {
		_, err := argon2id.Hasher{}.Verify(hash, password)

		assert.Error(t, err, hash)
	}
}
