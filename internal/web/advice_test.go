package web_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// The test server is advised by advisor.Graph, so advice is deterministic:
// MySQL (5) is held, which makes SQL (92) skippable and PostgreSQL (14)
// shorter.
func TestAdviceRoutes(t *testing.T) {
	ts, client := newServer(t)
	api := ts.URL + "/api/v1"
	const jsonType = "application/json"

	call := func(method, path, body string, wantStatus int, wantInBody ...string) {
		t.Helper()
		status, _, got := do(t, client, method, api+path, jsonType, body)
		if status != wantStatus {
			t.Fatalf("%s %s = %d %s, want %d", method, path, status, got, wantStatus)
		}
		for _, want := range wantInBody {
			if !strings.Contains(got, want) {
				t.Errorf("%s %s: body lacks %s:\n%s", method, path, want, got)
			}
		}
	}

	call("POST", "/users", `{"name":"Ada"}`, 201)
	call("POST", "/users/1/advice", "", 400, "no open steps")
	call("PUT", "/users/1/skills/5", `{"level":"advanced","years":3}`, 200)
	call("PUT", "/users/1/goal", `{"kind":"stack","title":"Postgres","level":"intermediate","targets":[14]}`, 200, `"advice":null`)
	call("POST", "/users/1/advice/14/apply", "", 400, "ask the advisor first")

	call("POST", "/users/1/advice", "", 200,
		`"source":"skill graph"`, `"skill_id":92,"verdict":"skip"`, `"skill_id":14,"verdict":"shorten","hours":12`)
	call("POST", "/users/1/advice/92/apply", "", 200, `"status":"skipped"`)
	call("POST", "/users/1/advice/92/apply", "", 400, "no suggestion for that step")
	call("POST", "/users/1/advice/999/apply", "", 400, "no suggestion for that step")

	// The same two actions through the page forms.
	status, location, _ := do(t, client, http.MethodPost, ts.URL+"/users/1/advice", form, "")
	if status != http.StatusSeeOther || location != "/users/1#path" {
		t.Fatalf("POST /users/1/advice = %d → %q, want 303 → /users/1#path", status, location)
	}
	status, _, page := do(t, client, http.MethodGet, ts.URL+"/users/1", "", "")
	if status != http.StatusOK {
		t.Fatalf("GET /users/1 = %d", status)
	}
	for _, want := range []string{"advice from skill graph", "shorten to 12 h", "/users/1/advice/14/apply", "restore"} {
		if !strings.Contains(page, want) {
			t.Errorf("user page does not mention %q", want)
		}
	}
	status, location, _ = do(t, client, http.MethodPost, ts.URL+"/users/1/advice/14/apply", form, "")
	if status != http.StatusSeeOther || location != "/users/1#path" {
		t.Fatalf("POST apply = %d → %q, want 303 → /users/1#path", status, location)
	}
	wantError := "/users/1?" + url.Values{"error": {"there is no suggestion for that step"}}.Encode() + "#path"
	if _, location, _ = do(t, client, http.MethodPost, ts.URL+"/users/1/advice/14/apply", form, ""); location != wantError {
		t.Errorf("applying twice redirects to %q, want %q", location, wantError)
	}
}

func TestExcludeUnknownSkillIsABadRequest(t *testing.T) {
	ts, client := newServer(t)
	api := ts.URL + "/api/v1"
	do(t, client, "POST", api+"/users", "application/json", `{"name":"Ada"}`)
	do(t, client, "PUT", api+"/users/1/goal", "application/json", `{"kind":"stack","title":"x","level":"basic","targets":[14]}`)
	status, _, body := do(t, client, "PUT", api+"/users/1/gap/excluded/99999", "application/json", "")
	if status != http.StatusBadRequest || !strings.Contains(body, "unknown skill") {
		t.Errorf("exclude unknown skill = %d %s, want 400 unknown skill", status, body)
	}
}
