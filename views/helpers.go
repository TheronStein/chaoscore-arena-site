// views/helpers.go
// System: arena-site
// Small formatting helpers for the templ views.
package views

import (
	"fmt"
	"strconv"
	"time"

	"github.com/a-h/templ"

	"arena-site/internal/assets"
	"arena-site/internal/content"
)

func itoa(n int) string { return strconv.Itoa(n) }

func boolAttr(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func src(i content.Image) string {
	if i.Src == "" {
		return ""
	}
	return assets.URL(i.Src)
}

func or(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func modeHref(m content.Mode) templ.SafeURL {
	return templ.URL("/modes/" + m.ID + "#modes")
}

func mapHref(m content.ArenaMap) templ.SafeURL {
	return templ.URL("/maps/" + m.ID + "#maps")
}

func mapShot(m content.ArenaMap) string {
	return assets.URL("/static/img/maps/" + m.ID + ".webp")
}

func mapThumb(m content.ArenaMap) string {
	return assets.URL("/static/img/maps/" + m.ID + "-thumb.webp")
}

func postHref(p content.Post) templ.SafeURL { return templ.URL("/news/" + p.Slug) }

func isoDate(t time.Time) string { return t.Format("2006-01-02") }

func longDate(t time.Time) string { return t.Format("2 January 2006") }

func mapsIn(list []content.ArenaMap, g content.MapGroup) []content.ArenaMap {
	var out []content.ArenaMap
	for _, m := range list {
		if m.Group == g {
			out = append(out, m)
		}
	}
	return out
}

func groupCount(list []content.ArenaMap, g content.MapGroup) string {
	n := 0
	for _, m := range list {
		if m.Group == g {
			n++
		}
	}
	return fmt.Sprintf("%d", n)
}
