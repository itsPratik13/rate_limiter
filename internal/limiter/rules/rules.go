package rules

import (
	"os"

	"github.com/goccy/go-yaml"
)

type Rule struct {
	Route    string `yaml:"route"`
	Key_type string `yaml:"key_type"`
	Limit    int    `yaml:"limit"`
	Window   string `yaml:"window"`
}

type RuleConfig struct {
	Rules []Rule `yaml:"rules"`
}

func LoadRules(path string) (*RuleConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var config RuleConfig
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}
