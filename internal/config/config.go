package config

import (
	"encoding/json"
	"os"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func Read() (Config, error) {
	config := Config{}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return config, err
	}
	filepath := homeDir + configFileName
	file, err := os.ReadFile(filepath)
	if err != nil {
		return config, err
	}
	err = json.Unmarshal(file, &config)
	return config, err
}

func (c Config) SetUser() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	filepath := homeDir + configFileName
	err = os.Remove(filepath)
	if err != nil {
		return err
	}
	bytes, err := json.Marshal(c)
	if err != nil {
		return err
	}
	err = os.WriteFile(filepath, bytes, os.ModeAppend)
	return err
}
