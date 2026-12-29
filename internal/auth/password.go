// Package auth hashes passwords, mints tokens and limits login attempts.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"sync"

	"golang.org/x/crypto/argon2"
)

const (
	argonTime    = 3
	argonMemory  = 32 << 10 // KiB
	argonThreads = 1
	keyLen       = 32

	// MinPassword and MaxPassword bound accepted passwords.
	MinPassword = 12
	MaxPassword = 256
)

// hashing is serialized so parallel logins cannot exhaust memory.
var hashing sync.Mutex

func derive(password string, salt []byte, t, m uint32, p uint8) []byte {
	hashing.Lock()
	defer hashing.Unlock()
	// The working memory goes back to the system now, not at some later collection.
	defer debug.FreeOSMemory()
	return argon2.IDKey([]byte(password), salt, t, m, p, keyLen)
}

// HashPassword returns an argon2id hash in PHC format.
func HashPassword(password string) (string, error) {
	if len(password) < MinPassword || len(password) > MaxPassword {
		return "", fmt.Errorf("password must have %d to %d characters", MinPassword, MaxPassword)
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	enc := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemory, argonTime, argonThreads,
		enc(salt), enc(derive(password, salt, argonTime, argonMemory, argonThreads))), nil
}

// VerifyPassword compares password against a PHC hash in constant time.
func VerifyPassword(hash, password string) (bool, error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errors.New("unsupported password hash")
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false, err
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, err
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, err
	}
	if len(password) > MaxPassword {
		return false, nil
	}
	return subtle.ConstantTimeCompare(want, derive(password, salt, t, m, p)) == 1, nil
}

// NewToken returns a random 256-bit token and the hash to store.
func NewToken() (string, []byte, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	token := "psn_" + base64.RawURLEncoding.EncodeToString(b)
	return token, HashToken(token), nil
}

// HashToken is enough for high-entropy tokens.
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
