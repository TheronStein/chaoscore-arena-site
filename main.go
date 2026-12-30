// main.go
// System: arena-site
// ChaosCore Arena website: builds the content database from content/ at start and serves the pages and htmx panels; `import` and `new` CLI commands.
package main

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/a-h/templ"

	"arena-site/internal/assets"
	"arena-site/internal/content"
	"arena-site/views"
)

//go:embed static
var staticFiles embed.FS

//go:embed content
var contentFiles embed.FS

const (
	defaultAddr       = "127.0.0.1:8093"
	defaultDataDir    = "data"
	defaultContentDir = "content"
)

const usage = `usage:
  arena-site [serve]                     build the content database, then serve
  arena-site import                      build and validate the content database, then exit
  arena-site new post "Title"            write content/posts/YYYY-MM-DD-title.md (a draft)
  arena-site new page "Title" [--template game|article|info|gallery]
                                         write content/pages/title.md (a draft; default template: article)

environment:
  ADDR           listen address (default 127.0.0.1:8093)
  CONTENT_DIR    read content from this directory instead of the embedded copy
  DATA_DIR       where content.db is built (default ./data)
  SHOW_DRAFTS    1 = show pages and posts marked draft
  CHAOSCORE_URL  overrides studio_url from content/data/site.yaml
`

func main() {
	log.SetFlags(0)
	args := os.Args[1:]
	cmd := "serve"
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	var err error
	switch cmd {
	case "serve":
		err = serve()
	case "import":
		err = importContent()
	case "new":
		err = newFile(args)
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		err = fmt.Errorf("unknown command %q\n\n%s", cmd, usage)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func sources() (content.Source, string, error) {
	static, err := fs.Sub(staticFiles, "static")
	if err != nil {
		return content.Source{}, "", err
	}
	src := content.Source{Static: static, Getenv: os.Getenv}
	if dir := os.Getenv("CONTENT_DIR"); dir != "" {
		src.Files = os.DirFS(dir)
		return src, dir, nil
	}
	src.Files, err = fs.Sub(contentFiles, "content")
	return src, "content (embedded)", err
}

func build() (string, content.Source, *content.Bundle, error) {
	src, name, err := sources()
	if err != nil {
		return "", src, nil, err
	}
	b, err := content.Load(src)
	if err != nil {
		return "", src, nil, fmt.Errorf("%s has errors:\n%s", name, indent(err.Error()))
	}
	path := filepath.Join(getenv("DATA_DIR", defaultDataDir), "content.db")
	if err := content.Build(path, b); err != nil {
		return "", src, nil, err
	}
	return path, src, b, nil
}

func indent(s string) string { return "  " + strings.ReplaceAll(s, "\n", "\n  ") }

func importContent() error {
	path, _, b, err := build()
	if err != nil {
		return err
	}
	fmt.Printf("%s: %s\n", path, b.Summary())
	return nil
}

func newFile(args []string) error {
	var kind, title string
	template := content.TemplateArticle
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--template" && i+1 < len(args):
			template = content.PageTemplate(args[i+1])
			i++
		case strings.HasPrefix(a, "--template="):
			template = content.PageTemplate(strings.TrimPrefix(a, "--template="))
		case kind == "":
			kind = a
		case title == "":
			title = a
		default:
			return fmt.Errorf("unexpected argument %q\n\n%s", a, usage)
		}
	}
	dir := getenv("CONTENT_DIR", defaultContentDir)
	var path string
	var err error
	switch {
	case title == "":
		return errors.New(usage)
	case kind == "post":
		path, err = content.NewPost(dir, title, time.Now())
	case kind == "page":
		path, err = content.NewPage(dir, title, template)
	default:
		return fmt.Errorf("new %q: want post or page\n\n%s", kind, usage)
	}
	if err != nil {
		return err
	}
	fmt.Println("wrote", path)
	return nil
}

func isPartial(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-Boosted") != "true"
}

func render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	w.Header().Set("Vary", "HX-Request")
	templ.Handler(c, templ.WithStatus(status)).ServeHTTP(w, r)
}

func page(repo *content.Repo, build func(r *http.Request, site content.Site) (templ.Component, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		site, err := repo.Chrome()
		var c templ.Component
		if err == nil {
			c, err = build(r, site)
		}
		switch {
		case err != nil:
			log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		case c == nil:
			render(w, r, http.StatusNotFound, views.NotFound(site))
		default:
			render(w, r, http.StatusOK, c)
		}
	}
}

func home(repo *content.Repo, site content.Site, modeID, mapID string) (templ.Component, error) {
	defMode, defMap, err := repo.Defaults()
	if err != nil {
		return nil, err
	}
	if modeID == "" {
		modeID = defMode
	}
	if mapID == "" {
		mapID = defMap
	}
	h, err := repo.Home()
	if err != nil {
		return nil, err
	}
	modes, err := repo.Modes()
	if err != nil {
		return nil, err
	}
	maps, err := repo.Maps()
	if err != nil {
		return nil, err
	}
	mode, _, err := repo.Mode(modeID)
	if err != nil {
		return nil, err
	}
	venue, _, err := repo.Map(mapID)
	if err != nil {
		return nil, err
	}
	posts, err := repo.Posts()
	if err != nil {
		return nil, err
	}
	if len(posts) > 3 {
		posts = posts[:3]
	}
	return views.Home(site, h, modes, maps, mode, venue, posts), nil
}

func serve() error {
	dbPath, src, b, err := build()
	if err != nil {
		return err
	}
	repo, err := content.OpenRepo(dbPath, os.Getenv("SHOW_DRAFTS") == "1")
	if err != nil {
		return err
	}
	defer repo.Close()

	staticSet, err := assets.New("/static/", src.Static)
	if err != nil {
		return err
	}
	media, err := fs.Sub(src.Files, "media")
	if err != nil {
		media = emptyFS{}
	}
	mediaSet, err := assets.New("/media/", media)
	if err != nil {
		return err
	}
	assets.Use(staticSet, mediaSet)

	mux := http.NewServeMux()
	mux.Handle("GET /static/", staticSet.Handler())
	mux.Handle("GET /media/", mediaSet.Handler())
	mux.HandleFunc("GET /{$}", page(repo, func(_ *http.Request, site content.Site) (templ.Component, error) {
		return home(repo, site, "", "")
	}))
	mux.HandleFunc("GET /modes/{id}", page(repo, func(r *http.Request, site content.Site) (templ.Component, error) {
		m, ok, err := repo.Mode(r.PathValue("id"))
		switch {
		case err != nil || !ok:
			return nil, err
		case isPartial(r):
			return views.ModePanel(m), nil
		}
		return home(repo, site, m.ID, "")
	}))
	mux.HandleFunc("GET /maps/{id}", page(repo, func(r *http.Request, site content.Site) (templ.Component, error) {
		m, ok, err := repo.Map(r.PathValue("id"))
		switch {
		case err != nil || !ok:
			return nil, err
		case isPartial(r):
			return views.MapPanel(m), nil
		}
		return home(repo, site, "", m.ID)
	}))
	mux.HandleFunc("GET /news", page(repo, func(_ *http.Request, site content.Site) (templ.Component, error) {
		posts, err := repo.Posts()
		return views.NewsList(site, posts), err
	}))
	mux.HandleFunc("GET /news/{slug}", page(repo, func(r *http.Request, site content.Site) (templ.Component, error) {
		p, ok, err := repo.Post(r.PathValue("slug"))
		if err != nil || !ok {
			return nil, err
		}
		return views.NewsPost(site, p), nil
	}))
	mux.HandleFunc("GET /{slug}", page(repo, func(r *http.Request, site content.Site) (templ.Component, error) {
		p, ok, err := repo.Page(r.PathValue("slug"))
		if err != nil || !ok {
			return nil, err
		}
		return views.Page(site, p), nil
	}))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", page(repo, func(*http.Request, content.Site) (templ.Component, error) { return nil, nil }))

	addr := getenv("ADDR", defaultAddr)
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("ChaosCore Arena website on http://%s (%s: %s)", addr, dbPath, b.Summary())
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// emptyFS is a missing content/media tree: /media/ serves nothing.
type emptyFS struct{}

func (emptyFS) Open(name string) (fs.File, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}
