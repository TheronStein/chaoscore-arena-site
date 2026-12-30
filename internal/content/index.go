// internal/content/index.go
// System: arena-site
// The content database: schema, the rebuild from a loaded Bundle, and the queries the pages use.
package content

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"

	"arena-site/internal/store"
)

// Migrations is the content database schema. The database is derived
// (rebuilt from content/ at every start), so this list may be edited freely.
var Migrations = []store.Migration{{
	Name: "content index",
	SQL: `
CREATE TABLE settings (
	name TEXT PRIMARY KEY,
	data TEXT NOT NULL
);
CREATE TABLE modes (
	id       TEXT PRIMARY KEY,
	position INTEGER NOT NULL,
	name     TEXT NOT NULL,
	data     TEXT NOT NULL
);
CREATE TABLE maps (
	id       TEXT PRIMARY KEY,
	position INTEGER NOT NULL,
	name     TEXT NOT NULL,
	code     TEXT NOT NULL,
	grp      TEXT NOT NULL,
	data     TEXT NOT NULL
);
CREATE TABLE pages (
	slug      TEXT PRIMARY KEY,
	title     TEXT NOT NULL,
	template  TEXT NOT NULL,
	summary   TEXT NOT NULL,
	nav       INTEGER NOT NULL,
	nav_order INTEGER NOT NULL,
	nav_title TEXT NOT NULL,
	draft     INTEGER NOT NULL,
	body_html TEXT NOT NULL,
	data      TEXT NOT NULL
);
CREATE INDEX pages_nav ON pages (nav, nav_order);
CREATE TABLE posts (
	slug        TEXT PRIMARY KEY,
	title       TEXT NOT NULL,
	date        TEXT NOT NULL,
	summary     TEXT NOT NULL,
	draft       INTEGER NOT NULL,
	placeholder INTEGER NOT NULL,
	body_html   TEXT NOT NULL,
	data        TEXT NOT NULL
);
CREATE INDEX posts_date ON posts (date DESC);
CREATE TABLE post_tags (
	slug     TEXT NOT NULL REFERENCES posts (slug) ON DELETE CASCADE,
	tag      TEXT NOT NULL,
	position INTEGER NOT NULL,
	PRIMARY KEY (slug, tag)
);
CREATE INDEX post_tags_tag ON post_tags (tag);
`,
}}

type defaults struct {
	Mode string `json:"mode"`
	Map  string `json:"map"`
}

// Build writes b into a fresh content database at path.
func Build(path string, b *Bundle) error {
	return store.Rebuild(path, Migrations, func(db *sql.DB) error {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if err := insertAll(tx, b); err != nil {
			return err
		}
		return tx.Commit()
	})
}

func setting(tx *sql.Tx, name string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO settings (name, data) VALUES (?, ?)`, name, data)
	return err
}

func insertAll(tx *sql.Tx, b *Bundle) error {
	for name, v := range map[string]any{
		"site": b.Site, "home": b.Home, "defaults": defaults{Mode: b.DefaultMode, Map: b.DefaultMap},
	} {
		if err := setting(tx, name, v); err != nil {
			return fmt.Errorf("settings %s: %w", name, err)
		}
	}
	for i, m := range b.Modes {
		data, err := json.Marshal(m)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO modes (id, position, name, data) VALUES (?, ?, ?, ?)`,
			m.ID, i, m.Name, data); err != nil {
			return fmt.Errorf("mode %s: %w", m.ID, err)
		}
	}
	for i, m := range b.Maps {
		data, err := json.Marshal(m)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO maps (id, position, name, code, grp, data) VALUES (?, ?, ?, ?, ?, ?)`,
			m.ID, i, m.Name, m.Code, m.Group, data); err != nil {
			return fmt.Errorf("map %s: %w", m.ID, err)
		}
	}
	for _, p := range b.Pages {
		data, err := json.Marshal(p)
		if err != nil {
			return err
		}
		nav, draft := 0, 0
		if p.ShowInNav {
			nav = 1
		}
		if p.Draft {
			draft = 1
		}
		if _, err := tx.Exec(`INSERT INTO pages (slug, title, template, summary, nav, nav_order, nav_title, draft, body_html, data)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.Slug, p.Title, p.Template, p.Summary, nav, p.NavOrder, p.NavTitle, draft, p.BodyHTML, data); err != nil {
			return fmt.Errorf("page %s: %w", p.Slug, err)
		}
	}
	for _, p := range b.Posts {
		data, err := json.Marshal(p)
		if err != nil {
			return err
		}
		draft, placeholder := 0, 0
		if p.Draft {
			draft = 1
		}
		if p.Placeholder {
			placeholder = 1
		}
		if _, err := tx.Exec(`INSERT INTO posts (slug, title, date, summary, draft, placeholder, body_html, data)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			p.Slug, p.Title, p.Date.Format(dateLayout), p.Summary, draft, placeholder, p.BodyHTML, data); err != nil {
			return fmt.Errorf("post %s: %w", p.Slug, err)
		}
		for i, t := range p.Tags {
			if _, err := tx.Exec(`INSERT INTO post_tags (slug, tag, position) VALUES (?, ?, ?)`, p.Slug, t, i); err != nil {
				return fmt.Errorf("post %s tag %q: %w", p.Slug, t, err)
			}
		}
	}
	return nil
}

// Repo answers the pages' questions from the content database.
type Repo struct {
	db     *sql.DB
	drafts bool
}

// OpenRepo opens the content database built by Build.
func OpenRepo(path string, showDrafts bool) (*Repo, error) {
	db, err := store.Open(path, Migrations)
	if err != nil {
		return nil, err
	}
	return &Repo{db: db, drafts: showDrafts}, nil
}

// Close closes the database.
func (r *Repo) Close() error { return r.db.Close() }

func (r *Repo) setting(name string, v any) error {
	var data []byte
	if err := r.db.QueryRow(`SELECT data FROM settings WHERE name = ?`, name).Scan(&data); err != nil {
		return fmt.Errorf("content: settings %s: %w", name, err)
	}
	return json.Unmarshal(data, v)
}

// Chrome returns the site settings with nav pages merged in.
func (r *Repo) Chrome() (Site, error) {
	var s Site
	if err := r.setting("site", &s); err != nil {
		return s, err
	}
	rows, err := r.db.Query(`SELECT slug, title, nav_title, nav_order FROM pages WHERE nav = 1 AND (draft = 0 OR ?)`, r.drafts)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	for rows.Next() {
		var p Page
		if err := rows.Scan(&p.Slug, &p.Title, &p.NavTitle, &p.NavOrder); err != nil {
			return s, err
		}
		s.Nav = append(s.Nav, NavItem{Label: p.NavLabel(), URL: "/" + p.Slug, Order: p.NavOrder})
	}
	sort.SliceStable(s.Nav, func(i, j int) bool {
		if s.Nav[i].Order != s.Nav[j].Order {
			return s.Nav[i].Order < s.Nav[j].Order
		}
		return s.Nav[i].Label < s.Nav[j].Label
	})
	return s, rows.Err()
}

// Home returns the home page text and media.
func (r *Repo) Home() (HomePage, error) {
	var h HomePage
	return h, r.setting("home", &h)
}

// Defaults returns the mode and map the home page panels open on.
func (r *Repo) Defaults() (modeID, mapID string, err error) {
	var d defaults
	err = r.setting("defaults", &d)
	return d.Mode, d.Map, err
}

func scanJSON[T any](rows *sql.Rows, err error) ([]T, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []T
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		var v T
		if err := json.Unmarshal(data, &v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func first[T any](list []T, err error) (T, bool, error) {
	var zero T
	if err != nil || len(list) == 0 {
		return zero, false, err
	}
	return list[0], true, nil
}

// Modes returns every mode in listing order.
func (r *Repo) Modes() ([]Mode, error) {
	return scanJSON[Mode](r.db.Query(`SELECT data FROM modes ORDER BY position`))
}

// Mode returns the mode with that id.
func (r *Repo) Mode(id string) (Mode, bool, error) {
	return first(scanJSON[Mode](r.db.Query(`SELECT data FROM modes WHERE id = ?`, id)))
}

// Maps returns every map in listing order.
func (r *Repo) Maps() ([]ArenaMap, error) {
	return scanJSON[ArenaMap](r.db.Query(`SELECT data FROM maps ORDER BY position`))
}

// Map returns the map with that id.
func (r *Repo) Map(id string) (ArenaMap, bool, error) {
	return first(scanJSON[ArenaMap](r.db.Query(`SELECT data FROM maps WHERE id = ?`, id)))
}

func scanPages(rows *sql.Rows, err error) ([]Page, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Page
	for rows.Next() {
		var body string
		var data []byte
		if err := rows.Scan(&body, &data); err != nil {
			return nil, err
		}
		var p Page
		if err := json.Unmarshal(data, &p); err != nil {
			return nil, err
		}
		p.BodyHTML = body
		out = append(out, p)
	}
	return out, rows.Err()
}

func scanPosts(rows *sql.Rows, err error) ([]Post, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Post
	for rows.Next() {
		var body string
		var data []byte
		if err := rows.Scan(&body, &data); err != nil {
			return nil, err
		}
		var p Post
		if err := json.Unmarshal(data, &p); err != nil {
			return nil, err
		}
		p.BodyHTML = body
		out = append(out, p)
	}
	return out, rows.Err()
}

// Page returns the page at /{slug}.
func (r *Repo) Page(slug string) (Page, bool, error) {
	return first(scanPages(r.db.Query(`SELECT body_html, data FROM pages WHERE slug = ? AND (draft = 0 OR ?)`, slug, r.drafts)))
}

const postOrder = ` ORDER BY p.date DESC, p.slug`

// Posts returns every post, newest first.
func (r *Repo) Posts() ([]Post, error) {
	return scanPosts(r.db.Query(`SELECT p.body_html, p.data FROM posts p WHERE (p.draft = 0 OR ?)`+postOrder, r.drafts))
}

// Post returns the post at /news/{slug}.
func (r *Repo) Post(slug string) (Post, bool, error) {
	return first(scanPosts(r.db.Query(`SELECT p.body_html, p.data FROM posts p WHERE p.slug = ? AND (p.draft = 0 OR ?)`, slug, r.drafts)))
}

// Summary describes a loaded tree, for `import`.
func (b *Bundle) Summary() string {
	var drafts int
	for _, p := range b.Pages {
		if p.Draft {
			drafts++
		}
	}
	for _, p := range b.Posts {
		if p.Draft {
			drafts++
		}
	}
	return fmt.Sprintf("%d pages, %d posts (%d drafts), %d modes, %d maps",
		len(b.Pages), len(b.Posts), drafts, len(b.Modes), len(b.Maps))
}
