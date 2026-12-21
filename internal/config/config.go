package config

import (
	"bytes"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Http   HttpConfig           `yaml:"http"`
	Sip    SipConfig            `yaml:"sip"`
	Gpio   GpioConfig           `yaml:"gpio"`
	Camera CameraConfig         `yaml:"camera"`
	Events []EventHandlerConfig `yaml:"events"`
}

func Parse(content []byte) (*Config, error) {
	var c Config = Config{
		Http: HttpConfig{
			Enabled: true,
			Port:    8080,
		},
		Gpio: GpioConfig{
			Enabled:      false,
			DebounceTime: 200 * time.Millisecond,
		},
		Camera: CameraConfig{
			Device: "autovideosrc",
		},
	}

	err := yaml.Unmarshal(content, &c)
	if err != nil {
		return nil, err
	}

	return &c, nil
}

func EnvVars() map[string]string {
	env := map[string]string{}

	for _, e := range os.Environ() {
		pair := bytes.SplitN([]byte(e), []byte("="), 2)
		if len(pair) != 2 {
			continue
		}

		env[string(pair[0])] = string(pair[1])
	}

	return env
}
