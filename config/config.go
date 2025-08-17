package config

import (
	"encoding/json"
	"fmt"
	"os"
)

const TgApiUrl = "https://api.telegram.org/bot"

type configFile struct {
	Token     string `json:"token"`
	HookUrl   string `json:"hook_url"`
	SecretKey string `json:"secret_key"`
}

type Config struct {
	HookUrl   string
	BaseUrl   string
	SecretKey string
}

func (c *Config) LoadFromFileJson(filePath string) error {
	file, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	var cfgFile configFile
	err = json.Unmarshal(file, &cfgFile)
	if err != nil {
		return err
	}

	if cfgFile.Token == "" {
		return fmt.Errorf("'token' is empty!")
	}

	if cfgFile.HookUrl == "" {
		return fmt.Errorf("'hook_url' is empty!")
	}

	if cfgFile.SecretKey == "" {
		return fmt.Errorf("'secret_key' is empty!")
	}

	c.BaseUrl = fmt.Sprintf("%s%s", TgApiUrl, cfgFile.Token)
	c.HookUrl = cfgFile.HookUrl
	c.SecretKey = cfgFile.SecretKey
	return nil
}
