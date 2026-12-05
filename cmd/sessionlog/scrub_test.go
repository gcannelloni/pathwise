package main

import (
	"strings"
	"testing"
)

func TestScrub(t *testing.T) {
	sc := newScrubber([]string{"acme", " Other-Org "})
	tests := []struct {
		name, in, want string
	}{
		{"email", "mail ada.l+x@example.co.uk now", "mail <email> now"},
		{"home path", "cat /Users/ada/Projects/x/main.go", "cat ~/Projects/x/main.go"},
		{"linux home", `open "/home/ada/x"`, `open "~/x"`},
		{"scratch dir", "rm /private/tmp/claude-501/s/123/scratchpad/t.db", "rm <scratch>"},
		{"temp dir", "at /var/folders/zq/_11g/T/Test1/001/cli: boom", "at <tmp> boom"},
		{"uuid", "session 5bfbb518-14b5-4c6a-950a-b9e5a08a0c85 ok", "session <id> ok"},
		{"prefixed id", "ses_dbe59b372ffepfOxNIf7cw39wv", "<id>"},
		{"fingerprint", "key SHA256:rrtaHKvsr7HJktokpNpL6zZXS89G5FoMAjKhHIXoZus", "key <key-fingerprint>"},
		{"public key", "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIB9aqVG9 ada@host", "<public-key>"},
		{"token", "export K=pk_live_0123456789abcdefghij", "export K=<token>"},
		{"github token", "ghp_abcdefghijklmnopqrstuvwxyz012345", "<token>"},
		{"ip", "ssh 100.97.60.48", "ssh <ip>"},
		{"loopback stays", "http://127.0.0.1:8080 and 0.0.0.0", "http://127.0.0.1:8080 and 0.0.0.0"},
		{"version is not an ip", "go1.27.4 and v2.4.4", "go1.27.4 and v2.4.4"},
		{"extra words, any case", "repo ACME/app and other-org", "repo <redacted>/app and <redacted>"},
		{"reminder block", "hi <system-reminder>\nsecret notes\n</system-reminder>\nthere", "hi there"},
		{"plain text untouched", "Decision: D4, 12 h left", "Decision: D4, 12 h left"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sc.scrub(tt.in); got != tt.want {
				t.Errorf("scrub(%q)\n got %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
	if got := newScrubber(nil).scrub("acme stays"); got != "acme stays" {
		t.Errorf("scrubber without words changed %q", got)
	}
}

func TestClip(t *testing.T) {
	if got := clip("  short  ", 100); got != "short" {
		t.Errorf("clip(short) = %q", got)
	}
	long := strings.Repeat("0123456789\n", 50)
	got := clip(long, 100)
	if !strings.HasPrefix(got, "0123456789\n") || !strings.Contains(got, "more bytes cut]") || len(got) > 140 {
		t.Errorf("clip(long) = %q", got)
	}
	if got := clip(strings.Repeat("é", 100), 51); strings.ContainsRune(got, '�') {
		t.Errorf("clip cut a rune in half: %q", got)
	}
}
