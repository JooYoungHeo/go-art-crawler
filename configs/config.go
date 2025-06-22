package configs

import (
	"fmt"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type RedisConfig struct {
	Host string `koanf:"host"`
	Port int `koanf:"port"`
}

type Config struct {
	Env string `koanf:"env"`
	SlackToken string `koanf:"slack_token"`
	ChannelId string `koanf:"channel_id"`
	DurationInDays int `koanf:"duration_in_days"`
	Threshold int `koanf:"threshold"`
	Redis RedisConfig `koanf:"redis"`
}

type Loader struct {
	koanf *koanf.Koanf
	Config *Config
}

func NewLoader(env string) (*Loader, error) {
	loader := &Loader{
		koanf: koanf.New("."),
		Config: &Config{},
	}

	if err := loader.loadConfig(env); err != nil {
		return loader, err
	}

	return loader, nil
}

func (loader *Loader) loadConfig(env string) error {
	filePath := fmt.Sprintf("configs/%s.yaml", env)
	if err := loader.koanf.Load(file.Provider(filePath), yaml.Parser()); err != nil {
		return fmt.Errorf("error loading file: %w", err)
	}

	customConfig := map[string]interface{}{
		"duration_in_days": 3,
		"threshold": 5,
	}
	
	loader.koanf.Load(confmap.Provider(customConfig, "."), nil)

	if err := loader.koanf.Unmarshal("", loader.Config); err != nil {
		return fmt.Errorf("error unmarshal config: %w", err)
	}

	return nil
}