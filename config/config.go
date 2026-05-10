package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	TOS    TOSConfig    `yaml:"tos"`
	Server ServerConfig `yaml:"server"`
}

type TOSConfig struct {
	Endpoint  string `yaml:"endpoint"`
	Region    string `yaml:"region"`
	Bucket    string `yaml:"bucket"`
	AccessKey string `yaml:"access_key"`
	SecretKey string `yaml:"secret_key"`
	Prefix    string `yaml:"prefix"`
}

type ServerConfig struct {
	Host string `yaml:"host"`
}

func Load() (*Config, error) {
	cfg := &Config{}

	data, err := os.ReadFile("config.yaml")
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.TOS.Bucket == "" || c.TOS.Endpoint == "" || c.TOS.Region == "" || c.TOS.AccessKey == "" || c.TOS.SecretKey == "" {
		return &ConfigError{Msg: "缺少 TOS 配置，请在 config.yaml 中配置"}
	}
	return nil
}

func (c *Config) GetServerAddr() string {
	if c.Server.Host != "" {
		return c.Server.Host
	}
	return ":8080"
}

type ConfigError struct {
	Msg string
}

func (e *ConfigError) Error() string {
	return e.Msg
}
