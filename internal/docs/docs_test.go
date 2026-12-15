package docs_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	docsfs "github.com/harlew-dev/lewbox/docs"
	"github.com/harlew-dev/lewbox/internal/docs"
)

func load(t *testing.T, files fstest.MapFS) *docs.Site {
	t.Helper()
	site, err := docs.Load(files)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return site
}

func TestFrontMatter(t *testing.T) {
	site := load(t, fstest.MapFS{
		"_nav.md":   {Data: []byte("# Docs\n")},
		"README.md": {Data: []byte("---\ntitle: Home\ndescription: 'The index'\n---\n\nWelcome.\n")},
		"quoted.md": {Data: []byte("---\ntitle: \"Quoted title\"\ndescription: Plain\n---\n\nBody.\n")},
	})

	page, ok := site.Page("")
	if !ok {
		t.Fatal("home page missing")
	}
	if page.Title != "Home" || page.Description != "The index" {
		t.Fatalf("home title/description = %q/%q", page.Title, page.Description)
	}
	if strings.Contains(page.Markdown, "title:") || strings.Contains(page.Markdown, "---") {
		t.Fatalf("front matter not stripped: %q", page.Markdown)
	}
	if !strings.Contains(page.Markdown, "Welcome.") {
		t.Fatalf("body missing: %q", page.Markdown)
	}

	quoted, ok := site.Page("quoted")
	if !ok {
		t.Fatal("quoted page missing")
	}
	if quoted.Title != "Quoted title" {
		t.Fatalf("quoted title = %q", quoted.Title)
	}
}

func TestHeadingFallback(t *testing.T) {
	site := load(t, fstest.MapFS{
		"_nav.md":     {Data: []byte("# Docs\n")},
		"plain.md":    {Data: []byte("Intro paragraph.\n\n# Real title\n\nText after.\n")},
		"fenced.md":   {Data: []byte("```\n# Not a title\n```\n\n# Later title\n\nText.\n")},
		"untitled.md": {Data: []byte("No heading here.\n")},
	})

	plain, _ := site.Page("plain")
	if plain.Title != "Real title" {
		t.Fatalf("title = %q", plain.Title)
	}
	if strings.Contains(plain.Markdown, "# Real title") {
		t.Fatalf("H1 not removed: %q", plain.Markdown)
	}
	if !strings.Contains(plain.Markdown, "Intro paragraph.") || !strings.Contains(plain.Markdown, "Text after.") {
		t.Fatalf("body damaged: %q", plain.Markdown)
	}

	fenced, _ := site.Page("fenced")
	if fenced.Title != "Later title" {
		t.Fatalf("fenced title = %q", fenced.Title)
	}
	if !strings.Contains(fenced.Markdown, "# Not a title") {
		t.Fatalf("heading inside a fence was removed: %q", fenced.Markdown)
	}
	if strings.Contains(fenced.Markdown, "# Later title") {
		t.Fatalf("H1 outside a fence was not removed: %q", fenced.Markdown)
	}

	untitled, _ := site.Page("untitled")
	if untitled.Title != "untitled" {
		t.Fatalf("fallback title = %q", untitled.Title)
	}
}

func TestNavAndLinks(t *testing.T) {
	site := load(t, fstest.MapFS{
		"_nav.md": {Data: []byte("# Docs\n\n" +
			"## Get started\n" +
			"- [Quickstart](getting-started/quickstart.md)\n" +
			"- [Concepts](getting-started/concepts.md#top)\n" +
			"- [Repo](../AGENTS.md)\n" +
			"- [Web](https://example.com)\n\n" +
			"## Empty\n\nNo bullets here.\n\n" +
			"## Reference\n" +
			"- [CLI](reference/cli.md)\n")},
		"README.md":                     {Data: []byte("---\ntitle: Home\n---\n\nWelcome.\n")},
		"getting-started/quickstart.md": {Data: []byte("---\ntitle: Quickstart\ndescription: One machine\n---\n\nStart.\n")},
		"getting-started/concepts.md":   {Data: []byte("---\ntitle: Concepts\ndescription: The ideas\n---\n\nIdeas.\n")},
		"reference/cli.md":              {Data: []byte("---\ntitle: CLI\ndescription: Every flag\n---\n\nFlags.\n")},
	})

	nav := site.Nav()
	if len(nav.Groups) != 2 {
		t.Fatalf("groups = %+v", nav.Groups)
	}
	if nav.Groups[0].Title != "Get started" || nav.Groups[1].Title != "Reference" {
		t.Fatalf("group titles = %q, %q", nav.Groups[0].Title, nav.Groups[1].Title)
	}

	items := nav.Groups[0].Items
	if len(items) != 3 {
		t.Fatalf("first group items = %+v", items)
	}
	if items[0].Title != "Quickstart" || items[0].Path != "getting-started/quickstart" || items[0].Description != "One machine" {
		t.Fatalf("first item = %+v", items[0])
	}
	if items[1].Path != "getting-started/concepts" || items[1].Description != "The ideas" {
		t.Fatalf("fragment item = %+v", items[1])
	}
	if items[2].Title != "Repo" || items[2].Path != "" || items[2].External != "AGENTS.md" || items[2].Description != "" {
		t.Fatalf("external item = %+v", items[2])
	}

	first, _ := site.Page("getting-started/quickstart")
	if first.Prev != nil {
		t.Fatalf("first page has prev: %+v", first.Prev)
	}
	if first.Next == nil || first.Next.Path != "getting-started/concepts" {
		t.Fatalf("first page next = %+v", first.Next)
	}
	second, _ := site.Page("getting-started/concepts")
	if second.Prev == nil || second.Prev.Title != "Quickstart" {
		t.Fatalf("second page prev = %+v", second.Prev)
	}
	if second.Next == nil || second.Next.Path != "reference/cli" {
		t.Fatalf("second page next = %+v", second.Next)
	}
	last, _ := site.Page("reference/cli")
	if last.Next != nil {
		t.Fatalf("last page has next: %+v", last.Next)
	}

	home, _ := site.Page("")
	if home.Next == nil || home.Next.Path != "getting-started/quickstart" {
		t.Fatalf("home next = %+v", home.Next)
	}
}

func TestPagePathNormalisation(t *testing.T) {
	site := load(t, fstest.MapFS{
		"_nav.md":              {Data: []byte("# Docs\n")},
		"README.md":            {Data: []byte("Home.\n")},
		"getting-started/a.md": {Data: []byte("A.\n")},
		"design/archive/b.md":  {Data: []byte("B.\n")},
		"folder/README.md":     {Data: []byte("---\ntitle: Folder\n---\n\nFolder.\n")},
	})

	for _, p := range []string{"getting-started/a", "/getting-started/a", "getting-started/a.md", "getting-started/a/"} {
		if _, ok := site.Page(p); !ok {
			t.Errorf("Page(%q) not found", p)
		}
	}
	if _, ok := site.Page("design/archive/b"); !ok {
		t.Error("nested page not found")
	}
	if page, ok := site.Page("folder"); !ok || page.Title != "Folder" {
		t.Errorf("folder README not mapped: %+v %v", page, ok)
	}
	for _, p := range []string{"../AGENTS", "getting-started/../../secret", `getting-started\a`, "getting-started\x00a", "missing"} {
		if _, ok := site.Page(p); ok {
			t.Errorf("Page(%q) unexpectedly found", p)
		}
	}
}

func TestEmbeddedDocs(t *testing.T) {
	consumer, platform, err := docs.LoadBooks(docsfs.FS)
	if err != nil {
		t.Fatalf("LoadBooks: %v", err)
	}

	checkBook(t, consumer, []string{"Get started", "Sandboxes", "Usage", "Reference"})
	checkBook(t, platform, []string{"Get started", "Set up", "Clusters", "Accounts", "Operations", "Reference"})

	if _, ok := consumer.Page("reference/management-api"); !ok {
		t.Error("consumer reference/management-api is missing")
	}
	if _, ok := platform.Page("reference/cli"); !ok {
		t.Error("platform reference/cli is missing")
	}
	if _, ok := consumer.Page("reference/cli"); ok {
		t.Error("consumer book has the platform CLI reference")
	}
	if _, ok := platform.Page("sandboxes/api-keys"); ok {
		t.Error("platform book has a consumer page")
	}
}

// checkBook fails when a book's nav is empty, a nav item points at no page, or
// a required group is missing.
func checkBook(t *testing.T, site *docs.Site, wantGroups []string) {
	t.Helper()
	nav := site.Nav()
	if len(nav.Groups) == 0 {
		t.Fatal("book has an empty nav")
	}
	groups := make(map[string]bool)
	resolved := 0
	for _, group := range nav.Groups {
		groups[group.Title] = true
		for _, item := range group.Items {
			if item.Path == "" {
				continue
			}
			if _, ok := site.Page(item.Path); !ok {
				t.Errorf("nav item %q points at missing page %q", item.Title, item.Path)
			}
			resolved++
		}
	}
	if resolved == 0 {
		t.Fatal("no nav item resolves to a page")
	}
	for _, want := range wantGroups {
		if !groups[want] {
			t.Errorf("nav is missing group %q", want)
		}
	}
}

func TestCrossBookLinksLoad(t *testing.T) {
	consumer, platform, err := docs.LoadBooks(fstest.MapFS{
		"consumer/_nav.md":       {Data: []byte("# Customer\n")},
		"consumer/README.md":     {Data: []byte("---\ntitle: Customer\n---\n\nSee the [platform book](../platform/README.md).\n")},
		"consumer/quickstart.md": {Data: []byte("---\ntitle: Quickstart\n---\n\nBack to the [platform book](../platform/README.md).\n")},
		"platform/_nav.md":       {Data: []byte("# Platform\n")},
		"platform/README.md":     {Data: []byte("---\ntitle: Platform\n---\n\nSee the [customer book](../consumer/README.md).\n")},
		"platform/install.md":    {Data: []byte("---\ntitle: Install\n---\n\nBack to the [customer book](../consumer/README.md).\n")},
	})
	if err != nil {
		t.Fatalf("LoadBooks: %v", err)
	}
	if len(consumer.Nav().Groups) != 0 {
		t.Fatalf("consumer nav = %+v", consumer.Nav().Groups)
	}
	page, ok := consumer.Page("quickstart")
	if !ok {
		t.Fatal("consumer quickstart missing")
	}
	if !strings.Contains(page.Markdown, "../platform/README.md") {
		t.Fatalf("cross-book link changed: %q", page.Markdown)
	}
	if _, ok := platform.Page("install"); !ok {
		t.Fatal("platform install missing")
	}
}

func TestNavErrors(t *testing.T) {
	t.Run("missing nav", func(t *testing.T) {
		if _, err := docs.Load(fstest.MapFS{
			"README.md": {Data: []byte("---\ntitle: Home\n---\n\nHome.\n")},
		}); err == nil {
			t.Fatal("Load succeeded without _nav.md")
		}
	})
	t.Run("missing page", func(t *testing.T) {
		if _, err := docs.Load(fstest.MapFS{
			"_nav.md":   {Data: []byte("# Docs\n\n## Start\n- [Missing](missing.md)\n")},
			"README.md": {Data: []byte("---\ntitle: Home\n---\n\nHome.\n")},
		}); err == nil {
			t.Fatal("Load succeeded with a bullet to a missing page")
		}
	})
	t.Run("two sections", func(t *testing.T) {
		if _, err := docs.Load(fstest.MapFS{
			"_nav.md":  {Data: []byte("# Docs\n\n## One\n- [Guide](guide.md)\n\n## Two\n- [Guide](guide.md)\n")},
			"guide.md": {Data: []byte("---\ntitle: Guide\n---\n\nGuide.\n")},
		}); err == nil {
			t.Fatal("Load succeeded with a page in two sections")
		}
	})
	t.Run("nav file not served", func(t *testing.T) {
		site := load(t, fstest.MapFS{
			"_nav.md":  {Data: []byte("# Docs\n\n## One\n- [Guide](guide.md)\n")},
			"guide.md": {Data: []byte("---\ntitle: Guide\n---\n\nGuide.\n")},
		})
		if _, ok := site.Page("_nav"); ok {
			t.Fatal("_nav.md was served as a page")
		}
	})
}

func TestUnlistedPageIsServed(t *testing.T) {
	site := load(t, fstest.MapFS{
		"_nav.md":   {Data: []byte("# Docs\n\n## One\n- [Listed](listed.md)\n")},
		"listed.md": {Data: []byte("---\ntitle: Listed\n---\n\nListed.\n")},
		"hidden.md": {Data: []byte("---\ntitle: Hidden\n---\n\nHidden.\n")},
	})
	if _, ok := site.Page("hidden"); !ok {
		t.Fatal("unlisted page is not served")
	}
	nav := site.Nav()
	if len(nav.Groups) != 1 || len(nav.Groups[0].Items) != 1 || nav.Groups[0].Items[0].Path != "listed" {
		t.Fatalf("nav = %+v", nav)
	}
}

type goldenItem struct {
	Title    string `json:"title"`
	Path     string `json:"path,omitempty"`
	External string `json:"external,omitempty"`
}

type goldenGroup struct {
	Title string       `json:"title"`
	Items []goldenItem `json:"items"`
}

type goldenNav struct {
	Groups []goldenGroup `json:"groups"`
}

func navGolden(nav docs.Nav) goldenNav {
	out := goldenNav{Groups: []goldenGroup{}}
	for _, group := range nav.Groups {
		g := goldenGroup{Title: group.Title, Items: []goldenItem{}}
		for _, item := range group.Items {
			g.Items = append(g.Items, goldenItem{Title: item.Title, Path: item.Path, External: item.External})
		}
		out.Groups = append(out.Groups, g)
	}
	return out
}

func TestGoldenNav(t *testing.T) {
	consumer, platform, err := docs.LoadBooks(docsfs.FS)
	if err != nil {
		t.Fatalf("LoadBooks: %v", err)
	}
	for name, site := range map[string]*docs.Site{"consumer": consumer, "platform": platform} {
		raw, err := os.ReadFile(path.Join("testdata", name+"-nav.json"))
		if err != nil {
			t.Fatalf("read golden %s: %v", name, err)
		}
		var want goldenNav
		if err := json.Unmarshal(raw, &want); err != nil {
			t.Fatalf("decode golden %s: %v", name, err)
		}
		if got := navGolden(site.Nav()); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s nav = %+v, want %+v", name, got, want)
		}
	}
}

func rawFrontMatter(t *testing.T, raw string) map[string]string {
	t.Helper()
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		t.Fatal("missing front matter")
	}
	fields := make(map[string]string)
	closed := false
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "---" {
			closed = true
			break
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			t.Fatalf("bad front matter line %q", line)
		}
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		fields[strings.TrimSpace(key)] = value
	}
	if !closed {
		t.Fatal("unclosed front matter")
	}
	return fields
}

func TestRealBookFrontMatterMatchesNav(t *testing.T) {
	consumer, platform, err := docs.LoadBooks(docsfs.FS)
	if err != nil {
		t.Fatalf("LoadBooks: %v", err)
	}
	books := map[string]*docs.Site{"consumer": consumer, "platform": platform}
	for dir, site := range books {
		pages := make(map[string]map[string]string)
		err := fs.WalkDir(docsfs.FS, dir, func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(name, ".md") {
				return err
			}
			if path.Base(name) == "_nav.md" {
				return nil
			}
			raw, err := fs.ReadFile(docsfs.FS, name)
			if err != nil {
				return err
			}
			fields := rawFrontMatter(t, string(raw))
			for _, key := range []string{"title", "description", "order"} {
				if fields[key] == "" {
					t.Errorf("%s: missing front matter %q", name, key)
				}
			}
			if _, err := strconv.Atoi(fields["order"]); err != nil {
				t.Errorf("%s: order %q is not an integer", name, fields["order"])
			}
			rel := strings.TrimPrefix(name, dir+"/")
			rel = strings.TrimSuffix(rel, ".md")
			if rel == "README" {
				rel = ""
			}
			pages[rel] = fields
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", dir, err)
		}

		readme, ok := pages[""]
		if !ok {
			t.Fatalf("%s: README.md missing", dir)
		}
		if readme["order"] != "0" {
			t.Errorf("%s/README.md: order = %q, want 0", dir, readme["order"])
		}
		if _, has := readme["section"]; has {
			t.Errorf("%s/README.md: has a section", dir)
		}
		if _, ok := site.Page("_nav"); ok {
			t.Errorf("%s: _nav.md is served as a page", dir)
		}

		listed := make(map[string]bool)
		for _, group := range site.Nav().Groups {
			position := 0
			for _, item := range group.Items {
				if item.Path == "" {
					continue
				}
				position++
				listed[item.Path] = true
				fields, ok := pages[item.Path]
				if !ok {
					t.Errorf("%s: nav item %q has no page", dir, item.Path)
					continue
				}
				if fields["section"] != group.Title {
					t.Errorf("%s/%s: section = %q, want %q", dir, item.Path, fields["section"], group.Title)
				}
				if fields["order"] != strconv.Itoa(position) {
					t.Errorf("%s/%s: order = %q, want %d", dir, item.Path, fields["order"], position)
				}
			}
		}
		for p := range pages {
			if p == "" {
				continue
			}
			if !listed[p] {
				t.Errorf("%s/%s.md: not listed in _nav.md", dir, p)
			}
		}
	}
}

func TestRelativeMarkdownLinksResolve(t *testing.T) {
	root := os.DirFS("../..")
	link := regexp.MustCompile(`\]\(([^)\s]+)\)`)
	for _, book := range []string{"docs/consumer", "docs/platform"} {
		err := fs.WalkDir(root, book, func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(name, ".md") {
				return err
			}
			raw, err := fs.ReadFile(root, name)
			if err != nil {
				return err
			}
			for _, match := range link.FindAllStringSubmatch(string(raw), -1) {
				target := match[1]
				if strings.Contains(target, "://") || strings.HasPrefix(target, "#") ||
					strings.HasPrefix(target, "/") || strings.HasPrefix(target, "mailto:") {
					continue
				}
				if i := strings.IndexByte(target, '#'); i >= 0 {
					target = target[:i]
				}
				if target == "" {
					continue
				}
				resolved := path.Join(path.Dir(name), target)
				if _, err := fs.Stat(root, resolved); err != nil {
					t.Errorf("%s: link %q does not resolve", name, match[1])
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", book, err)
		}
	}
}
