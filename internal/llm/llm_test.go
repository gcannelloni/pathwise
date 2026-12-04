package llm

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeCLI writes an executable shell script that stands in for an agent CLI.
func fakeCLI(t *testing.T, script string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fake-cli")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestClaude(t *testing.T) {
	tests := []struct {
		name, script string
		want         string
		wantErr      string
	}{
		{"answer", `cat >/dev/null; echo '{"is_error":false,"result":"hello"}'`, "hello", ""},
		{"reads the prompt from stdin", `printf '{"result":"%s"}' "$(cat)"`, "the prompt", ""},
		{"reported error", `echo '{"is_error":true,"result":"usage limit reached"}'`, "", "usage limit reached"},
		{"not json", `echo 'Not logged in'`, "", "unreadable output"},
		{"empty answer", `echo '{"result":""}'`, "", "empty answer"},
		{"non-zero exit", `echo 'boom' >&2; exit 3`, "", "boom"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Claude{Bin: fakeCLI(t, tt.script)}
			got, err := c.Complete(t.Context(), "system", "the prompt")
			checkResult(t, got, err, tt.want, tt.wantErr)
		})
	}
}

func TestOpenCode(t *testing.T) {
	const events = `echo 'starting up'
echo '{"type":"step_start","part":{"type":"step-start"}}'
echo '{"type":"text","part":{"text":"{\"a\":"}}'
echo '{"type":"text","part":{"text":"1}"}}'
echo '{"type":"step_finish","part":{}}'`
	tests := []struct {
		name, script string
		want         string
		wantErr      string
	}{
		{"joins text events", events, `{"a":1}`, ""},
		{"error event", `echo '{"type":"error","error":{"name":"ProviderAuthError"}}'`, "", "ProviderAuthError"},
		{"no text", `echo '{"type":"step_start","part":{}}'`, "", "empty answer"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := &OpenCode{Bin: fakeCLI(t, tt.script)}
			got, err := o.Complete(t.Context(), "system", "prompt")
			checkResult(t, got, err, tt.want, tt.wantErr)
		})
	}
}

func checkResult(t *testing.T, got string, err error, want, wantErr string) {
	t.Helper()
	switch {
	case wantErr == "" && err != nil:
		t.Errorf("unexpected error: %v", err)
	case wantErr != "" && (err == nil || !strings.Contains(err.Error(), wantErr)):
		t.Errorf("error = %v, want it to contain %q", err, wantErr)
	case got != want:
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMissingBinaryIsUnavailable(t *testing.T) {
	c := &Claude{Bin: filepath.Join(t.TempDir(), "no-such-cli")}
	if _, err := c.Complete(t.Context(), "s", "p"); !errors.Is(err, ErrUnavailable) {
		t.Errorf("error = %v, want ErrUnavailable", err)
	}
}

func TestTimeoutStopsTheCLI(t *testing.T) {
	c := &Claude{Bin: fakeCLI(t, "sleep 30")}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := c.Complete(ctx, "s", "p")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("Complete returned after %v, want it to stop soon after the deadline", elapsed)
	}
}

func TestNew(t *testing.T) {
	for _, name := range Backends {
		if _, err := New(name, ""); err != nil {
			t.Errorf("New(%q): %v", name, err)
		}
	}
	if _, err := New("gpt", ""); err == nil {
		t.Error("New(unknown backend) succeeded")
	}
}
