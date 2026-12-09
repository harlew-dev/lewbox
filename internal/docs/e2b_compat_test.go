package docs_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/harlew-dev/lewbox/internal/aerolvm"
)

// e2bHeading is one release table's heading on the compatibility page.
var e2bHeading = regexp.MustCompile(`(?m)^## lewbox (v\S+) · AerolVM (v\S+) · e2b \(JS\) (\S+)$`)

// TestE2BCompatibilityPageIsCurrent keeps "drop-in" honest: the newest table
// must name the AerolVM release this build pins, so bumping the pin without
// regenerating the page fails make test.
func TestE2BCompatibilityPageIsCurrent(t *testing.T) {
	raw, err := os.ReadFile("../../docs/platform/reference/e2b-compatibility.md")
	if err != nil {
		t.Fatalf("read the page: %v", err)
	}
	headings := e2bHeading.FindAllSubmatchIndex(raw, -1)
	if len(headings) == 0 {
		t.Fatal("no release table heading; run make e2b-compat")
	}
	newest := headings[0]
	if got, want := string(raw[newest[4]:newest[5]]), aerolvm.PinnedVersion; got != want {
		t.Errorf("the newest table is for AerolVM %s, but this build pins %s; run make e2b-compat", got, want)
	}
	if version := string(raw[newest[6]:newest[7]]); version != "2.50.0" {
		t.Errorf("the newest table is for e2b %s, but the conformance check uses 2.50.0", version)
	}

	end := len(raw)
	if len(headings) > 1 {
		end = headings[1][0]
	}
	section := string(raw[newest[0]:end])
	rows := 0
	for _, line := range strings.Split(section, "\n") {
		if !strings.HasPrefix(line, "| ") || strings.HasPrefix(line, "| Capability") || strings.HasPrefix(line, "|---") {
			continue
		}
		rows++
	}
	if rows == 0 {
		t.Error("the newest table has no capability rows")
	}
}
