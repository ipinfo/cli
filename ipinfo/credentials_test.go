package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/zalando/go-keyring"
)

// setupCredentials isolates the config dir, the system keychain and the global
// config for one test.
func setupCredentials(t *testing.T) string {
	t.Helper()

	confDir := isolateConfigDir(t)
	t.Setenv(tokenEnvVar, "")
	keyring.MockInit()

	saved := gConfig
	gConfig = NewConfig()
	t.Cleanup(func() { gConfig = saved })

	return confDir
}

func readConfigFile(t *testing.T, confDir string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(confDir, "config.json"))
	if err != nil {
		t.Fatalf("read config: %v", err)
	}

	return string(data)
}

func TestResolveTokenOrder(t *testing.T) {
	setupCredentials(t)

	if _, _, err := storeToken("keyring-token", false); err != nil {
		t.Fatalf("storeToken: %v", err)
	}
	tok, src, err := resolveToken("")
	assert.NoError(t, err)
	assert.Equal(t, "keyring-token", tok)
	assert.Equal(t, tokenSourceKeyring, src)

	// A plain-text token in the config file wins over the keychain.
	gConfig.Token = "config-token"
	tok, src, err = resolveToken("")
	assert.NoError(t, err)
	assert.Equal(t, "config-token", tok)
	assert.Equal(t, tokenSourceConfig, src)

	t.Setenv(tokenEnvVar, " env-token\n")
	tok, src, err = resolveToken("")
	assert.NoError(t, err)
	assert.Equal(t, "env-token", tok)
	assert.Equal(t, tokenSourceEnv, src)

	tok, src, err = resolveToken("flag-token")
	assert.NoError(t, err)
	assert.Equal(t, "flag-token", tok)
	assert.Equal(t, tokenSourceFlag, src)
}

func TestResolveTokenWithoutAnyToken(t *testing.T) {
	setupCredentials(t)

	tok, src, err := resolveToken("")
	assert.NoError(t, err)
	assert.Empty(t, tok)
	assert.Equal(t, tokenSourceNone, src)
}

// Users who never stored a token in the keychain must never have it touched.
func TestResolveTokenSkipsKeyringWhenNothingStoredThere(t *testing.T) {
	setupCredentials(t)
	keyring.MockInitWithError(errors.New("keychain must not be called"))

	tok, src, err := resolveToken("")
	assert.NoError(t, err)
	assert.Empty(t, tok)
	assert.Equal(t, tokenSourceNone, src)
}

func TestResolveTokenReportsKeyringErrors(t *testing.T) {
	setupCredentials(t)
	gConfig.TokenInKeyring = true
	keyring.MockInitWithError(errors.New("keychain is locked"))

	tok, _, err := resolveToken("")
	assert.Empty(t, tok)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "keychain is locked")
		assert.Contains(t, err.Error(), tokenEnvVar)
	}
}

func TestStoreTokenUsesKeyring(t *testing.T) {
	confDir := setupCredentials(t)

	src, keyringErr, err := storeToken("secret-in-keyring", false)
	assert.NoError(t, err)
	assert.NoError(t, keyringErr)
	assert.Equal(t, tokenSourceKeyring, src)
	assert.Equal(t, tokenSourceKeyring, storedTokenSource())

	stored, err := keyring.Get(keyringService, keyringUser)
	assert.NoError(t, err)
	assert.Equal(t, "secret-in-keyring", stored)

	assert.Empty(t, gConfig.Token)
	assert.True(t, gConfig.TokenInKeyring)
	assert.NotContains(t, readConfigFile(t, confDir), "secret-in-keyring")
}

func TestStoreTokenFallsBackToConfigFile(t *testing.T) {
	confDir := setupCredentials(t)
	keyring.MockInitWithError(errors.New("no keychain here"))

	src, keyringErr, err := storeToken("secret-in-file", false)
	assert.NoError(t, err)
	assert.EqualError(t, keyringErr, "no keychain here")
	assert.Equal(t, tokenSourceConfig, src)

	assert.Equal(t, "secret-in-file", gConfig.Token)
	assert.False(t, gConfig.TokenInKeyring)
	assert.Contains(t, readConfigFile(t, confDir), "secret-in-file")
}

func TestStoreTokenInsecureSkipsKeyring(t *testing.T) {
	setupCredentials(t)

	src, keyringErr, err := storeToken("plain-secret", true)
	assert.NoError(t, err)
	assert.NoError(t, keyringErr)
	assert.Equal(t, tokenSourceConfig, src)

	_, err = keyring.Get(keyringService, keyringUser)
	assert.ErrorIs(t, err, keyring.ErrNotFound)
}

// Moving to plain text must not leave the old token in the keychain.
func TestStoreTokenInsecureRemovesKeyringCopy(t *testing.T) {
	setupCredentials(t)

	if _, _, err := storeToken("old-secret", false); err != nil {
		t.Fatalf("storeToken: %v", err)
	}
	if _, _, err := storeToken("new-secret", true); err != nil {
		t.Fatalf("storeToken: %v", err)
	}

	_, err := keyring.Get(keyringService, keyringUser)
	assert.ErrorIs(t, err, keyring.ErrNotFound)

	tok, src, err := resolveToken("")
	assert.NoError(t, err)
	assert.Equal(t, "new-secret", tok)
	assert.Equal(t, tokenSourceConfig, src)
}

func TestDeleteToken(t *testing.T) {
	confDir := setupCredentials(t)

	if _, _, err := storeToken("secret", false); err != nil {
		t.Fatalf("storeToken: %v", err)
	}
	gConfig.Token = "plain-secret"

	assert.NoError(t, deleteToken())

	_, err := keyring.Get(keyringService, keyringUser)
	assert.ErrorIs(t, err, keyring.ErrNotFound)
	assert.Equal(t, tokenSourceNone, storedTokenSource())
	assert.False(t, strings.Contains(readConfigFile(t, confDir), "secret"))
}

func TestDeleteTokenWithoutStoredToken(t *testing.T) {
	setupCredentials(t)
	keyring.MockInitWithError(errors.New("keychain must not be called"))

	assert.NoError(t, deleteToken())
}

// The config file can hold the API token, so it must not be readable by
// other users, including when an older version created it world-readable.
func TestSaveConfigIsPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes don't apply on Windows")
	}

	confDir := setupCredentials(t)
	path := filepath.Join(confDir, "config.json")
	if err := os.WriteFile(path, []byte("{}"), 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	assert.NoError(t, SaveConfig(gConfig))

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat config: %v", err)
	}
	assert.Equal(t, os.FileMode(0600), info.Mode().Perm())

	leftovers, err := filepath.Glob(filepath.Join(confDir, "config-*.json"))
	assert.NoError(t, err)
	assert.Empty(t, leftovers)
}
