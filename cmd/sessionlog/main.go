// Command sessionlog turns Claude Code session files into Markdown
// transcripts that are safe to publish with the submission: the user's
// messages, the agent's answers and the tool calls it made, with paths,
// emails, IDs and keys removed. Model reasoning and injected context are
// left out.
//
//	go run ./cmd/sessionlog -in ~/.claude/projects/<project> -out .sessions
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "sessionlog:", err)
		os.Exit(1)
	}
}

func run() error {
	in := flag.String("in", "", "directory holding the session .jsonl files")
	out := flag.String("out", ".sessions", "directory to write the transcripts to")
	redact := flag.String("redact", "", "comma-separated extra words to redact, such as other account or project names")
	flag.Parse()
	if *in == "" {
		return errors.New("-in is required")
	}

	files, err := filepath.Glob(filepath.Join(*in, "*.jsonl"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no .jsonl files in %s", *in)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}

	sc := newScrubber(strings.Split(*redact, ","))
	for i, path := range files {
		name := fmt.Sprintf("session-%02d.md", i+1)
		turns, err := convert(path, filepath.Join(*out, name), sc)
		if err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(path), err)
		}
		fmt.Printf("%s: %s\n", name, plural(turns, "entry"))
	}
	return nil
}

// convert reads one session file and writes its transcript, returning the
// number of entries written.
func convert(inPath, outPath string, sc *scrubber) (int, error) {
	src, err := os.Open(inPath)
	if err != nil {
		return 0, err
	}
	defer src.Close()

	entries, err := readEntries(src)
	if err != nil {
		return 0, err
	}
	var b strings.Builder
	b.WriteString("# Coding-agent session transcript\n\n")
	b.WriteString("Exported from Claude Code by `cmd/sessionlog`. Paths, emails, IDs and keys are removed, long outputs are cut, and the model's private reasoning and injected context are left out.\n")
	for _, e := range entries {
		b.WriteString(e.markdown(sc))
	}
	if err := os.WriteFile(outPath, []byte(b.String()), 0o644); err != nil {
		return 0, err
	}
	return len(entries), nil
}

// plural formats a count with its noun: "1 entry", "3 entries".
func plural(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", noun)
	}
	if strings.HasSuffix(noun, "y") {
		return fmt.Sprintf("%d %sies", n, strings.TrimSuffix(noun, "y"))
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
