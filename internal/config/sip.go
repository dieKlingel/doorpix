package config

import (
	"gopkg.in/yaml.v3"
)

type SipConfig struct {
	Enabled     bool
	Username    string
	Password    string
	Server      string
	Realm       string
	StunServers []string
	Whitelist   []string
}

func (sip *SipConfig) UnmarshalYAML(node *yaml.Node) error {
	raw := struct {
		Enabled     BoolTmpl     `yaml:"enabled"`
		Username    StringTmpl   `yaml:"username"`
		Password    StringTmpl   `yaml:"password"`
		Server      StringTmpl   `yaml:"server"`
		Realm       StringTmpl   `yaml:"realm"`
		StunServers []StringTmpl `yaml:"stun-servers"`
		Whitelist   []StringTmpl `yaml:"whitelist"`
	}{
		Enabled: false,
	}

	if err := node.Decode(&raw); err != nil {
		return err
	}

	sip.Enabled = bool(raw.Enabled)
	sip.Username = string(raw.Username)
	sip.Password = string(raw.Password)
	sip.Server = string(raw.Server)
	sip.Realm = string(raw.Realm)

	stunServers := make([]string, len(raw.StunServers))
	for i := range raw.StunServers {
		stunServers[i] = string(raw.StunServers[i])
	}
	sip.StunServers = stunServers

	whitelist := make([]string, len(raw.Whitelist))
	for i := range raw.Whitelist {
		whitelist[i] = string(raw.Whitelist[i])
	}
	sip.Whitelist = whitelist
	return nil
}
