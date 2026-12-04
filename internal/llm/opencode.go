package llm

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// OpenCode runs prompts through `opencode run`. With no login it uses
// opencode's free models, so the feature works without any account.
type OpenCode struct {
	Bin   string // defaults to "opencode"
	Model string // "provider/model"; empty uses opencode's default
}

// Name implements Client.
func (o *OpenCode) Name() string { return "opencode" }

// Complete implements Client.
func (o *OpenCode) Complete(ctx context.Context, system, prompt string) (string, error) {
	// --standalone avoids depending on a background opencode service, and
	// --archived keeps these one-off sessions out of the user's session list.
	args := []string{"run", "--format", "json", "--standalone", "--archived"}
	if o.Model != "" {
		args = append(args, "--model", o.Model)
	}
	// opencode run has no system-prompt flag, so the instructions lead the
	// message.
	out, err := run(ctx, cmp.Or(o.Bin, "opencode"), args, system+"\n\n"+prompt)
	if err != nil {
		return "", err
	}
	return openCodeText(out)
}

// openCodeText joins the text parts of opencode's JSON event stream, one
// event per line.
func openCodeText(out []byte) (string, error) {
	var text strings.Builder
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(nil, 1<<20) // a long answer arrives as one long line
	for sc.Scan() {
		var event struct {
			Type string `json:"type"`
			Part struct {
				Text string `json:"text"`
			} `json:"part"`
			Error json.RawMessage `json:"error"`
		}
		if json.Unmarshal(sc.Bytes(), &event) != nil {
			continue // not an event line, such as a log message
		}
		switch event.Type {
		case "text":
			text.WriteString(event.Part.Text)
		case "error":
			return "", fmt.Errorf("opencode: %s", event.Error)
		}
	}
	if err := sc.Err(); err != nil {
		return "", fmt.Errorf("opencode: read output: %w", err)
	}
	if text.Len() == 0 {
		return "", errors.New("opencode: empty answer")
	}
	return text.String(), nil
}
