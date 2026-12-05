package service_test

import (
	"strings"
	"testing"
)

// A role made of tools filed under the DevOps field must not start with a
// step called "DevOps": a field is not something to learn first.
func TestFieldsAreNotForcedAsSteps(t *testing.T) {
	svc, user := newService(t)
	if err := svc.ApplyTemplate(t.Context(), user, "devops"); err != nil {
		t.Fatal(err)
	}
	got := path(t, svc, user)
	if strings.Contains(got, "DevOps:") {
		t.Errorf("path has a DevOps step: %s", got)
	}
	// AWS is a target and nothing else has a prerequisite, so the path is
	// exactly the six targets.
	if n := strings.Count(got, ":todo"); n != 6 {
		t.Errorf("path has %d steps, want the 6 targets: %s", n, got)
	}
}
