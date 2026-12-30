// internal/content/content_test.go
// System: arena-site
// Loader and content-database tests, including the real content/ tree.
package content

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	siteYAML  = "name: Test\nstudio_url: https://cc.test\nnav:\n  - {label: News, url: /news, order: 40}\n"
	homeYAML  = "meta: {title: Home}\n"
	modesYAML = "default: ctf\nmodes:\n  - {id: ctf, name: Capture the Flag, key: \"1\", win: Five, clock: \"15:00\"}\n"
	mapsYAML  = "default: ctf03\nmaps:\n  - {id: ctf03, code: CTF03, name: Avalon, author: RoSKing, group: ctf, screenshot: true}\n  - {id: dm01, code: DM01, name: Event Horizon, group: frag}\n"
)

func tree(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{
		"data/site.yaml":  {Data: []byte(siteYAML)},
		"data/home.yaml":  {Data: []byte(homeYAML)},
		"data/modes.yaml": {Data: []byte(modesYAML)},
		"data/maps.yaml":  {Data: []byte(mapsYAML)},
	}
	for name, data := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(data)}
	}
	return fsys
}

func load(t *testing.T, files map[string]string) (*Bundle, error) {
	t.Helper()
	static := fstest.MapFS{
		"img/maps/ctf03.webp":       {Data: []byte("webp")},
		"img/maps/ctf03-thumb.webp": {Data: []byte("webp")},
	}
	return Load(Source{Files: tree(files), Static: static})
}

func TestModesAndMaps(t *testing.T) {
	b, err := load(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	if b.DefaultMode != "ctf" || b.DefaultMap != "ctf03" || len(b.Modes) != 1 || len(b.Maps) != 2 {
		t.Fatalf("defaults/counts: %+v", b)
	}
	if b.Maps[0].Group != GroupCTF || b.Maps[1].Group != GroupFrag {
		t.Fatalf("groups: %s %s", b.Maps[0].Group, b.Maps[1].Group)
	}
}

func TestUnknownKey(t *testing.T) {
	_, err := load(t, map[string]string{"data/modes.yaml": modesYAML + "nope: 1\n"})
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Fatalf("got %v", err)
	}
}

func TestBadGroup(t *testing.T) {
	_, err := load(t, map[string]string{
		"data/maps.yaml": "default: x\nmaps:\n  - {id: x, code: X, name: X, group: moon}\n",
	})
	if err == nil || !strings.Contains(err.Error(), "group") {
		t.Fatalf("got %v", err)
	}
}

func TestDraftFiltering(t *testing.T) {
	b, err := load(t, map[string]string{
		"pages/about.md":           "---\ntitle: About\ntemplate: info\ndraft: true\n---\n\nHidden.\n",
		"posts/2026-12-29-note.md": "---\ntitle: Note\nsummary: s\n---\n\nBody.\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "content.db")
	if err := Build(path, b); err != nil {
		t.Fatal(err)
	}
	repo, err := OpenRepo(path, false)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	if _, ok, err := repo.Page("about"); err != nil || ok {
		t.Fatalf("draft page visible: ok=%v err=%v", ok, err)
	}
	posts, err := repo.Posts()
	if err != nil || len(posts) != 1 || !strings.Contains(posts[0].BodyHTML, "Body") {
		t.Fatalf("posts: %+v %v", posts, err)
	}
}

func TestSiteContent(t *testing.T) {
	root := filepath.Join("..", "..")
	b, err := Load(Source{
		Files:  os.DirFS(filepath.Join(root, "content")),
		Static: os.DirFS(filepath.Join(root, "static")),
	})
	if err != nil {
		t.Fatal(err)
	}
	if b.Site.Name == "" || len(b.Modes) != 7 || len(b.Maps) < 36 {
		t.Fatalf("site %q modes=%d maps=%d", b.Site.Name, len(b.Modes), len(b.Maps))
	}
	dir := t.TempDir()
	if err := Build(filepath.Join(dir, "content.db"), b); err != nil {
		t.Fatal(err)
	}
}

func TestPublicNames(t *testing.T) {
	for _, sep := range []string{"", " ", "-", "_", "."} {
		_, err := load(t, map[string]string{
			"data/site.yaml":           siteYAML + "description: GHOUL" + sep + "slayer and friends\n",
			"posts/2026-01-01-test.md": "---\ntitle: Test\ndraft: true\n---\n**Alex" + sep + "MAX**’s map\n",
		})
		for _, want := range []string{"data/site.yaml: line", "use Al Dente", "posts/2026-01-01-test.md: line 5: use Lexi Mayfield"} {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("separator %q: expected %q in %v", sep, want, err)
			}
		}
	}
	if _, err := load(t, map[string]string{
		"posts/2026-01-01-test.md": "---\ntitle: Al Dente\n---\nLexi Mayfield and Alex Maxwell",
	}); err != nil {
		t.Fatal(err)
	}
}

// Include text shipped outside the content loader, such as captions, templates
// and the scripts that generate site data.
func TestPublicSourceNames(t *testing.T) {
	root := os.DirFS("../..")
	var l loader
	err := fs.WalkDir(root, ".", func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if file != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "vendor" || d.Name() == "node_modules") {
				return fs.SkipDir
			}
			return nil
		}
		var data []byte
		switch filepath.Ext(file) {
		case ".md", ".yaml", ".yml", ".json", ".csv", ".toml", ".xml", ".html", ".templ", ".go", ".css", ".js", ".svg", ".vtt", ".srt", ".txt", ".py":
			data, err = fs.ReadFile(root, file)
			if err != nil {
				return err
			}
		}
		l.checkNames(file, data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, err := range l.errs {
		t.Error(err)
	}
}
