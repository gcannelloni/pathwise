package web_test

import (
	"net/http"
	"strings"
	"testing"
)

// A page on another site must not be able to change data here by making the
// visitor's browser post a form.
func TestCrossOriginPostsAreRejected(t *testing.T) {
	ts, client := newServer(t)
	tests := []struct {
		name       string
		header     string
		value      string
		wantStatus int
	}{
		{"no browser headers, such as curl", "", "", http.StatusSeeOther},
		{"same origin", "Origin", "", http.StatusSeeOther}, // value filled in below
		{"same-origin fetch metadata", "Sec-Fetch-Site", "same-origin", http.StatusSeeOther},
		{"another origin", "Origin", "https://evil.example", http.StatusForbidden},
		{"cross-site fetch metadata", "Sec-Fetch-Site", "cross-site", http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL+"/users", strings.NewReader("name=Ada"))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", form)
			if tt.header != "" {
				value := tt.value
				if value == "" {
					value = ts.URL
				}
				req.Header.Set(tt.header, value)
			}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}

	// Reading stays open to everyone.
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, ts.URL+"/api/v1/skills", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("cross-site GET = %d, want 200", resp.StatusCode)
	}
}
