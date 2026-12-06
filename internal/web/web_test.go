package web_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gcannelloni/pathwise"
	"github.com/gcannelloni/pathwise/internal/advisor"
	"github.com/gcannelloni/pathwise/internal/service"
	"github.com/gcannelloni/pathwise/internal/skill"
	"github.com/gcannelloni/pathwise/internal/store"
	"github.com/gcannelloni/pathwise/internal/web"
)

// newServer starts the full application on a fresh database. The client does
// not follow redirects, so tests can check where a form sends the browser.
func newServer(t *testing.T) (*httptest.Server, *http.Client) {
	t.Helper()
	ctx := t.Context()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	starter, err := skill.Decode(bytes.NewReader(pathwise.SkillsJSON))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SeedSkills(ctx, starter); err != nil {
		t.Fatal(err)
	}
	srv, err := web.New(service.New(st, advisor.Graph{}), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	client := ts.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return ts, client
}

// do sends a request and returns the status, the Location header and the body.
func do(t *testing.T, client *http.Client, method, target, contentType, body string) (int, string, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, resp.Header.Get("Location"), string(data)
}

const form = "application/x-www-form-urlencoded"

func TestPagesWalkThroughTheFlow(t *testing.T) {
	ts, client := newServer(t)
	post := func(path string, values url.Values, wantLocation string) {
		t.Helper()
		status, location, _ := do(t, client, http.MethodPost, ts.URL+path, form, values.Encode())
		if status != http.StatusSeeOther || location != wantLocation {
			t.Fatalf("POST %s = %d → %q, want 303 → %q", path, status, location, wantLocation)
		}
	}

	post("/users", url.Values{"name": {"Ada"}}, "/users/1")
	post("/users/1/skills", url.Values{"new_skill": {"Rust"}, "level": {"expert"}, "years": {"6"}}, "/users/1#profile")
	post("/users/1/goal/template", url.Values{"template": {"backend-node"}}, "/users/1#goal")
	post("/users/1/steps/7/complete", nil, "/users/1#path")
	post("/users/1/skills", url.Values{"level": {"guru"}}, "/users/1?error=unknown+level+%22guru%22#profile")

	status, _, page := do(t, client, http.MethodGet, ts.URL+"/users/1", "", "")
	if status != http.StatusOK {
		t.Fatalf("GET /users/1 = %d", status)
	}
	for _, want := range []string{"Rust", "Backend developer (Node.js)", "Next up:", "prerequisite of Nest.js", "completed", `class="flow"`, `class="node now" href="#path"`, `class="pathflow"`} {
		if !strings.Contains(page, want) {
			t.Errorf("user page does not mention %q", want)
		}
	}

	for _, path := range []string{"/users/99", "/users/abc", "/nope"} {
		if status, _, _ := do(t, client, http.MethodGet, ts.URL+path, "", ""); status != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, status)
		}
	}
}

func TestAPI(t *testing.T) {
	ts, client := newServer(t)
	api := ts.URL + "/api/v1"
	tests := []struct {
		name, method, path, body string
		wantStatus               int
		wantInBody               string
	}{
		{"skills", "GET", "/skills", "", 200, `"name":"Golang"`},
		{"create user", "POST", "/users", `{"name":"Ada"}`, 201, `"id":1`},
		{"unknown field", "POST", "/users", `{"nam":"Ada"}`, 400, "unknown field"},
		{"set holding", "PUT", "/users/1/skills/92", `{"level":"advanced","years":5}`, 200, `"level":"advanced"`},
		{"bad level", "PUT", "/users/1/skills/92", `{"level":"guru"}`, 400, "unknown level"},
		{"set goal", "PUT", "/users/1/goal", `{"kind":"stack","title":"Nest","level":"intermediate","targets":[163,14]}`, 200, `"missing":[{"skill_id":7`},
		{"exclude", "PUT", "/users/1/gap/excluded/14", "", 200, `"excluded":[{"id":14`},
		{"complete", "POST", "/users/1/steps/7/complete", "", 200, `"next_skill_id":33`},
		{"complete twice", "POST", "/users/1/steps/7/complete", "", 400, "no open step"},
		{"unknown user", "GET", "/users/42", "", 404, "not found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, _, body := do(t, client, tt.method, api+tt.path, "application/json", tt.body)
			if status != tt.wantStatus || !strings.Contains(body, tt.wantInBody) {
				t.Errorf("%s %s = %d %s\nwant %d containing %q", tt.method, tt.path, status, body, tt.wantStatus, tt.wantInBody)
			}
			if !json.Valid([]byte(body)) {
				t.Errorf("response is not JSON: %s", body)
			}
		})
	}
}
