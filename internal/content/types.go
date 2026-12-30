// internal/content/types.go
// System: arena-site
// Content types the views render. Loaded from content/ (Markdown + YAML) through the content database.
package content

import "time"

// Link is a labelled URL: buttons, nav entries and follow links.
type Link struct {
	Label string `yaml:"label" json:"label"`
	URL   string `yaml:"url" json:"url"`
}

// Image is a picture under /static/ or /media/, with its intrinsic size so
// pages reserve space before it loads (the loader reads the size from the file
// when the content leaves it out). Srcset and Sizes are optional. In content
// files an image is written out, named by its key in data/images.yaml, or
// `use: name` plus the fields to change.
type Image struct {
	Src     string `yaml:"src" json:"src"`
	Srcset  string `yaml:"srcset" json:"srcset,omitempty"`
	Sizes   string `yaml:"sizes" json:"sizes,omitempty"`
	Width   int    `yaml:"width" json:"width"`
	Height  int    `yaml:"height" json:"height"`
	Alt     string `yaml:"alt" json:"alt"`
	Caption string `yaml:"caption" json:"caption,omitempty"`

	ref string // name in data/images.yaml, resolved by the loader
}

// IsZero reports an unset image (no Src).
func (i Image) IsZero() bool { return i.Src == "" }

// NavItem is one entry of the top bar. Highlight draws it as the gold chip.
type NavItem struct {
	Label     string `yaml:"label" json:"label"`
	URL       string `yaml:"url" json:"url"`
	Highlight bool   `yaml:"highlight" json:"highlight"`
	Order     int    `yaml:"order" json:"order"`
}

// Meta is one page's head: title, description and social image.
type Meta struct {
	Title       string `yaml:"title" json:"title"`
	Description string `yaml:"description" json:"description"`
	Image       string `yaml:"image" json:"image"`
}

// SectionHead is the kicker, heading and lead paragraph that open a section.
type SectionHead struct {
	Kicker string `yaml:"kicker" json:"kicker"`
	Title  string `yaml:"title" json:"title"`
	Lede   string `yaml:"lede" json:"lede"`
}

// NotFound is the text of the 404 page.
type NotFound struct {
	Title   string `yaml:"title" json:"title"`
	Kicker  string `yaml:"kicker" json:"kicker"`
	Heading string `yaml:"heading" json:"heading"`
	Text    string `yaml:"text" json:"text"`
	Button  string `yaml:"button" json:"button"`
}

// Site is the chrome every page shares (content/data/site.yaml).
type Site struct {
	Name              string      `yaml:"name" json:"name"`
	Description       string      `yaml:"description" json:"description"`
	OGImage           string      `yaml:"og_image" json:"og_image"`
	StudioURL         string      `yaml:"studio_url" json:"studio_url"` // {{studio_url}}; CHAOSCORE_URL overrides
	Nav               []NavItem   `yaml:"nav" json:"nav"`
	FooterStudio      string      `yaml:"footer_studio" json:"footer_studio"`
	FooterNotes       []string    `yaml:"footer_notes" json:"footer_notes"`
	News              SectionHead `yaml:"news" json:"news"`
	NotFound          NotFound    `yaml:"not_found" json:"not_found"`
	PlaceholderNotice string      `yaml:"placeholder_notice" json:"placeholder_notice"`
}

// Stat is one panel of the hero's status bar.
type Stat struct {
	Value string `yaml:"value" json:"value"`
	Label string `yaml:"label" json:"label"`
}

// Hero is the opening picture, title and calls to action.
type Hero struct {
	Art    Image    `yaml:"art" json:"art"`
	Kicker string   `yaml:"kicker" json:"kicker"`
	Title  string   `yaml:"title" json:"title"`
	Lede   string   `yaml:"lede" json:"lede"`
	Links  []Link   `yaml:"links" json:"links"`
	Stats  []Stat   `yaml:"stats" json:"stats"`
	Modes  []string `yaml:"modes" json:"modes"`
}

// Point is a bold lead-in followed by text.
type Point struct {
	Lead string `yaml:"lead" json:"lead"`
	Text string `yaml:"text" json:"text"`
}

// Fact is one row of a spec sheet.
type Fact struct {
	Label string `yaml:"label" json:"label"`
	Value string `yaml:"value" json:"value"`
}

// Era is one stop on the history timeline. Accent is "", "peak" or "now".
type Era struct {
	When   string `yaml:"when" json:"when"`
	Title  string `yaml:"title" json:"title"`
	Text   string `yaml:"text" json:"text"`
	Accent string `yaml:"accent" json:"accent"`
}

// League is the Major League Chaos band on the home page.
type League struct {
	Head   SectionHead `yaml:"head" json:"head"`
	Facts  []Fact      `yaml:"facts" json:"facts"`
	Crests []Image     `yaml:"crests" json:"crests"`
	Link   Link        `yaml:"link" json:"link"`
}

// Lineage is the ChaosCore CTF timeline.
type Lineage struct {
	Head SectionHead `yaml:"head" json:"head"`
	Eras []Era       `yaml:"eras" json:"eras"`
	Link Link        `yaml:"link" json:"link"`
}

// HomePage is everything the home page shows apart from the mode and map lists.
type HomePage struct {
	Meta    Meta        `yaml:"meta" json:"meta"`
	Hero    Hero        `yaml:"hero" json:"hero"`
	Modes   SectionHead `yaml:"modes" json:"modes"`
	Maps    SectionHead `yaml:"maps" json:"maps"`
	League  League      `yaml:"league" json:"league"`
	Lineage Lineage     `yaml:"lineage" json:"lineage"`
}

// Mode is one competitive ruleset (content/data/modes.yaml).
type Mode struct {
	ID      string  `yaml:"id" json:"id"`
	Name    string  `yaml:"name" json:"name"`
	Key     string  `yaml:"key" json:"key"`
	Win     string  `yaml:"win" json:"win"`
	Clock   string  `yaml:"clock" json:"clock"`
	Summary string  `yaml:"summary" json:"summary"`
	Points  []Point `yaml:"points" json:"points"`
}

// MapGroup is which strip a map belongs to: ctf, court, frag or duel.
type MapGroup string

// The map strips on the home page.
const (
	GroupCTF   MapGroup = "ctf"
	GroupCourt MapGroup = "court"
	GroupFrag  MapGroup = "frag"
	GroupDuel  MapGroup = "duel"
)

// Groups lists the map strips in display order.
var Groups = []MapGroup{GroupCTF, GroupCourt, GroupFrag, GroupDuel}

// GroupLabel is the strip's heading.
func (g MapGroup) Label() string {
	switch g {
	case GroupCTF:
		return "Capture the Flag"
	case GroupCourt:
		return "Deathball courts"
	case GroupFrag:
		return "Frag arenas"
	case GroupDuel:
		return "Duel"
	default:
		return string(g)
	}
}

// ArenaMap is one playable arena (content/data/maps.yaml). The name avoids Go's map keyword.
type ArenaMap struct {
	ID           string   `yaml:"id" json:"id"`
	Code         string   `yaml:"code" json:"code"`
	Name         string   `yaml:"name" json:"name"`
	Author       string   `yaml:"author" json:"author"`
	Group        MapGroup `yaml:"group" json:"group"`
	Teams        string   `yaml:"teams" json:"teams"`
	Floor        string   `yaml:"floor" json:"floor"`
	Span         string   `yaml:"span" json:"span"`
	Availability string   `yaml:"availability" json:"availability"`
	Modes        []string `yaml:"modes" json:"modes"`
	Summary      string   `yaml:"summary" json:"summary"`
	Notes        []string `yaml:"notes" json:"notes"`
	HasShot      bool     `yaml:"screenshot" json:"screenshot"`
}

// PageTemplate picks the layout a page renders with.
type PageTemplate string

// The page layouts in views/pages.templ.
const (
	TemplateGame    PageTemplate = "game"
	TemplateArticle PageTemplate = "article"
	TemplateInfo    PageTemplate = "info"
	TemplateGallery PageTemplate = "gallery"
)

// Templates lists the valid page templates.
var Templates = []PageTemplate{TemplateGame, TemplateArticle, TemplateInfo, TemplateGallery}

// Page is a page at /{slug}, from content/pages/{slug}.md.
type Page struct {
	Slug      string       `json:"slug"`
	Title     string       `json:"title"`
	Template  PageTemplate `json:"template"`
	Summary   string       `json:"summary"`
	Hero      Image        `json:"hero"`
	BodyHTML  string       `json:"-"`
	Gallery   []Image      `json:"gallery"`
	Links     []Link       `json:"links"`
	ShowInNav bool         `json:"nav"`
	NavOrder  int          `json:"nav_order"`
	NavTitle  string       `json:"nav_title"`
	Draft     bool         `json:"draft"`
}

// NavLabel is the page's label in the top bar.
func (p Page) NavLabel() string {
	if p.NavTitle != "" {
		return p.NavTitle
	}
	return p.Title
}

// Post is a news entry at /news/{slug}.
type Post struct {
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Date        time.Time `json:"date"`
	Summary     string    `json:"summary"`
	Cover       Image     `json:"cover"`
	Tags        []string  `json:"tags"`
	BodyHTML    string    `json:"-"`
	Draft       bool      `json:"draft"`
	Placeholder bool      `json:"placeholder"`
}
