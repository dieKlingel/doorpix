package config

import (
	"time"

	"gopkg.in/yaml.v3"
)

type GpioConfig struct {
	Enabled      bool
	Chip         string
	DebounceTime time.Duration
	Inputs       []int
}

func (gpio *GpioConfig) UnmarshalYAML(node *yaml.Node) error {
	raw := struct {
		Enabled      BoolTmpl       `yaml:"enabled"`
		Chip         StringTmpl     `yaml:"chip"`
		DebounceTime *time.Duration `yaml:"debounce-time"`
		Inputs       []IntTmpl      `yaml:"inputs"`
	}{
		Enabled: true,
	}

	if err := node.Decode(&raw); err != nil {
		return err
	}

	gpio.Enabled = bool(raw.Enabled)
	gpio.Chip = string(raw.Chip)
	gpio.Inputs = make([]int, len(raw.Inputs))
	for i, input := range raw.Inputs {
		gpio.Inputs[i] = int(input)
	}
	if raw.DebounceTime != nil {
		gpio.DebounceTime = *raw.DebounceTime
	}

	return nil
}
