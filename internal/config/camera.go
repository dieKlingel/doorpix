package config

import "gopkg.in/yaml.v3"

type CameraConfig struct {
	Device string
}

func (camera *CameraConfig) UnmarshalYAML(node *yaml.Node) error {
	raw := struct {
		Device *StringTmpl
	}{}

	if err := node.Decode(&raw); err != nil {
		return err
	}

	if raw.Device != nil {
		camera.Device = string(*raw.Device)
	}

	return nil
}
