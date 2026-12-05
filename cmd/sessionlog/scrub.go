package main

import (
	"regexp"
	"strings"
)

// rule replaces everything a pattern matches.
type rule struct {
	pattern *regexp.Regexp
	with    string
}

// rules remove what the submission checklist forbids in session logs (paths,
// emails, account IDs) and what should never be published at all (keys,
// tokens, addresses). Order matters: blocks go first, then the most specific
// patterns.
var rules = []rule{
	// Context the tool injects into the conversation: instruction files from
	// outside this repository and account details. None of it is the session.
	{regexp.MustCompile(`(?s)<system-reminder>.*?</system-reminder>\s*`), ""},
	{regexp.MustCompile(`ssh-(?:ed25519|rsa|ecdsa)\S* AAAA[0-9A-Za-z+/=]+(?: \S+@\S+)?`), "<public-key>"},
	{regexp.MustCompile(`SHA256:[0-9A-Za-z+/=]{20,}`), "<key-fingerprint>"},
	{regexp.MustCompile(`\b(?:sk|pk|ghp|gho|ghs|github_pat|xox[abp])[-_][-_0-9A-Za-z]{16,}`), "<token>"},
	{regexp.MustCompile(`[0-9A-Za-z._%+-]+@[0-9A-Za-z.-]+\.[A-Za-z]{2,}`), "<email>"},
	{regexp.MustCompile(`/private/tmp/claude-[^\s"'` + "`" + `)]*`), "<scratch>"},
	{regexp.MustCompile(`/(?:private/)?var/folders/[^\s"'` + "`" + `)]*`), "<tmp>"},
	{regexp.MustCompile(`/(?:Users|home)/[^/\s"'` + "`" + `)]+`), "~"},
	{regexp.MustCompile(`\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`), "<id>"},
	{regexp.MustCompile(`\b(?:ses|msg|prt|req|toolu|org|user|acct)_[0-9A-Za-z]{12,}\b`), "<id>"},
}

var ipv4 = regexp.MustCompile(`\b\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}\b`)

// scrubber cleans text for publication.
type scrubber struct {
	words *regexp.Regexp // extra literal words to redact; nil for none
}

// newScrubber returns a scrubber that also redacts the given words, matched
// without regard to case. The words come from a flag, not from the
// repository: a list of things to hide is itself worth hiding.
func newScrubber(words []string) *scrubber {
	var quoted []string
	for _, w := range words {
		if w = strings.TrimSpace(w); w != "" {
			quoted = append(quoted, regexp.QuoteMeta(w))
		}
	}
	if len(quoted) == 0 {
		return &scrubber{}
	}
	return &scrubber{words: regexp.MustCompile(`(?i)(?:` + strings.Join(quoted, "|") + `)`)}
}

// scrub applies every rule to s.
func (sc *scrubber) scrub(s string) string {
	for _, r := range rules {
		s = r.pattern.ReplaceAllString(s, r.with)
	}
	s = ipv4.ReplaceAllStringFunc(s, func(ip string) string {
		if strings.HasPrefix(ip, "127.") || ip == "0.0.0.0" {
			return ip // loopback says nothing about the machine
		}
		return "<ip>"
	})
	if sc.words != nil {
		s = sc.words.ReplaceAllString(s, "<redacted>")
	}
	return s
}

// clip shortens s to about max bytes on a line boundary where it can, and
// says how much was cut.
func clip(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	cut := s[:max]
	if i := strings.LastIndexByte(cut, '\n'); i > max/2 {
		cut = cut[:i]
	}
	return strings.ToValidUTF8(cut, "") + "\n[… " + plural(len(s)-len(cut), "more byte") + " cut]"
}
