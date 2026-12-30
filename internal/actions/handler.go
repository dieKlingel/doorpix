package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"text/template"
)

type HandlerOptions = map[string]any
type Vars = map[string]string

type Handler interface {
	Run(context.Context, HandlerOptions) (Vars, error)
}

func unmarshal(src HandlerOptions, dst any) error {
	jsonOpts, err := json.Marshal(src)
	if err != nil {
		return err
	}

	return json.Unmarshal(jsonOpts, dst)
}

func render(raw string, options HandlerOptions) (string, error) {
	tmpl, err := template.New("").Parse(raw)
	if err != nil {
		return "", nil
	}

	buff := bytes.Buffer{}
	err = tmpl.Execute(&buff, options)
	if err != nil {
		return "", err
	}

	return buff.String(), nil
}
