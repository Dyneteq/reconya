package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadSessionSecretGeneratesAndReusesKey(t *testing.T) {
	t.Setenv("SESSION_SECRET", "")
	path := filepath.Join(t.TempDir(), "data", "session.key")

	first, err := LoadSessionSecret(path)
	require.NoError(t, err)
	assert.Len(t, first, sessionSecretBytes*2)
	assert.NotEqual(t, legacySessionSecret, string(first))

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	second, err := LoadSessionSecret(path)
	require.NoError(t, err)
	assert.Equal(t, first, second, "the key must survive restarts")
}

func TestLoadSessionSecretIsUniquePerInstall(t *testing.T) {
	t.Setenv("SESSION_SECRET", "")
	a, err := LoadSessionSecret(filepath.Join(t.TempDir(), "session.key"))
	require.NoError(t, err)
	b, err := LoadSessionSecret(filepath.Join(t.TempDir(), "session.key"))
	require.NoError(t, err)
	assert.NotEqual(t, a, b)
}

func TestLoadSessionSecretReplacesWeakKeyFile(t *testing.T) {
	t.Setenv("SESSION_SECRET", "")
	for _, weak := range []string{legacySessionSecret, "short"} {
		path := filepath.Join(t.TempDir(), "session.key")
		require.NoError(t, os.WriteFile(path, []byte(weak), 0o644))

		key, err := LoadSessionSecret(path)
		require.NoError(t, err)
		assert.NotEqual(t, weak, string(key))

		info, err := os.Stat(path)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	}
}

func TestLoadSessionSecretFromEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.key")
	secret := strings.Repeat("k", minSessionSecretLen)
	t.Setenv("SESSION_SECRET", secret)

	key, err := LoadSessionSecret(path)
	require.NoError(t, err)
	assert.Equal(t, secret, string(key))
	_, err = os.Stat(path)
	assert.True(t, os.IsNotExist(err), "no key file is written when SESSION_SECRET is set")
}

func TestLoadSessionSecretRejectsBadEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.key")
	for _, bad := range []string{legacySessionSecret, "too-short"} {
		t.Setenv("SESSION_SECRET", bad)
		_, err := LoadSessionSecret(path)
		assert.Error(t, err, bad)
	}
}
