// internal/content/load.go
// System: arena-site
// Reads and validates the content/ tree (Markdown with YAML frontmatter, YAML data files) into typed structs.
package content

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	_ "golang.org/x/image/webp"
	"gopkg.in/yaml.v3"
)

const (
	dirPages   = "pages"
	dirPosts   = "posts"
	dirMedia   = "media"
	fileSite   = "data/site.yaml"
	fileHome   = "data/home.yaml"
	fileImages = "data/images.yaml"
	fileModes  = "data/modes.yaml"
	fileMaps   = "data/maps.yaml"
)

const dateLayout = "2006-01-02"

// ReservedSlugs are top-level paths the server routes itself; no page may use them.
var ReservedSlugs = []string{"news", "modes", "maps", "static", "media", "healthz"}

var (
	slugRe     = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	postNameRe = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})-([a-z0-9]+(?:-[a-z0-9]+)*)\.md$`)
	varRe      = regexp.MustCompile(`\{\{\s*([A-Za-z0-9_]+)\s*\}\}`)
)

// Source is where content is read from.
type Source struct {
	Files  fs.FS
	Static fs.FS
	Getenv func(string) string
}

// Bundle is everything the content/ tree defines, validated and rendered.
type Bundle struct {
	Site        Site
	Home        HomePage
	Modes       []Mode
	DefaultMode string
	Maps        []ArenaMap
	DefaultMap  string
	Pages       []Page
	Posts       []Post
}

type pageFront struct {
	Title    string       `yaml:"title"`
	Template PageTemplate `yaml:"template"`
	Summary  string       `yaml:"summary"`
	Hero     Image        `yaml:"hero"`
	Gallery  []Image      `yaml:"gallery"`
	Links    []Link       `yaml:"links"`
	Nav      bool         `yaml:"nav"`
	NavOrder int          `yaml:"nav_order"`
	NavTitle string       `yaml:"nav_title"`
	Draft    bool         `yaml:"draft"`
}

type postFront struct {
	Title       string   `yaml:"title"`
	Date        string   `yaml:"date"`
	Summary     string   `yaml:"summary"`
	Cover       Image    `yaml:"cover"`
	Tags        []string `yaml:"tags"`
	Draft       bool     `yaml:"draft"`
	Placeholder bool     `yaml:"placeholder"`
}

type modesFile struct {
	Default string `yaml:"default"`
	Modes   []Mode `yaml:"modes"`
}

type mapsFile struct {
	Default string     `yaml:"default"`
	Maps    []ArenaMap `yaml:"maps"`
}

var imageKeys = []string{"use", "src", "srcset", "sizes", "width", "height", "alt", "caption"}

// UnmarshalYAML accepts an image written out as a map, a bare name that
// refers to data/images.yaml, or a map with `use: name` plus the fields to change.
func (i *Image) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		i.ref = n.Value
		return nil
	case yaml.MappingNode:
		for k := 0; k < len(n.Content); k += 2 {
			key, val := n.Content[k], n.Content[k+1]
			switch {
			case key.Value == "use":
				i.ref = val.Value
			case !slices.Contains(imageKeys, key.Value):
				return fmt.Errorf("line %d: field %s not found in image (fields: %s)", key.Line, key.Value, strings.Join(imageKeys, ", "))
			}
		}
		type plain Image
		return n.Decode((*plain)(i))
	}
	return fmt.Errorf("line %d: an image is a name from %s or a map with %s", n.Line, fileImages, strings.Join(imageKeys, ", "))
}

func overlay(base, over Image) Image {
	for _, f := range []struct{ dst, src *string }{
		{&base.Src, &over.Src},
		{&base.Srcset, &over.Srcset},
		{&base.Sizes, &over.Sizes},
		{&base.Alt, &over.Alt},
		{&base.Caption, &over.Caption},
	} {
		if *f.src != "" {
			*f.dst = *f.src
		}
	}
	if over.Width != 0 {
		base.Width = over.Width
	}
	if over.Height != 0 {
		base.Height = over.Height
	}
	return base
}

type loader struct {
	src    Source
	images map[string]Image
	vars   map[string]string
	errs   []error
}

func (l *loader) fail(file, field string, err error) {
	if field != "" {
		err = fmt.Errorf("%s: %w", field, err)
	}
	l.errs = append(l.errs, fmt.Errorf("%s: %w", file, err))
}

func (l *loader) failf(file, field, format string, args ...any) {
	l.fail(file, field, fmt.Errorf(format, args...))
}

// Reject old credits at import so edits and generated data use the same names.
// Allow possessives and Markdown emphasis without matching longer names.
var creditNames = []struct {
	former *regexp.Regexp
	name   string
}{
	{regexp.MustCompile(`(?i)(?:\b|_)ghoul[\s._-]*slayer(?:\b|_)`), "Al Dente"},
	{regexp.MustCompile(`(?i)(?:\b|_)alex[\s._-]*max(?:\b|_)`), "Lexi Mayfield"},
}

func (l *loader) checkNames(file string, data []byte) {
	for _, credit := range creditNames {
		if credit.former.MatchString(file) {
			l.failf(file, "", "use a file name based on %s", credit.name)
		}
		for _, loc := range credit.former.FindAllIndex(data, -1) {
			line := 1 + bytes.Count(data[:loc[0]], []byte("\n"))
			l.failf(file, "", "line %d: use %s for this credit", line, credit.name)
		}
	}
}

// Load reads the whole content tree. It returns every problem it finds at once.
func Load(src Source) (*Bundle, error) {
	if src.Getenv == nil {
		src.Getenv = func(string) string { return "" }
	}
	l := &loader{src: src, images: map[string]Image{}}
	b := &Bundle{}
	b.Site = l.site()
	l.vars = map[string]string{"studio_url": b.Site.StudioURL}
	l.expandSite(&b.Site)
	l.imageLibrary()
	b.Home = l.home()
	b.Modes, b.DefaultMode = l.modes()
	b.Maps, b.DefaultMap = l.maps()
	b.Pages = l.pages()
	b.Posts = l.posts()
	if len(l.errs) > 0 {
		return nil, errors.Join(l.errs...)
	}
	return b, nil
}

func (l *loader) readYAML(file string, v any, required bool) bool {
	data, err := fs.ReadFile(l.src.Files, file)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) && !required {
			return false
		}
		l.fail(file, "", err)
		return false
	}
	l.checkNames(file, data)
	if err := decodeStrict(data, v); err != nil {
		l.fail(file, "", err)
		return false
	}
	return true
}

func decodeStrict(data []byte, v any) error {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return errors.New(yamlTypeNames.Replace(err.Error()))
	}
	return nil
}

var yamlTypeNames = strings.NewReplacer(
	"yaml: unmarshal errors:\n  ", "",
	"content.pageFront", "page frontmatter",
	"content.postFront", "post frontmatter",
	"content.modesFile", "modes file",
	"content.mapsFile", "maps file",
	"content.HomePage", "home page",
	"content.SectionHead", "section head",
	"content.NotFound", "not_found",
	"content.NavItem", "nav item",
	"content.Site", "site settings",
	"content.", "",
)

func (l *loader) site() Site {
	var s Site
	l.readYAML(fileSite, &s, true)
	if strings.TrimSpace(s.Name) == "" {
		l.failf(fileSite, "name", "required")
	}
	if v := l.src.Getenv("CHAOSCORE_URL"); v != "" {
		s.StudioURL = v
	}
	return s
}

func (l *loader) expandSite(s *Site) {
	for i := range s.Nav {
		s.Nav[i].URL = l.expand(fileSite, "nav", s.Nav[i].URL)
	}
	s.FooterStudio = l.expand(fileSite, "footer_studio", s.FooterStudio)
	for i := range s.FooterNotes {
		s.FooterNotes[i] = l.expand(fileSite, "footer_notes", s.FooterNotes[i])
	}
	s.PlaceholderNotice = l.expand(fileSite, "placeholder_notice", s.PlaceholderNotice)
	l.file(fileSite, "og_image", s.OGImage)
}

func (l *loader) expand(file, field, s string) string {
	if !strings.Contains(s, "{{") {
		return s
	}
	return varRe.ReplaceAllStringFunc(s, func(m string) string {
		name := varRe.FindStringSubmatch(m)[1]
		v, ok := l.vars[name]
		if !ok {
			l.failf(file, field, "unknown setting {{%s}} (known: %s)", name, strings.Join(sortedKeys(l.vars), ", "))
			return m
		}
		return v
	})
}

func (l *loader) expandLinks(file, field string, links []Link) {
	for i := range links {
		links[i].URL = l.expand(file, field, links[i].URL)
	}
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func (l *loader) imageLibrary() {
	var lib map[string]Image
	if !l.readYAML(fileImages, &lib, false) {
		return
	}
	for name, img := range lib {
		field := "images." + name
		if img.ref != "" {
			l.failf(fileImages, field, "must be a map with src, alt, …, not use another name")
			continue
		}
		if img.Src == "" {
			l.failf(fileImages, field+".src", "required")
			continue
		}
		l.checkImage(fileImages, field, &img)
		l.images[name] = img
	}
}

func (l *loader) image(file, field string, img *Image) {
	if img.ref != "" {
		named, ok := l.images[img.ref]
		if !ok {
			l.failf(file, field, "no image named %q in %s", img.ref, fileImages)
			return
		}
		over := *img
		*img = overlay(named, over)
		if (over.Src != "" && over.Src != named.Src) || (over.Srcset != "" && over.Srcset != named.Srcset) {
			l.checkImage(file, field, img)
		}
		return
	}
	if img.Src == "" {
		if img.Alt != "" || img.Caption != "" || img.Srcset != "" {
			l.failf(file, field+".src", "required")
		}
		return
	}
	l.checkImage(file, field, img)
}

func (l *loader) open(file, field, src string) (f fs.File, ok bool) {
	var fsys fs.FS
	var name string
	switch {
	case strings.HasPrefix(src, "/static/"):
		if l.src.Static == nil {
			return nil, false
		}
		fsys, name = l.src.Static, strings.TrimPrefix(src, "/static/")
	case strings.HasPrefix(src, "/media/"):
		fsys, name = l.src.Files, dirMedia+"/"+strings.TrimPrefix(src, "/media/")
	case strings.HasPrefix(src, "https://") || strings.HasPrefix(src, "http://"):
		return nil, false
	default:
		l.failf(file, field, "%q must start with /static/ or /media/ (or be a full URL)", src)
		return nil, false
	}
	f, err := fsys.Open(name)
	if err != nil {
		l.failf(file, field, "%s: no such file", src)
		return nil, false
	}
	return f, true
}

func (l *loader) file(file, field, src string) {
	if src == "" {
		return
	}
	if f, ok := l.open(file, field, src); ok {
		f.Close()
	}
}

func (l *loader) checkImage(file, field string, img *Image) {
	for _, part := range strings.Split(img.Srcset, ",") {
		if fields := strings.Fields(part); len(fields) > 0 {
			l.file(file, field+".srcset", fields[0])
		}
	}
	if strings.HasPrefix(img.Src, "http://") || strings.HasPrefix(img.Src, "https://") {
		if img.Width == 0 || img.Height == 0 {
			l.failf(file, field, "width and height are required for an image on another site")
		}
		return
	}
	f, ok := l.open(file, field+".src", img.Src)
	if !ok {
		return
	}
	defer f.Close()
	if img.Width != 0 && img.Height != 0 {
		return
	}
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		l.failf(file, field, "cannot read the size of %s (%v): give width and height", img.Src, err)
		return
	}
	img.Width, img.Height = cfg.Width, cfg.Height
}

func (l *loader) home() HomePage {
	var h HomePage
	if !l.readYAML(fileHome, &h, true) {
		return h
	}
	f := fileHome
	l.image(f, "hero.art", &h.Hero.Art)
	l.expandLinks(f, "hero.links", h.Hero.Links)
	for i := range h.League.Crests {
		l.image(f, fmt.Sprintf("league.crests[%d]", i), &h.League.Crests[i])
	}
	h.League.Link.URL = l.expand(f, "league.link", h.League.Link.URL)
	for i, e := range h.Lineage.Eras {
		if e.Accent != "" && e.Accent != "peak" && e.Accent != "now" {
			l.failf(f, fmt.Sprintf("lineage.eras[%d].accent", i), "%q is not peak or now", e.Accent)
		}
	}
	h.Lineage.Link.URL = l.expand(f, "lineage.link", h.Lineage.Link.URL)
	return h
}

func (l *loader) modes() ([]Mode, string) {
	var mf modesFile
	if !l.readYAML(fileModes, &mf, true) {
		return nil, ""
	}
	seen := map[string]bool{}
	for i, m := range mf.Modes {
		field := fmt.Sprintf("modes[%d]", i)
		switch {
		case !slugRe.MatchString(m.ID):
			l.failf(fileModes, field+".id", "%q must be lower-case letters, digits and hyphens", m.ID)
		case seen[m.ID]:
			l.failf(fileModes, field+".id", "%q is used twice", m.ID)
		}
		seen[m.ID] = true
		if strings.TrimSpace(m.Name) == "" {
			l.failf(fileModes, field+".name", "required")
		}
	}
	if !seen[mf.Default] {
		l.failf(fileModes, "default", "%q is not the id of a mode", mf.Default)
	}
	return mf.Modes, mf.Default
}

func (l *loader) maps() ([]ArenaMap, string) {
	var mf mapsFile
	if !l.readYAML(fileMaps, &mf, true) {
		return nil, ""
	}
	seen := map[string]bool{}
	for i, m := range mf.Maps {
		field := fmt.Sprintf("maps[%d]", i)
		switch {
		case !slugRe.MatchString(m.ID):
			l.failf(fileMaps, field+".id", "%q must be lower-case letters, digits and hyphens", m.ID)
		case seen[m.ID]:
			l.failf(fileMaps, field+".id", "%q is used twice", m.ID)
		case !slices.Contains(Groups, m.Group):
			l.failf(fileMaps, field+".group", "%q is not one of ctf, court, frag, duel", m.Group)
		case m.HasShot:
			l.file(fileMaps, field+".screenshot", "/static/img/maps/"+m.ID+".webp")
			l.file(fileMaps, field+".screenshot", "/static/img/maps/"+m.ID+"-thumb.webp")
		}
		seen[m.ID] = true
		if strings.TrimSpace(m.Name) == "" {
			l.failf(fileMaps, field+".name", "required")
		}
		if strings.TrimSpace(m.Code) == "" {
			l.failf(fileMaps, field+".code", "required")
		}
	}
	if !seen[mf.Default] {
		l.failf(fileMaps, "default", "%q is not the id of a map", mf.Default)
	}
	return mf.Maps, mf.Default
}

func splitFrontmatter(data []byte) (front, body []byte, err error) {
	data = bytes.TrimPrefix(data, []byte("\uFEFF"))
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	if !bytes.HasPrefix(data, []byte("---\n")) {
		return nil, nil, errors.New("must start with a --- line opening the frontmatter")
	}
	rest := data[len("---\n"):]
	if bytes.HasPrefix(rest, []byte("---\n")) || bytes.Equal(rest, []byte("---")) {
		return nil, bytes.TrimPrefix(bytes.TrimPrefix(rest, []byte("---")), []byte("\n")), nil
	}
	end := bytes.Index(rest, []byte("\n---\n"))
	if end < 0 {
		if bytes.HasSuffix(rest, []byte("\n---")) {
			return rest[:len(rest)-len("\n---")], nil, nil
		}
		return nil, nil, errors.New("frontmatter has no closing --- line")
	}
	return rest[:end+1], rest[end+len("\n---\n"):], nil
}

func (l *loader) markdownFiles(dir string) []string {
	entries, err := fs.ReadDir(l.src.Files, dir)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			l.fail(dir, "", err)
		}
		return nil
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		switch {
		case strings.HasPrefix(name, "."):
		case e.IsDir() || path.Ext(name) != ".md":
			l.failf(dir+"/"+name, "", "only .md files belong in %s/", dir)
		default:
			out = append(out, dir+"/"+name)
		}
	}
	return out
}

func (l *loader) readMarkdown(file string, front any) (bodyHTML string, ok bool) {
	data, err := fs.ReadFile(l.src.Files, file)
	if err != nil {
		l.fail(file, "", err)
		return "", false
	}
	l.checkNames(file, data)
	fm, body, err := splitFrontmatter(data)
	if err != nil {
		l.fail(file, "", err)
		return "", false
	}
	if err := decodeStrict(fm, front); err != nil {
		l.fail(file, "", err)
		return "", false
	}
	html, err := renderMarkdown([]byte(l.expand(file, "body", string(body))))
	if err != nil {
		l.fail(file, "body", err)
		return "", false
	}
	return html, true
}

func (l *loader) pages() []Page {
	var out []Page
	for _, file := range l.markdownFiles(dirPages) {
		slug := strings.TrimSuffix(path.Base(file), ".md")
		if !slugRe.MatchString(slug) {
			l.failf(file, "", "file name must be the page slug: lower-case letters, digits and hyphens")
			continue
		}
		if slices.Contains(ReservedSlugs, slug) {
			l.failf(file, "", "/%s is a route of the site itself; pick another file name", slug)
			continue
		}
		var f pageFront
		body, ok := l.readMarkdown(file, &f)
		if !ok {
			continue
		}
		p := Page{
			Slug: slug, Title: f.Title, Template: f.Template, Summary: f.Summary,
			Hero: f.Hero, BodyHTML: body, Gallery: f.Gallery, Links: f.Links,
			ShowInNav: f.Nav, NavOrder: f.NavOrder, NavTitle: f.NavTitle, Draft: f.Draft,
		}
		l.checkPage(file, &p)
		out = append(out, p)
	}
	return out
}

func templateNames() string {
	var names []string
	for _, t := range Templates {
		names = append(names, string(t))
	}
	return strings.Join(names, ", ")
}

func (l *loader) checkPage(file string, p *Page) {
	if strings.TrimSpace(p.Title) == "" {
		l.failf(file, "title", "required")
	}
	switch {
	case p.Template == "":
		l.failf(file, "template", "required (one of %s)", templateNames())
	case !slices.Contains(Templates, p.Template):
		l.failf(file, "template", "%q is not one of %s", p.Template, templateNames())
	}
	l.image(file, "hero", &p.Hero)
	for i := range p.Gallery {
		l.image(file, fmt.Sprintf("gallery[%d]", i), &p.Gallery[i])
	}
	l.expandLinks(file, "links", p.Links)
}

func (l *loader) posts() []Post {
	var out []Post
	seen := map[string]string{}
	for _, file := range l.markdownFiles(dirPosts) {
		m := postNameRe.FindStringSubmatch(path.Base(file))
		if m == nil {
			l.failf(file, "", "file name must be YYYY-MM-DD-slug.md (slug: lower-case letters, digits and hyphens)")
			continue
		}
		date, err := time.Parse(dateLayout, m[1])
		if err != nil {
			l.failf(file, "", "file name date: %v", err)
			continue
		}
		slug := m[2]
		if other, dup := seen[slug]; dup {
			l.failf(file, "", "slug %q is also used by %s", slug, other)
			continue
		}
		seen[slug] = file
		var f postFront
		body, ok := l.readMarkdown(file, &f)
		if !ok {
			continue
		}
		if f.Date != "" {
			if date, err = time.Parse(dateLayout, f.Date); err != nil {
				l.failf(file, "date", "%q is not a YYYY-MM-DD date", f.Date)
				continue
			}
		}
		if strings.TrimSpace(f.Title) == "" {
			l.failf(file, "title", "required")
		}
		p := Post{
			Slug: slug, Title: f.Title, Date: date, Summary: f.Summary, Cover: f.Cover,
			Tags: f.Tags, BodyHTML: body, Draft: f.Draft, Placeholder: f.Placeholder,
		}
		l.image(file, "cover", &p.Cover)
		out = append(out, p)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date.After(out[j].Date) })
	return out
}
