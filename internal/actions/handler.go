package actions

import (
	"context"
	"encoding/json"
)

type HandlerOptions = map[string]any

type Handler interface {
	Run(context.Context, HandlerOptions) error
}

func unmarshal(src HandlerOptions, dst any) error {
	jsonOpts, err := json.Marshal(src)
	if err != nil {
		return err
	}

	return json.Unmarshal(jsonOpts, dst)
}
