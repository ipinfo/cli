package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/ipinfo/cli/lib/iputil"
)

// global config.
var gConfig Config

type Config struct {
	CacheEnabled bool `json:"cache_enabled"`

	// Token is the API token, when it's stored in plain text.
	Token string `json:"token"`

	// TokenInKeyring is set when the API token is stored in the system
	// keychain instead. See credentials.go.
	TokenInKeyring bool `json:"token_in_keyring,omitempty"`

	OpenBrowser bool `json:"open_browser"`
}

// gets the global config directory, creating it if necessary.
func getConfigDir() (string, error) {
	cdir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	confDir := filepath.Join(cdir, "ipinfo")
	if err := os.MkdirAll(confDir, 0700); err != nil {
		return "", err
	}

	return confDir, nil
}

// returns the path to the config file.
func ConfigPath() (string, error) {
	confDir, err := getConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(confDir, "config.json"), nil
}

// returns the path to the token file.
//
// might be deleted in future release as `token` file is deprecated.
func TokenPath() (string, error) {
	confDir, err := getConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(confDir, "token"), nil
}

func InitConfig() error {
	configpath, err := ConfigPath()
	if err != nil {
		return err
	}

	// create default config if none yet.
	if !iputil.FileExists(configpath) {
		gConfig = NewConfig()

		tokenpath, err := TokenPath()
		if err != nil {
			return err
		}

		// if token exists, migrate it to the config file.
		if iputil.FileExists(tokenpath) {
			token, err := ReadTokenFile()
			if err != nil {
				return err
			}
			gConfig.Token = token

			// remove the existing token file
			if err := os.Remove(tokenpath); err != nil {
				return err
			}
		}
	} else {
		config, err := ReadConfig()
		if err != nil {
			return err
		}
		gConfig = config
	}

	if err := SaveConfig(gConfig); err != nil {
		return err
	}

	return nil
}

// returns a new, default config.
func NewConfig() Config {
	return Config{
		CacheEnabled:   true,
		Token:          "",
		TokenInKeyring: false,
		OpenBrowser:    true,
	}
}

// reads `token` file for migration of token to config file.
//
// might be deleted in future release as `token` file is deprecated.
func ReadTokenFile() (string, error) {
	path, err := TokenPath()
	if err != nil {
		return "", err
	}

	token, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return string(token), nil
}

// save the config to file.
//
// The file can hold the API token, so it's readable only by the user. It's
// written to a temporary file first and then renamed over the old one, so a
// failed write never leaves a truncated config behind.
func SaveConfig(config Config) error {
	configPath, err := ConfigPath()
	if err != nil {
		return err
	}

	jsonData, err := json.Marshal(config)
	if err != nil {
		return err
	}

	// os.CreateTemp creates the file with mode 0600.
	tmp, err := os.CreateTemp(filepath.Dir(configPath), "config-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(jsonData); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	return os.Rename(tmp.Name(), configPath)
}

// returns the values of config file.
func ReadConfig() (Config, error) {
	configPath, err := ConfigPath()
	if err != nil {
		return Config{}, err
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return Config{}, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, err
	}

	return config, nil
}
