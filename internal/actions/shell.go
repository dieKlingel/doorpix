package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"text/template"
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

	tmpl, err := template.New("").Parse(shellOptions.Cmds)
	if err != nil {
		return nil
	}

	buff := bytes.Buffer{}
	err = tmpl.Execute(&buff, options)
	if err != nil {
		return err
	}

	output, err := exec.Command(shell, "-c", buff.String()).CombinedOutput()
	if !shellOptions.Silent {
		fmt.Print(string(output))
	}

	if err != nil {
		return fmt.Errorf("shell action: %w", err)
	}

	return nil
}
