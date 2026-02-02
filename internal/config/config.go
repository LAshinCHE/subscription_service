package config

import (
	"fmt"
	"os"
	"subscription_service/internal/api"
	"subscription_service/internal/logger"
	"subscription_service/internal/storage"

	"gopkg.in/yaml.v2"
)

type Config struct {
	ENV      string `yaml:"env"`
	Database storage.Database
	Log      logger.LogConfig
	HTTP     api.HTTPConfig
}

func LoadConfig(configPath string) (*Config, error) {
	buf, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	conf := &Config{}
	if err = yaml.Unmarshal(buf, conf); err != nil {
		return nil, fmt.Errorf("in file %q: %w", configPath, err)
	}

	return conf, nil
}
