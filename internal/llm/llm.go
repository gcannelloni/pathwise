// Package llm sends a prompt to a language model through a headless
// coding-agent CLI. The CLIs carry their own login, so this program never
// sees or stores an API key.
package llm

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Client completes a prompt.
type Client interface {
	// Name identifies the backend in logs and in the UI.
	Name() string
	// Complete returns the model's answer to prompt under the given system
	// instructions. It honours ctx cancellation and deadlines.
	Complete(ctx context.Context, system, prompt string) (string, error)
}

// ErrUnavailable means the backend could not be reached at all: the CLI is
// not installed or could not start.
var ErrUnavailable = errors.New("llm backend unavailable")

// Backends lists the names New accepts.
var Backends = []string{"claude", "opencode", "none"}

// New returns the client for a backend name. model may be empty to use the
// backend's default. The backend "none" yields a nil Client: no LLM.
func New(backend, model string) (Client, error) {
	switch backend {
	case "claude":
		return &Claude{Model: model}, nil
	case "opencode":
		return &OpenCode{Model: model}, nil
	case "none":
		return nil, nil
	default:
		return nil, fmt.Errorf("unknown llm backend %q (want one of %s)", backend, strings.Join(Backends, ", "))
	}
}

// maxStderr bounds how much of a failed command's stderr ends up in an error.
const maxStderr = 300

// run executes a CLI with stdin and returns its stdout. The command runs in
// an empty temporary directory so an agent CLI finds no project files, no
// instructions and nothing to edit.
func run(ctx context.Context, bin string, args []string, stdin string) ([]byte, error) {
	dir, err := os.MkdirTemp("", "pathwise-llm-")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", bin, err)
	}
	defer os.RemoveAll(dir)

	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	// If the process ignores the kill or leaves children holding the pipes,
	// stop waiting for output shortly after the context ends.
	cmd.WaitDelay = 2 * time.Second

	err = cmd.Run()
	switch {
	case err == nil:
		return stdout.Bytes(), nil
	case ctx.Err() != nil:
		return nil, fmt.Errorf("%s: %w", bin, ctx.Err())
	case errors.Is(err, exec.ErrNotFound), errors.Is(err, fs.ErrNotExist):
		return nil, fmt.Errorf("%w: %s is not installed or not on PATH", ErrUnavailable, bin)
	default:
		detail := strings.TrimSpace(stderr.String())
		if len(detail) > maxStderr {
			detail = detail[:maxStderr] + "…"
		}
		return nil, fmt.Errorf("%s: %w: %s", bin, err, detail)
	}
}
