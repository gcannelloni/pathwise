package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Limits on how much of each kind of content goes into a transcript.
const (
	maxUserText   = 4000
	maxToolInput  = 1200
	maxToolOutput = 600
)

// entry is one thing that happened in a session.
type entry struct {
	kind string // "user", "agent", "tool" or "result"
	when string // timestamp as recorded
	tool string // tool name, for kind "tool"
	text string
}

// record is the part of a session line this program reads. Lines of other
// types (attachments, snapshots, bookkeeping) are skipped.
type record struct {
	Type      string `json:"type"`
	Timestamp string `json:"timestamp"`
	IsMeta    bool   `json:"isMeta"`
	Message   struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

// block is one piece of a message's content.
type block struct {
	Type    string          `json:"type"`
	Text    string          `json:"text"`
	Name    string          `json:"name"`
	Input   map[string]any  `json:"input"`
	Content json.RawMessage `json:"content"` // of a tool_result: a string or text blocks
}

// readEntries extracts the conversation from a session file.
func readEntries(r io.Reader) ([]entry, error) {
	var entries []entry
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 64<<20) // one line can hold a whole file's content
	for sc.Scan() {
		var rec record
		if json.Unmarshal(sc.Bytes(), &rec) != nil || rec.IsMeta {
			continue
		}
		if rec.Type != "user" && rec.Type != "assistant" {
			continue
		}
		for _, b := range blocks(rec.Message.Content) {
			e := entry{when: rec.Timestamp}
			switch {
			case b.Type == "text" && rec.Type == "user":
				e.kind, e.text = "user", b.Text
			case b.Type == "text":
				e.kind, e.text = "agent", b.Text
			case b.Type == "tool_use":
				e.kind, e.tool, e.text = "tool", b.Name, toolInput(b.Input)
			case b.Type == "tool_result":
				e.kind, e.text = "result", joinText(blocks(b.Content))
			default:
				continue // reasoning, images and anything unknown
			}
			entries = append(entries, e)
		}
	}
	return entries, sc.Err()
}

// blocks decodes content that is either a plain string or a list of blocks.
func blocks(raw json.RawMessage) []block {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return []block{{Type: "text", Text: text}}
	}
	var list []block
	_ = json.Unmarshal(raw, &list) // neither form: no blocks
	return list
}

func joinText(bs []block) string {
	parts := make([]string, 0, len(bs))
	for _, b := range bs {
		if b.Type == "text" {
			parts = append(parts, b.Text)
		}
	}
	return strings.Join(parts, "\n")
}

// toolInput renders a tool call's arguments, one per line, in a stable
// order. File contents are summarised: the files themselves are in the
// repository.
func toolInput(input map[string]any) string {
	keys := make([]string, 0, len(input))
	for k := range input {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		v := fmt.Sprint(input[k])
		if s, ok := input[k].(string); ok && (k == "content" || k == "new_string" || k == "old_string") {
			v = fmt.Sprintf("[%s]", plural(strings.Count(s, "\n")+1, "line"))
		}
		fmt.Fprintf(&b, "%s: %s\n", k, v)
	}
	return b.String()
}

// markdown renders the entry, scrubbed and cut to size. An entry with
// nothing left after scrubbing renders as nothing.
func (e entry) markdown(sc *scrubber) string {
	limit := map[string]int{"user": maxUserText, "agent": maxUserText, "tool": maxToolInput, "result": maxToolOutput}[e.kind]
	text := clip(sc.scrub(e.text), limit)
	if text == "" {
		return ""
	}
	switch e.kind {
	case "user":
		return fmt.Sprintf("\n## User · %s\n\n%s\n", e.when, text)
	case "agent":
		return fmt.Sprintf("\n### Agent\n\n%s\n", text)
	case "tool":
		return fmt.Sprintf("\n**Tool: %s**\n\n%s\n", e.tool, fence(text))
	default:
		return fmt.Sprintf("\n<details><summary>result</summary>\n\n%s\n\n</details>\n", fence(text))
	}
}

// fence wraps text in a code fence longer than any run of backticks in it.
func fence(text string) string {
	ticks := "```"
	for strings.Contains(text, ticks) {
		ticks += "`"
	}
	return ticks + "\n" + text + "\n" + ticks
}
