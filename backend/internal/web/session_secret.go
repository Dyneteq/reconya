package web

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// minSessionSecretLen is the shortest SESSION_SECRET accepted from the
// environment. Generated secrets are always sessionSecretBytes long.
const (
	minSessionSecretLen = 32
	sessionSecretBytes  = 32
)

// legacySessionSecret is the key every install shipped with before #146.
// Anyone can sign a session cookie with it, so it is never accepted.
const legacySessionSecret = "your-secret-key-here-replace-in-production"

// LoadSessionSecret returns the key that signs session cookies.
//
// SESSION_SECRET wins when set. Otherwise the key is read from keyPath, and
// generated there (32 random bytes, hex-encoded, mode 0600) on first run, so
// every install has its own key and sessions survive restarts.
func LoadSessionSecret(keyPath string) ([]byte, error) {
	if env := strings.TrimSpace(os.Getenv("SESSION_SECRET")); env != "" {
		if env == legacySessionSecret {
			return nil, errors.New("SESSION_SECRET is the old public default; remove it or set a random value")
		}
		if len(env) < minSessionSecretLen {
			return nil, fmt.Errorf("SESSION_SECRET must be at least %d characters", minSessionSecretLen)
		}
		return []byte(env), nil
	}

	data, err := os.ReadFile(keyPath)
	if err == nil {
		key := strings.TrimSpace(string(data))
		if len(key) >= minSessionSecretLen && key != legacySessionSecret {
			return []byte(key), nil
		}
		// Too short or the old default: replace it below.
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read session key %s: %w", keyPath, err)
	}

	buf := make([]byte, sessionSecretBytes)
	if _, err := rand.Read(buf); err != nil {
		return nil, fmt.Errorf("generate session key: %w", err)
	}
	key := hex.EncodeToString(buf)

	if err := os.MkdirAll(filepath.Dir(keyPath), 0o700); err != nil {
		return nil, fmt.Errorf("create session key directory: %w", err)
	}
	if err := os.WriteFile(keyPath, []byte(key+"\n"), 0o600); err != nil {
		return nil, fmt.Errorf("write session key %s: %w", keyPath, err)
	}
	// WriteFile keeps the mode of an existing file; tighten it in case an
	// older, weaker key file was world-readable.
	if err := os.Chmod(keyPath, 0o600); err != nil {
		return nil, fmt.Errorf("restrict session key %s: %w", keyPath, err)
	}
	return []byte(key), nil
}
