package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	DBURL       string `json:"db_url"`
	CurrentUser string `json:"current_user_name"`
}

func (c *Config) SetUser(username string) error {
	c.CurrentUser = username
	return write(*c)
}

func getConfigFilePath() (string, error) {

	homePath, err := os.UserHomeDir()

	if err != nil {
		return "", err
	}
	fullPath := filepath.Join(homePath, ".gatorconfig.json")

	return fullPath, nil

}

func write(cfg Config) error {

	jsonData, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	path, err := getConfigFilePath()

	if err != nil {
		return err
	}

	return os.WriteFile(path, jsonData, 0o600)
}

func Read() (Config, error) {

	path, err := getConfigFilePath()

	if err != nil {
		return Config{}, err
	}

	JsonData, err := os.ReadFile(path)

	if err != nil {
		return Config{}, err
	}

	var cfg Config

	err = json.Unmarshal(JsonData, &cfg)

	if err != nil {
		return Config{}, err
	}

	return cfg, nil

}
