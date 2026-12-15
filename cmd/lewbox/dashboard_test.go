package main

import (
	"strings"
	"testing"
)

const orchestratorAliasWarning = "Warning: \"lewbox orchestrator\" is now \"lewbox dashboard\"\n"

func TestHelpListsDashboardNotOrchestrator(t *testing.T) {
	out, errOut, code := cliTest(t, "", "--help")
	if code != 0 {
		t.Fatalf("help: exit %d: %s", code, errOut)
	}
	if !strings.Contains(out, "dashboard") {
		t.Errorf("help does not list dashboard:\n%s", out)
	}
	if strings.Contains(out, "orchestrator") {
		t.Errorf("help lists orchestrator:\n%s", out)
	}
}

func TestBareDashboardPrintsHelp(t *testing.T) {
	out, errOut, code := cliTest(t, "", "dashboard")
	if code != 0 {
		t.Fatalf("dashboard: exit %d: %s", code, errOut)
	}
	for _, want := range []string{"Usage:", "dashboard", "serve", "status"} {
		if !strings.Contains(out, want) {
			t.Errorf("dashboard help does not contain %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "--port") {
		t.Errorf("bare dashboard has serve flags:\n%s", out)
	}
	if errOut != "" {
		t.Errorf("bare dashboard wrote to stderr: %q", errOut)
	}
}

func TestOrchestratorStatusAliasMatchesDashboard(t *testing.T) {
	for _, jsonMode := range []bool{false, true} {
		name := "default"
		if jsonMode {
			name = "json"
		}
		t.Run(name, func(t *testing.T) {
			args := []string{"status", "--port", "1"}
			if jsonMode {
				args = append(args, "--json")
			}
			dashOut, dashErr, dashCode := cliTest(t, "", append([]string{"dashboard"}, args...)...)
			orchOut, orchErr, orchCode := cliTest(t, "", append([]string{"orchestrator"}, args...)...)
			if dashCode != orchCode {
				t.Errorf("exit codes differ: dashboard %d, orchestrator %d", dashCode, orchCode)
			}
			if dashOut != orchOut {
				t.Errorf("stdout differs:\ndashboard: %q\norchestrator: %q", dashOut, orchOut)
			}
			if dashErr != "" {
				t.Errorf("dashboard status wrote to stderr: %q", dashErr)
			}
			if orchErr != orchestratorAliasWarning {
				t.Errorf("orchestrator stderr = %q, want %q", orchErr, orchestratorAliasWarning)
			}
			if strings.Contains(dashOut, "Warning:") || strings.Contains(dashOut, "orchestrator") {
				t.Errorf("warning leaked to stdout: %q", dashOut)
			}
		})
	}
}

func TestServeCommandPaths(t *testing.T) {
	// --port with --listen is rejected by runServe before it opens the
	// database, so reaching that error proves the command reached serving.
	badFlags := []string{"--port", "1", "--listen", ":2"}
	cases := []struct {
		name        string
		args        []string
		wantWarning bool
	}{
		{"dashboard serve", append([]string{"dashboard", "serve"}, badFlags...), false},
		{"orchestrator bare", append([]string{"orchestrator"}, badFlags...), true},
		{"orchestrator serve", append([]string{"orchestrator", "serve"}, badFlags...), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errOut, code := cliTest(t, "", tc.args...)
			if code != 2 {
				t.Fatalf("exit %d, want 2: %s", code, errOut)
			}
			if !strings.Contains(errOut, "--port and --listen") {
				t.Errorf("did not reach runServe: %s", errOut)
			}
			warnings := strings.Count(errOut, orchestratorAliasWarning)
			if tc.wantWarning && warnings != 1 {
				t.Errorf("warnings = %d, want 1: %q", warnings, errOut)
			}
			if !tc.wantWarning && strings.Contains(errOut, "Warning:") {
				t.Errorf("unexpected warning: %q", errOut)
			}
		})
	}
}

func TestOrchestratorHelpHasNoWarning(t *testing.T) {
	out, errOut, code := cliTest(t, "", "orchestrator", "--help")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if errOut != "" {
		t.Errorf("stderr = %q, want empty", errOut)
	}
	if !strings.Contains(out, "Usage:") {
		t.Errorf("help output = %q", out)
	}
}
