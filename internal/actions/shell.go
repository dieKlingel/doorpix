package actions

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
)

type ShellOptions struct {
	Cmds   string `json:"cmds"`
	Silent bool   `json:"silent"`
	Async  bool   `json:"async"`
}

type Shell struct {
	Interpreter string
}

func (s *Shell) Run(ctx context.Context, options HandlerOptions) error {
	jsonOpts, err := json.Marshal(options)
	if err != nil {
		return err
	}

	shellOptions := &ShellOptions{
		Async:  false,
		Silent: true,
	}
	err = json.Unmarshal(jsonOpts, shellOptions)
	if err != nil {
		return err
	}

	shell := s.Interpreter
	if shell == "" {
		shell = "sh"
	}

	output, err := exec.Command(shell, "-c", shellOptions.Cmds).CombinedOutput()
	if !shellOptions.Silent {
		fmt.Print(string(output))
	}

	if err != nil {
		return fmt.Errorf("shell action: %w", err)
	}

	return nil
}
