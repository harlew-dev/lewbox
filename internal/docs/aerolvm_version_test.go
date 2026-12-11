package docs_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/harlew-dev/lewbox/internal/aerolvm"
)

// versionToken is a vX.Y.Z version anywhere in a line, including inside a
// path such as ~/.cache/lewbox/aerolvm/v0.7.7/install.sh.
var versionToken = regexp.MustCompile(`\bv(\d+)\.(\d+)\.(\d+)\b`)

// oldestAerolVM is the oldest AerolVM release Lewbox supports. A version from
// here up is taken to be an AerolVM version; Lewbox's own releases are below
// it (lines about those are allowed anyway, see allowedContext).
var oldestAerolVM = [3]int{0, 6, 13}

// allowedContext are phrasings where an AerolVM version other than the pin is
// right: a minimum ("v0.7.0 or later"), a member too old ("older than
// v0.7.0"), a historical note ("verified on v0.7.0"), a known bug in named
// releases ("v0.7.1–v0.7.7 has a bug"), and Lewbox's own releases.
var allowedContext = []string{"or later", "older than", "verified on", "has a bug", "lewbox/releases", "LEWBOX_VERSION"}

// TestDocsNameThePinnedAerolVM fails when a docs page names an AerolVM
// version that is neither the pin nor one of the allowed phrasings, so moving
// the pin (scripts/aerolvm-update.sh) can't leave example output, defaults or
// links behind. The E2B compatibility page keeps one table per past release
// and is checked by TestE2BCompatibilityPageIsCurrent instead.
func TestDocsNameThePinnedAerolVM(t *testing.T) {
	skip := map[string]bool{"../../docs/platform/reference/e2b-compatibility.md": true}
	for _, book := range []string{"../../docs/platform", "../../docs/consumer"} {
		err := filepath.WalkDir(book, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") || skip[path] {
				return err
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for i, line := range strings.Split(string(raw), "\n") {
				for _, m := range versionToken.FindAllStringSubmatch(line, -1) {
					if m[0] == aerolvm.PinnedVersion || !atLeastOldest(m[1:]) || allowedLine(line) {
						continue
					}
					t.Errorf("%s:%d names AerolVM %s, but this build pins %s: update it, or say \"the pinned version\" and link docs/platform/reference/configuration.md#pinned-aerolvm-version",
						strings.TrimPrefix(path, "../../"), i+1, m[0], aerolvm.PinnedVersion)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func atLeastOldest(parts []string) bool {
	for i, p := range parts {
		n, _ := strconv.Atoi(p)
		if n != oldestAerolVM[i] {
			return n > oldestAerolVM[i]
		}
	}
	return true
}

func allowedLine(line string) bool {
	for _, s := range allowedContext {
		if strings.Contains(line, s) {
			return true
		}
	}
	return false
}
