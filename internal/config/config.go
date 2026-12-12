package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Config holds the CLI configuration.
type Config struct {
	CurrentMerchantCode string             `json:"current_merchant_code,omitempty"`
	ActiveProfile       string             `json:"active_profile,omitempty"`
	Profiles            map[string]Profile `json:"profiles,omitempty"`
}

// Profile pairs a merchant with the name of its credential environment variable.
type Profile struct {
	MerchantCode string `json:"merchant_code"`
	APIKeyEnv    string `json:"api_key_env"`
}

// Dir returns the platform-specific SumUp configuration directory.
func Dir() (string, error) {
	var baseDir string
	var err error

	switch runtime.GOOS {
	case "windows":
		baseDir = os.Getenv("APPDATA")
		if baseDir == "" {
			baseDir = os.Getenv("USERPROFILE")
			if baseDir == "" {
				return "", fmt.Errorf("unable to determine config directory")
			}
			baseDir = filepath.Join(baseDir, "AppData", "Roaming")
		}
	case "darwin", "linux":
		baseDir, err = XDGDir()
		if err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}

	return filepath.Join(baseDir, "sumup"), nil
}

// XDGDir returns XDG_CONFIG_HOME or its default under the user's home directory.
func XDGDir() (string, error) {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("unable to determine home directory: %w", err)
	}
	return filepath.Join(home, ".config"), nil
}

// configPath returns the path to the configuration file.
func configPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sumup.json"), nil
}

// Load reads the configuration from disk.
func Load() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &Config{}, nil
		}
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}

	return &cfg, nil
}

// Save writes the configuration to disk.
func (c *Config) Save() error {
	path, err := configPath()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write config file: %w", err)
	}

	return nil
}

// GetCurrentMerchantCode returns the current merchant code from config.
func GetCurrentMerchantCode() (string, error) {
	cfg, err := Load()
	if err != nil {
		return "", err
	}
	return cfg.CurrentMerchantCode, nil
}

// SetCurrentMerchantCode sets the current merchant code in config.
func SetCurrentMerchantCode(merchantCode string) error {
	cfg, err := Load()
	if err != nil {
		return err
	}
	cfg.CurrentMerchantCode = merchantCode
	return cfg.Save()
}
