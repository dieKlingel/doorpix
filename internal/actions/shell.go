package actions

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"text/template"

	"github.com/dieklingel/doorpix/internal/config"
)

type ShellOptions struct {
	Cmd    string                       `json:"cmd"`
	Silent bool                         `json:"silent"`
	Env    map[string]config.StringTmpl `json:"env"`
}

type Shell struct {
	Interpreter string
}

func (s *Shell) Run(ctx context.Context, options HandlerOptions) error {
	slog.DebugContext(ctx, "actions.shell.run", "options", options)

	shellOptions := &ShellOptions{
		Silent: true,
	}

	err := unmarshal(options, shellOptions)
	if err != nil {
		return err
	}

	shell := s.Interpreter
	if shell == "" {
		shell = "sh"
	}

	tmpl, err := template.New("").Parse(shellOptions.Cmd)
	if err != nil {
		return nil
	}

	buff := bytes.Buffer{}
	err = tmpl.Execute(&buff, options)
	if err != nil {
		return err
	}

	cmd := exec.Command(shell, "-c", buff.String())
	cmd.Env = os.Environ()
	for key, value := range shellOptions.Env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", key, value))
	}

	output, err := cmd.CombinedOutput()
	if !shellOptions.Silent {
		fmt.Print(string(output))
	}

	if err != nil {
		return fmt.Errorf("shell action: %w", err)
	}

	return nil
}
