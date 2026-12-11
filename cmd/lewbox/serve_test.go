package main

import (
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
)

func TestServeCreateLimitFlags(t *testing.T) {
	o := &serveOptions{}
	cmd := &cobra.Command{}
	addServeFlags(cmd, o)
	if o.limitWorkspacesPerHour != 5 || o.limitSandboxKeysPerHour != 100 || o.limitAdminKeysPerHour != 100 {
		t.Fatalf("defaults = %d, %d, %d, want 5, 100, 100",
			o.limitWorkspacesPerHour, o.limitSandboxKeysPerHour, o.limitAdminKeysPerHour)
	}
	for _, name := range []string{"limit-workspaces-per-hour", "limit-sandbox-keys-per-hour", "limit-admin-keys-per-hour"} {
		if cmd.Flags().Lookup(name) == nil {
			t.Errorf("flag --%s is missing", name)
		}
	}
	if err := cmd.Flags().Parse([]string{"--limit-workspaces-per-hour=3", "--limit-admin-keys-per-hour=0"}); err != nil {
		t.Fatal(err)
	}
	if o.limitWorkspacesPerHour != 3 || o.limitAdminKeysPerHour != 0 {
		t.Errorf("parsed limits = %d, %d", o.limitWorkspacesPerHour, o.limitAdminKeysPerHour)
	}
}

func TestServeCreateLimitEnv(t *testing.T) {
	t.Setenv("LEWBOX_LIMIT_WORKSPACES_PER_HOUR", "9")
	t.Setenv("LEWBOX_LIMIT_SANDBOX_KEYS_PER_HOUR", "0")
	t.Setenv("LEWBOX_LIMIT_ADMIN_KEYS_PER_HOUR", "soon")
	o := &serveOptions{}
	addServeFlags(&cobra.Command{}, o)
	if o.limitWorkspacesPerHour != 9 || o.limitSandboxKeysPerHour != 0 || o.limitAdminKeysPerHour != 100 {
		t.Errorf("env limits = %d, %d, %d, want 9, 0, 100 (an unreadable value keeps the default)",
			o.limitWorkspacesPerHour, o.limitSandboxKeysPerHour, o.limitAdminKeysPerHour)
	}
}

func TestParseAuditRetention(t *testing.T) {
	cases := []struct {
		in   string
		want time.Duration
	}{
		{"90d", 90 * 24 * time.Hour},
		{"12h", 12 * time.Hour},
		{"0", 0},
		{"forever", 0},
	}
	for _, c := range cases {
		got, err := parseAuditRetention(c.in)
		if err != nil {
			t.Errorf("%q: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("%q = %s, want %s", c.in, got, c.want)
		}
	}
	for _, bad := range []string{"", "-1d", "soon", "-1h"} {
		if _, err := parseAuditRetention(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestServeAddr(t *testing.T) {
	cases := []struct {
		name string
		args []string
		env  map[string]string
		want string
	}{
		{"default is loopback", nil, nil, "127.0.0.1:8080"},
		{"port is every interface, as before", []string{"--port", "9000"}, nil, ":9000"},
		{"LEWBOX_PORT is every interface, as before", nil, map[string]string{"LEWBOX_PORT": "9001"}, ":9001"},
		{"listen chooses the interface", []string{"--listen", ":8080"}, nil, ":8080"},
		{"LEWBOX_LISTEN chooses the interface", nil, map[string]string{"LEWBOX_LISTEN": "0.0.0.0:8080"}, "0.0.0.0:8080"},
		{"port beats LEWBOX_LISTEN", []string{"--port", "9002"}, map[string]string{"LEWBOX_LISTEN": "127.0.0.1:8080"}, ":9002"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("LEWBOX_PORT", "")
			t.Setenv("LEWBOX_LISTEN", "")
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			o := &serveOptions{}
			cmd := &cobra.Command{}
			addServeFlags(cmd, o)
			if err := cmd.Flags().Parse(tc.args); err != nil {
				t.Fatal(err)
			}
			got, err := o.addr(cmd)
			if err != nil || got != tc.want {
				t.Errorf("addr = %q, %v, want %q", got, err, tc.want)
			}
		})
	}
	o := &serveOptions{}
	cmd := &cobra.Command{}
	addServeFlags(cmd, o)
	if err := cmd.Flags().Parse([]string{"--port", "1", "--listen", ":2"}); err != nil {
		t.Fatal(err)
	}
	if _, err := o.addr(cmd); err == nil {
		t.Error("--port with --listen was accepted")
	}
}

func TestExposedWarning(t *testing.T) {
	proxy := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	for _, addr := range []string{"127.0.0.1:8080", "[::1]:8080", "localhost:8080", "127.0.0.2:80"} {
		if w := exposedWarning(addr, nil); w != "" {
			t.Errorf("%s warns: %s", addr, w)
		}
	}
	for _, addr := range []string{":8080", "0.0.0.0:8080", "[::]:8080", "10.0.0.5:8080"} {
		if w := exposedWarning(addr, nil); !strings.Contains(w, "plain HTTP on "+addr) {
			t.Errorf("%s does not warn: %q", addr, w)
		}
		if w := exposedWarning(addr, proxy); w != "" {
			t.Errorf("%s behind a trusted proxy warns: %s", addr, w)
		}
	}
}
