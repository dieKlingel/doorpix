package actions

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"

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

func (s *Shell) Run(ctx context.Context, options HandlerOptions) (Vars, error) {
	slog.DebugContext(ctx, "actions.shell.run", "options", options)

	shellOptions := &ShellOptions{
		Silent: true,
	}

	err := unmarshal(options, shellOptions)
	if err != nil {
		return nil, err
	}

	shell := s.Interpreter
	if shell == "" {
		shell = "sh"
	}

	script, err := render(shellOptions.Cmd, options)
	if err != nil {
		return nil, err
	}

	varsfile, err := os.CreateTemp("", "doorpi-actions-*.env")
	if err != nil {
		return nil, err
	}
	defer os.Remove(varsfile.Name())

	cmd := exec.Command(shell, "-c", script)
	cmd.Env = os.Environ()
	for key, value := range shellOptions.Env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", key, value))
	}
	cmd.Env = append(cmd.Env, "VARS="+varsfile.Name())

	output, err := cmd.CombinedOutput()
	if !shellOptions.Silent {
		fmt.Print(string(output))
	}

	if err != nil {
		return nil, fmt.Errorf("shell action: %w", err)
	}

	vars := Vars{}
	reader := bufio.NewScanner(varsfile)
	for reader.Scan() {
		line := strings.TrimSpace(reader.Text())

		parts := strings.SplitN(line, "=", 2)
		key := parts[0]
		value := ""
		if len(parts) == 2 {
			value = parts[1]
		}

		vars[key] = value
	}

	return vars, nil
}
