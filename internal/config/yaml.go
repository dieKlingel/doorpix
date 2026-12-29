package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"text/template"

	"gopkg.in/yaml.v3"
)

type BoolTmpl bool

func (b *BoolTmpl) UnmarshalYAML(node *yaml.Node) error {
	var raw any
	if err := node.Decode(&raw); err != nil {
		return err
	}

	switch v := raw.(type) {
	case bool:
		*b = BoolTmpl(v)
	case int:
		switch v {
		case 0:
			*b = BoolTmpl(false)
		case 1:
			*b = BoolTmpl(true)
		default:
			return errors.Join(
				ErrUnexpectedInput,
				&yaml.TypeError{Errors: []string{fmt.Sprintf("invalid int value: %d", v)}},
			)
		}
	case string:
		tmpl, err := template.New("").Parse(v)
		if err != nil {
			return err
		}

		buff := bytes.Buffer{}
		err = tmpl.Execute(&buff, EnvVars())
		if err != nil {
			return err
		}

		switch strings.TrimSpace(buff.String()) {
		case "true", "True", "TRUE", "yes", "1":
			*b = BoolTmpl(true)
		case "false", "False", "FALSE", "no", "0":
			*b = BoolTmpl(false)
		default:
			return errors.Join(
				ErrUnexpectedInput,
				&yaml.TypeError{Errors: []string{fmt.Sprintf("invalid boolean value: %s", v)}},
			)
		}
	default:
		return errors.Join(
			ErrUnexpectedInput,
			&yaml.TypeError{Errors: []string{fmt.Sprintf("expected boolean, int or string, got %s", node.ShortTag())}},
		)
	}

	return nil
}

type IntTmpl int

func (i *IntTmpl) UnmarshalYAML(node *yaml.Node) error {
	var raw any
	if err := node.Decode(&raw); err != nil {
		return err
	}

	switch v := raw.(type) {
	case int:
		*i = IntTmpl(v)
	case string:
		tmpl, err := template.New("").Parse(v)
		if err != nil {
			return err
		}

		buff := bytes.Buffer{}
		err = tmpl.Execute(&buff, EnvVars())
		if err != nil {
			return err
		}

		var parsed int
		if _, err := fmt.Sscanf(strings.TrimSpace(buff.String()), "%d", &parsed); err != nil {
			return &yaml.TypeError{Errors: []string{"invalid integer value: " + v}}
		}
		*i = IntTmpl(parsed)
	default:
		return errors.Join(
			ErrUnexpectedInput,
			&yaml.TypeError{Errors: []string{"expected integer or string, got " + node.ShortTag()}},
		)
	}

	return nil
}

type StringTmpl string

func (s *StringTmpl) UnmarshalJSON(data []byte) error {
	var raw string

	err := json.Unmarshal(data, &raw)
	if err != nil {
		return err
	}

	tmpl, err := template.New("").Parse(raw)
	if err != nil {
		return err
	}

	buff := bytes.Buffer{}
	err = tmpl.Execute(&buff, EnvVars())
	if err != nil {
		return err
	}

	*s = StringTmpl(buff.String())
	return nil
}

func (s *StringTmpl) UnmarshalYAML(node *yaml.Node) error {
	var raw string
	if err := node.Decode(&raw); err != nil {
		return err
	}

	tmpl, err := template.New("").Parse(raw)
	if err != nil {
		return err
	}

	buff := bytes.Buffer{}
	err = tmpl.Execute(&buff, EnvVars())
	if err != nil {
		return err
	}

	*s = StringTmpl(buff.String())
	return nil
}
