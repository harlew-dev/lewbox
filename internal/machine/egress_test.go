package machine

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"testing"
)

func TestDenyFloorWithoutResolvers(t *testing.T) {
	got := DenyFloor(nil)
	want := []string{"10.0.0.0/8", "100.64.0.0/10", "169.254.0.0/16", "172.16.0.0/12", "192.168.0.0/16", "224.0.0.0/4"}
	if len(got) != len(want) {
		t.Fatalf("floor = %v", got)
	}
	for i := range want {
		if got[i].String() != want[i] {
			t.Errorf("floor[%d] = %s, want %s", i, got[i], want[i])
		}
	}
}

// TestDenyFloorLeavesResolversOpen checks the cut-out exactly: every blocked
// address but the resolver stays covered, and nothing else is opened.
func TestDenyFloorLeavesResolversOpen(t *testing.T) {
	resolvers := []netip.Addr{
		netip.MustParseAddr("10.0.0.2"),           // an AWS VPC resolver
		netip.MustParseAddr("172.19.176.1"),       // a WSL gateway
		netip.MustParseAddr("127.0.0.53"),         // the systemd stub: not usable by a sandbox
		netip.MustParseAddr("1.1.1.1"),            // public: nothing to cut out
		netip.MustParseAddr("10.0.0.2"),           // listed twice
		netip.MustParseAddr("fd00::1"),            // IPv6: the floor is IPv4
		netip.MustParseAddr("::ffff:192.168.1.1"), // v4-mapped
	}
	floor := DenyFloor(resolvers)
	covered := func(a netip.Addr) bool {
		for _, p := range floor {
			if p.Contains(a) {
				return true
			}
		}
		return false
	}
	for _, open := range []string{"10.0.0.2", "172.19.176.1", "192.168.1.1"} {
		if covered(netip.MustParseAddr(open)) {
			t.Errorf("resolver %s is still blocked", open)
		}
	}
	for _, blocked := range []string{"10.0.0.0", "10.0.0.1", "10.0.0.3", "10.255.255.255", "172.19.176.0", "172.19.176.2",
		"172.16.0.1", "172.31.255.255", "192.168.1.0", "192.168.1.2", "192.168.0.1", "169.254.169.254", "100.64.0.1", "239.255.255.250"} {
		if !covered(netip.MustParseAddr(blocked)) {
			t.Errorf("%s is no longer blocked", blocked)
		}
	}
	for _, public := range []string{"1.1.1.1", "8.8.8.8", "172.32.0.1", "11.0.0.1"} {
		if covered(netip.MustParseAddr(public)) {
			t.Errorf("public %s is blocked", public)
		}
	}
	// No two prefixes overlap: each cut-out splits cleanly.
	for i := range floor {
		for j := i + 1; j < len(floor); j++ {
			if floor[i].Overlaps(floor[j]) {
				t.Errorf("%s overlaps %s", floor[i], floor[j])
			}
		}
	}
	// A /8 with one address cut out is 24 prefixes.
	n := 0
	for _, p := range floor {
		if netip.MustParsePrefix("10.0.0.0/8").Overlaps(p) {
			n++
		}
	}
	if n != 24 {
		t.Errorf("10.0.0.0/8 minus one address = %d prefixes, want 24", n)
	}
}

func TestParseNameservers(t *testing.T) {
	got := ParseNameservers("# comment\nnameserver 10.0.0.2\nsearch example.com\nnameserver fe80::1%eth0\nnameserver bogus\n  nameserver 1.1.1.1  \noptions edns0\n")
	want := []string{"10.0.0.2", "fe80::1", "1.1.1.1"}
	if len(got) != len(want) {
		t.Fatalf("nameservers = %v", got)
	}
	for i := range want {
		if got[i].String() != want[i] {
			t.Errorf("nameserver %d = %s, want %s", i, got[i], want[i])
		}
	}
}

func TestEgressContent(t *testing.T) {
	f := NodeFiles{Runtime: "docker", Advanced: AdvancedSettings{BlockPrivateEgress: true},
		Resolvers: []netip.Addr{netip.MustParseAddr("192.168.1.1")}}
	content := f.EgressContent()
	for _, want := range []string{"version: 1\ndeny_cidrs:\n", "  - 10.0.0.0/8\n", "  - 192.168.0.0/24\n", "  - 192.168.1.0/32\n", "# Left open for DNS: 192.168.1.1\n"} {
		if !strings.Contains(content, want) {
			t.Errorf("egress file has no %q:\n%s", want, content)
		}
	}
	if strings.Contains(content, "default_policy") || strings.Contains(content, "ceiling") {
		t.Errorf("egress file sets more than a deny floor:\n%s", content)
	}
	if !strings.Contains(f.EnvFileContent(), "SB_EGRESS_OPERATOR_FILE="+EgressFile+"\n") {
		t.Errorf("env file does not name the egress file: %q", f.EnvFileContent())
	}
	f.Advanced.BlockPrivateEgress = false
	if strings.Contains(f.EnvFileContent(), "SB_EGRESS_OPERATOR_FILE") {
		t.Errorf("env file names the egress file with the guard off: %q", f.EnvFileContent())
	}
}

// fileRunner is a Runner over an in-memory file system: cat reads, install
// from stdin writes, rm -f removes; everything else succeeds.
type fileRunner struct {
	files map[string]string
	ran   []string
}

func (r *fileRunner) Run(_ context.Context, cmd Cmd) error {
	r.ran = append(r.ran, cmd.Display())
	switch cmd.Name {
	case "install":
		b := new(strings.Builder)
		if cmd.Stdin != nil {
			buf := make([]byte, 4096)
			for {
				n, err := cmd.Stdin.Read(buf)
				b.Write(buf[:n])
				if err != nil {
					break
				}
			}
		}
		r.files[cmd.Args[len(cmd.Args)-1]] = b.String()
	case "rm":
		delete(r.files, cmd.Args[len(cmd.Args)-1])
	}
	return nil
}

func (r *fileRunner) Output(_ context.Context, cmd Cmd) ([]byte, error) {
	r.ran = append(r.ran, cmd.Display())
	switch cmd.Name {
	case "cat":
		content, ok := r.files[cmd.Args[0]]
		if !ok {
			return nil, errors.New("no such file")
		}
		return []byte(content), nil
	case "systemctl":
		return []byte("active\n"), nil
	}
	return nil, nil
}

func TestApplySettingsEgressFile(t *testing.T) {
	health := healthServer(t)
	r := &fileRunner{files: map[string]string{
		"/etc/resolv.conf":                 "nameserver 127.0.0.53\n",
		"/run/systemd/resolve/resolv.conf": "nameserver 10.0.0.2\n",
	}}
	on := NodeFiles{Runtime: "docker", Advanced: AdvancedSettings{BlockPrivateEgress: true}}
	changed, err := ApplySettings(context.Background(), r, health, nil, nil, on)
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Error("first apply reported no change")
	}
	got := r.files[EgressFile]
	if !strings.Contains(got, "# Left open for DNS: 10.0.0.2\n") || strings.Contains(got, "  - 10.0.0.0/8\n") {
		t.Errorf("egress file does not leave the upstream resolver open:\n%s", got)
	}
	// The egress file is written before the env file that names it.
	egressAt, envAt := -1, -1
	for i, line := range r.ran {
		if strings.Contains(line, "install") && strings.Contains(line, EgressFile) {
			egressAt = i
		}
		if strings.Contains(line, "install") && strings.Contains(line, EnvironmentFile) {
			envAt = i
		}
	}
	if egressAt < 0 || envAt < 0 || egressAt > envAt {
		t.Errorf("egress file at %d, env file at %d: %v", egressAt, envAt, r.ran)
	}

	// Applying the same again changes nothing.
	if changed, err := ApplySettings(context.Background(), r, health, nil, nil, on); err != nil || changed {
		t.Errorf("second apply: changed=%v err=%v", changed, err)
	}

	// Turning it off removes the file and the env line.
	off := NodeFiles{Runtime: "docker"}
	if changed, err := ApplySettings(context.Background(), r, health, nil, nil, off); err != nil || !changed {
		t.Errorf("turning it off: changed=%v err=%v", changed, err)
	}
	if _, ok := r.files[EgressFile]; ok {
		t.Error("the egress file is still there with the guard off")
	}
	if strings.Contains(r.files[EnvironmentFile], "SB_EGRESS_OPERATOR_FILE") {
		t.Error("the env file still names the egress file")
	}
}

// healthServer answers /health like a running sandboxd.
func healthServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":"ok","version":"v0.7.7"}`))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestWildcardPorts(t *testing.T) {
	ss := `LISTEN 0      4096       127.0.0.1:21212      0.0.0.0:*    
LISTEN 0      4096         0.0.0.0:15080      0.0.0.0:*    
LISTEN 0      4096               *:80               *:*    
LISTEN 0      4096            [::]:15080         [::]:*    
LISTEN 0      4096       127.0.0.1:2220       0.0.0.0:*    
LISTEN 0      128      172.17.0.1:53054      0.0.0.0:*    
LISTEN 0      4096   127.0.0.53%lo:53         0.0.0.0:*    
garbage
`
	got := WildcardPorts(ss)
	if len(got) != 2 || got[0] != 80 || got[1] != 15080 {
		t.Errorf("wildcard ports = %v, want [80 15080]", got)
	}
}

func TestLoopbackOnly(t *testing.T) {
	for _, tc := range []struct {
		state State
		want  bool
	}{
		{State{Mode: ModeLocal}, true},
		{State{Mode: ModePublicHost, PublicHost: "127.0.0.1"}, true},
		{State{Mode: ModePublicHost, PublicHost: "::1"}, true},
		{State{Mode: ModePublicHost, PublicHost: "10.0.0.7"}, false},
		{State{Mode: ModePublicHost, PublicHost: "sandbox.example.com"}, false},
		{State{Mode: ModeDomain, Domain: "eu.example.com"}, false},
	} {
		if got := tc.state.LoopbackOnly(); got != tc.want {
			t.Errorf("%+v loopback only = %v, want %v", tc.state, got, tc.want)
		}
	}
	env := NodeFiles{Runtime: "docker", LoopbackOnly: true}.EnvFileContent()
	for _, want := range []string{"SB_API_HOST=127.0.0.1\n", "SB_SSH_LISTEN_ADDR=127.0.0.1:2220\n", "SB_CLUSTER_JOIN_LISTEN_ADDR=127.0.0.1:7003\n"} {
		if !strings.Contains(env, want) {
			t.Errorf("loopback env has no %q:\n%s", want, env)
		}
	}
	if strings.Contains(NodeFiles{Runtime: "docker"}.EnvFileContent(), "SB_API_HOST") {
		t.Error("a reachable node's env binds the API")
	}
}

func TestCheckWSL(t *testing.T) {
	wsl := func(systemd bool, nets ...string) Env {
		return Env{
			ReadFile: func(name string) ([]byte, error) {
				if name == "/proc/sys/kernel/osrelease" {
					return []byte("6.18.58.1-microsoft-standard-WSL2\n"), nil
				}
				return nil, errors.New("no")
			},
			Stat: func(name string) (os.FileInfo, error) {
				if systemd && name == "/run/systemd/system" {
					return nil, nil
				}
				return nil, os.ErrNotExist
			},
			InterfaceNets: func() ([]netip.Prefix, error) {
				var out []netip.Prefix
				for _, n := range nets {
					out = append(out, netip.MustParsePrefix(n))
				}
				return out, nil
			},
		}
	}
	notWSL := Env{ReadFile: func(string) ([]byte, error) { return []byte("6.8.0-generic"), nil }}
	if _, ok := checkWSL(notWSL, CheckOptions{}); ok {
		t.Error("a check on a machine that isn't WSL")
	}
	if c, ok := checkWSL(wsl(false), CheckOptions{}); !ok || c.OK || !strings.Contains(c.Detail, "systemd=true") {
		t.Errorf("WSL without systemd = %+v", c)
	}
	if c, _ := checkWSL(wsl(true, "172.16.0.0/20", "127.0.0.0/8"), CheckOptions{Runtime: "firecracker"}); c.OK || !strings.Contains(c.Detail, "overlaps") {
		t.Errorf("overlapping WSL network = %+v", c)
	}
	if c, _ := checkWSL(wsl(true, "172.19.176.0/20"), CheckOptions{Runtime: "firecracker", Mode: ModePublicHost, PublicHost: "127.0.0.1"}); !c.OK || strings.Contains(c.Detail, "changes") {
		t.Errorf("WSL with loopback = %+v", c)
	}
	if c, _ := checkWSL(wsl(true, "172.19.176.0/20"), CheckOptions{Runtime: "docker", Mode: ModePublicHost, PublicHost: "172.19.180.5"}); !c.OK || !strings.Contains(c.Detail, "changes on every restart") {
		t.Errorf("WSL with its own address = %+v", c)
	}
}
