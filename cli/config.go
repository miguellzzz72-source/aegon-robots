package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
)

var aegnDotDir = filepath.Join(os.Getenv("HOME"), ".aegn")

func getCLICachePath() string {
	return filepath.Join(aegnDotDir, "cached_cli_config.json")
}

func configFromCache() (*Config, error) {
	rd, err := os.ReadFile(getCLICachePath())
	if err != nil {
		return nil, err
	}
	var conf Config
	if err := json.Unmarshal(rd, &conf); err != nil {
		return nil, err
	}

	return &conf, nil
}

func removeConfigFromCache() error {
	return os.Remove(getCLICachePath())
}

func storeConfigToCache(cfg *Config) error {
	if err := os.MkdirAll(aegnDotDir, 0o700); err != nil {
		return err
	}
	md, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	//nolint:gosec
	return os.WriteFile(getCLICachePath(), md, 0o640)
}

// Config contains stored config information for the CLI.
type Config struct {
	Auth *Token `json:"auth"`
}
