package runtime

import (
	"context"
	"fmt"
	"os/exec"
	goruntime "runtime"
	"strconv"
	"strings"

	"remote-usb-windows/internal/protocol"
)

type Importer struct {
	attachCommand string
	detachCommand string
}

func NewImporter(attachCommand, detachCommand string) *Importer {
	return &Importer{
		attachCommand: attachCommand,
		detachCommand: detachCommand,
	}
}

func (i *Importer) Attach(ctx context.Context, attach protocol.AttachTarget) error {
	commandLine := renderCommand(i.attachCommand, map[string]string{
		"{busid}":     attach.BusID,
		"{host}":      attach.Host,
		"{port}":      strconv.Itoa(attach.Port),
		"{transport}": attach.Transport,
	})
	return runShellCommand(ctx, commandLine)
}

func (i *Importer) Detach(ctx context.Context, attach protocol.AttachTarget) error {
	commandLine := renderCommand(i.detachCommand, map[string]string{
		"{busid}":     attach.BusID,
		"{host}":      attach.Host,
		"{port}":      strconv.Itoa(attach.Port),
		"{transport}": attach.Transport,
	})
	return runShellCommand(ctx, commandLine)
}

func renderCommand(template string, replacements map[string]string) string {
	command := template
	for key, value := range replacements {
		command = strings.ReplaceAll(command, key, value)
	}
	return command
}

func runShellCommand(ctx context.Context, commandLine string) error {
	var command *exec.Cmd

	if goruntime.GOOS == "windows" {
		command = exec.CommandContext(ctx, "cmd", "/C", commandLine)
	} else {
		command = exec.CommandContext(ctx, "sh", "-lc", commandLine)
	}

	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("command failed: %w: %s", err, strings.TrimSpace(string(output)))
	}

	return nil
}
