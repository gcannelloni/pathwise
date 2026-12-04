package llm

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// Claude runs prompts through Claude Code in print mode (`claude -p`), using
// whatever login the CLI already has, such as a Claude subscription.
type Claude struct {
	Bin   string // defaults to "claude"
	Model string // defaults to "haiku": advice should arrive in seconds
}

// Name implements Client.
func (c *Claude) Name() string { return "claude" }

// Complete implements Client.
func (c *Claude) Complete(ctx context.Context, system, prompt string) (string, error) {
	args := []string{
		"--print",
		"--output-format", "json",
		"--model", cmp.Or(c.Model, "haiku"),
		"--system-prompt", system,
		// One plain completion: no tools, no MCP servers, no user or project
		// settings, and no session left behind.
		"--tools", "",
		"--strict-mcp-config",
		"--setting-sources", "",
		"--no-session-persistence",
	}
	out, err := run(ctx, cmp.Or(c.Bin, "claude"), args, prompt)
	if err != nil {
		return "", err
	}
	var reply struct {
		IsError bool   `json:"is_error"`
		Result  string `json:"result"`
	}
	if err := json.Unmarshal(out, &reply); err != nil {
		return "", fmt.Errorf("claude: unreadable output: %w", err)
	}
	if reply.IsError {
		return "", fmt.Errorf("claude: %s", cmp.Or(reply.Result, "reported an error"))
	}
	if reply.Result == "" {
		return "", errors.New("claude: empty answer")
	}
	return reply.Result, nil
}
