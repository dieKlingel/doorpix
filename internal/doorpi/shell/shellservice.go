package shell

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"

	"github.com/dieklingel/doorpix/internal/oplog"
)

type ShellService struct {
	handler *oplog.OplogHandler
}

func NewShellService() *ShellService {
	return &ShellService{
		handler: oplog.NewHandler(),
	}
}

func (s *ShellService) Start() error {
	s.handler.HandlerFunc("internal/doorpix/services/shell", s.handleShellEvent)
	return nil
}

func (s *ShellService) Health() error {
	return nil
}

func (s *ShellService) Stop(ctx context.Context) error {
	s.handler.Shutdown()
	return nil
}

func (s *ShellService) handleShellEvent(input oplog.Event) {
	slog.Debug("system shell: received new shell event", "event", input)
	event := &ShellEvent{
		Silent: true,
	}

	err := oplog.UnmarshalEvent(input.Properties, event)
	if err != nil {
		slog.Error("system shell: cannot process event", "error", err.Error())
		return
	}

	go func() {
		output, err := exec.Command("sh", "-c", event.Cmd).CombinedOutput()
		if err != nil {
			slog.Error("system shell: an error occoured executing a command", "error", err.Error(), "command", event.Cmd, "silent", event.Silent)
		}
		if !event.Silent {
			fmt.Print(string(output))
		}
	}()
}
