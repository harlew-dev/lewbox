package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/harlew-dev/lewbox/internal/service"
)

func TestRenderDelete(t *testing.T) {
	cases := []struct {
		verb, noun, ref, want string
	}{
		{"Deleted", "sandbox key", "ci-runner", "Deleted sandbox key ci-runner.\n"},
		{"Removed", "node", "node-a", "Removed node node-a.\n"},
		{"Revoked", "access token", "ci", "Revoked access token ci.\n"},
		{"Enabled", "user", "alice@example.com", "Enabled user alice@example.com.\n"},
	}
	for _, tc := range cases {
		var b bytes.Buffer
		if err := renderDelete(&b, tc.verb, tc.noun, tc.ref); err != nil {
			t.Fatal(err)
		}
		if got := b.String(); got != tc.want {
			t.Errorf("renderDelete(%q, %q, %q) = %q, want %q", tc.verb, tc.noun, tc.ref, got, tc.want)
		}
	}
}

func TestWriteDeleteJSONPrintsNothing(t *testing.T) {
	var b bytes.Buffer
	a := &app{stdout: &b, jsonFlag: true}
	if err := a.writeDelete("Deleted", "plan", "starter"); err != nil {
		t.Fatal(err)
	}
	if b.Len() != 0 {
		t.Errorf("writeDelete in JSON mode wrote %q, want nothing", b.String())
	}
}

func TestRenderNewSandboxKey(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	expires := now.Add(time.Hour)
	base := service.NewSandboxKey{
		SandboxKey: service.SandboxKey{
			ID:        "01a25828-3356-72d6-b172-b1a5610a44b0",
			Name:      "first-sandbox",
			Region:    service.Region{Slug: "my-host", Runtime: "docker", EndpointURL: "http://127.0.0.1:21212", Status: "ready"},
			TokenHint: "avm_…abcd",
			CreatedAt: now,
			ExpiresAt: &expires,
		},
		Token: "avm_secret",
		Env: map[string]string{
			"SB_API_URL":   "http://127.0.0.1:21212",
			"SB_API_TOKEN": "avm_secret",
		},
	}

	for _, tc := range []struct {
		name          string
		planCreated   bool
		wantUnlimited bool
	}{
		{"a new plan is unlimited", true, true},
		{"a reused plan keeps its limits", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			k := base
			k.Setup = &service.SandboxKeySetup{
				Workspace:   "default",
				Plan:        "default",
				Region:      "my-host",
				PlanCreated: tc.planCreated,
			}
			var b bytes.Buffer
			if err := renderNewSandboxKey(&b, k, now); err != nil {
				t.Fatal(err)
			}
			out := b.String()
			if got := strings.Contains(out, "(unlimited)"); got != tc.wantUnlimited {
				t.Errorf("(unlimited) present = %v, want %v:\n%s", got, tc.wantUnlimited, out)
			}
			if !strings.Contains(out, ": my-host (docker)") {
				t.Errorf("the region is not its slug and runtime:\n%s", out)
			}
			if strings.Contains(out, `"slug"`) || strings.Contains(out, `"runtime"`) {
				t.Errorf("the region still prints its nested object:\n%s", out)
			}
			if !strings.Contains(out, `local mode: created workspace "default" on plan "default"`) {
				t.Errorf("the notice is missing:\n%s", out)
			}
			if !strings.Contains(out, "SB_API_TOKEN=avm_secret") {
				t.Errorf("the token lines are missing:\n%s", out)
			}
		})
	}
}
