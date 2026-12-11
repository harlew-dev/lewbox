package machine

import (
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// PrivateEgressRanges are the networks a cluster that blocks private egress
// keeps every sandbox off: RFC 1918, link-local (which holds the cloud
// metadata service), carrier-grade NAT (Tailscale and other overlays) and
// multicast. AerolVM's deny floor takes IPv4 only; its sandboxes have no
// IPv6.
var PrivateEgressRanges = []netip.Prefix{
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("224.0.0.0/4"),
}

// resolvConfs are the files AerolVM reads its sandboxes' DNS servers from:
// the host's, and systemd-resolved's upstream list for a host whose own
// points at the 127.0.0.53 stub.
var resolvConfs = []string{"/etc/resolv.conf", "/run/systemd/resolve/resolv.conf"}

// EgressContent is the AerolVM egress operator file for a cluster that
// blocks private egress: a deny floor of PrivateEgressRanges with each of the
// node's DNS servers cut out. The floor holds for every sandbox whatever
// egress policy its create sets, which AerolVM's own private-range default
// (SB_EGRESS_BLOCK_PRIVATE_BY_DEFAULT) does not. It changes nothing else:
// with no default_policy, sandboxes without a policy stay open to the rest.
func (f NodeFiles) EgressContent() string {
	var b strings.Builder
	b.WriteString("# Written by Lewbox: sandboxes may not reach private networks.\n")
	b.WriteString("# Turn it off per cluster with: lewbox cluster set <slug> --block-private-egress=false\n")
	if open := openResolvers(f.Resolvers); len(open) > 0 {
		names := make([]string, len(open))
		for i, a := range open {
			names[i] = a.String()
		}
		b.WriteString("# Left open for DNS: " + strings.Join(names, ", ") + "\n")
	}
	b.WriteString("version: 1\ndeny_cidrs:\n")
	for _, p := range DenyFloor(f.Resolvers) {
		b.WriteString("  - " + p.String() + "\n")
	}
	return b.String()
}

// DenyFloor is PrivateEgressRanges with each IPv4 resolver inside them cut
// out, in address order.
func DenyFloor(resolvers []netip.Addr) []netip.Prefix {
	out := slices.Clone(PrivateEgressRanges)
	for _, r := range openResolvers(resolvers) {
		var next []netip.Prefix
		for _, p := range out {
			next = append(next, exclude(p, r)...)
		}
		out = next
	}
	slices.SortFunc(out, func(a, b netip.Prefix) int {
		if c := a.Addr().Compare(b.Addr()); c != 0 {
			return c
		}
		return a.Bits() - b.Bits()
	})
	return out
}

// openResolvers are the resolvers the floor must leave open: IPv4, not
// loopback (a sandbox can't use the host's stub), inside a blocked range,
// sorted and without repeats.
func openResolvers(resolvers []netip.Addr) []netip.Addr {
	var out []netip.Addr
	for _, r := range resolvers {
		r = r.Unmap()
		if !r.Is4() || r.IsLoopback() || r.IsUnspecified() {
			continue
		}
		if !slices.ContainsFunc(PrivateEgressRanges, func(p netip.Prefix) bool { return p.Contains(r) }) {
			continue
		}
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b netip.Addr) int { return a.Compare(b) })
	return slices.Compact(out)
}

// exclude returns p without addr, as the fewest prefixes: p itself when addr
// is outside it, nothing when p is that one address.
func exclude(p netip.Prefix, addr netip.Addr) []netip.Prefix {
	if !p.Contains(addr) {
		return []netip.Prefix{p}
	}
	var out []netip.Prefix
	for bits := p.Bits(); bits < addr.BitLen(); bits++ {
		// Split p's current half into two at bits+1 and keep the half
		// that does not hold addr.
		half, _ := addr.Prefix(bits + 1)
		out = append(out, sibling(half))
	}
	return out
}

// sibling is the other half of half's parent prefix.
func sibling(half netip.Prefix) netip.Prefix {
	a := half.Addr().As4()
	bit := half.Bits() - 1
	a[bit/8] ^= 0x80 >> (bit % 8)
	return netip.PrefixFrom(netip.AddrFrom4(a), half.Bits())
}

// nodeResolvers reads the node's DNS servers. A missing file is no servers.
func nodeResolvers(output func(Cmd) ([]byte, error)) []netip.Addr {
	out := []netip.Addr{}
	for _, path := range resolvConfs {
		content, err := output(Cmd{Name: "cat", Args: []string{path}})
		if err != nil {
			continue
		}
		out = append(out, ParseNameservers(string(content))...)
	}
	return out
}

// ParseNameservers reads the nameserver lines of a resolv.conf.
func ParseNameservers(content string) []netip.Addr {
	var out []netip.Addr
	for _, line := range strings.Split(content, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "nameserver" {
			continue
		}
		if a, err := netip.ParseAddr(fields[1]); err == nil {
			out = append(out, a.WithZone(""))
		}
	}
	return out
}

// WildcardPorts reads `ss -ltnH` output and returns the TCP ports listening
// on every interface (0.0.0.0, [::] or *), sorted and without repeats.
func WildcardPorts(ssOutput string) []int {
	seen := map[int]bool{}
	var out []int
	for _, line := range strings.Split(ssOutput, "\n") {
		fields := strings.Fields(line)
		// State Recv-Q Send-Q Local:Port Peer:Port [Process]
		if len(fields) < 4 {
			continue
		}
		local := fields[3]
		i := strings.LastIndexByte(local, ':')
		if i < 0 {
			continue
		}
		host, port := local[:i], local[i+1:]
		host = strings.TrimSuffix(host, "%lo")
		if host != "0.0.0.0" && host != "[::]" && host != "*" && host != "[::ffff:0.0.0.0]" {
			continue
		}
		n, err := strconv.Atoi(port)
		if err != nil || seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}
