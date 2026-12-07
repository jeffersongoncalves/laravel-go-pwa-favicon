// Package pwafavicon is a PWA favicon set for Laravel for Go, on top of laravel-go-favicon: a
// /manifest.json web app manifest whose icons come from the Vite build, plus the manifest link,
// theme-color and Apple web app <head> tags.
package pwafavicon

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"maps"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/jeffersongoncalves/laravel-go-favicon"
)

// Icon is an Android density icon: resources/favicon/android-icon-{Size}x{Size}.png.
type Icon struct {
	Size    int
	Density string
}

// Config is the package config. PWA_* env vars set the common fields; set the rest in code.
type Config struct {
	// Enabled (PWA_ENABLED, default true) registers /manifest.json.
	Enabled bool
	// Name (PWA_NAME), default APP_NAME.
	Name string
	// ShortName (PWA_SHORT_NAME), default the name.
	ShortName   string
	Description string // PWA_DESCRIPTION
	// StartURL (PWA_START_URL), default /?source=pwa (tells installs apart in analytics).
	StartURL string
	Scope    string
	// Display: standalone, fullscreen, minimal-ui or browser.
	Display         string
	Orientation     string
	ThemeColor      string // PWA_THEME_COLOR, default #ffffff
	BackgroundColor string // PWA_BACKGROUND_COLOR, default #ffffff
	Lang            string // PWA_LANG, default en
	Dir             string
	Categories      []string
	// Icons are the Android density icons; the 512 master and maskable icons are always added.
	Icons []Icon
	// AppleStatusBarStyle (PWA_STATUS_BAR_STYLE), default black-translucent.
	AppleStatusBarStyle string
	// Extra manifest members (id, shortcuts, screenshots...), merged last.
	Extra map[string]any
	// Favicon locates the Vite build and renders the favicon tags; default favicon.DefaultConfig().
	Favicon favicon.Config
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{Enabled: true, Name: "Laravel", ShortName: "Laravel", Description: "A Progressive Web App built with Laravel.",
		StartURL: "/?source=pwa", Scope: "/", Display: "standalone", Orientation: "any", ThemeColor: "#ffffff",
		BackgroundColor: "#ffffff", Lang: "en", Dir: "ltr", Categories: []string{"productivity"},
		Icons:               []Icon{{36, "0.75"}, {48, "1.0"}, {72, "1.5"}, {96, "2.0"}, {144, "3.0"}, {192, "4.0"}},
		AppleStatusBarStyle: "black-translucent", Favicon: favicon.DefaultConfig()}
}

// PwaFavicon is the package and the service.
type PwaFavicon struct {
	configure []func(cfg *Config)
	config    Config
	favicon   *favicon.Favicon
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *PwaFavicon {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	p := WithConfig(cfg)
	p.configure = configure
	return p
}

// WithConfig returns the service for cfg, without the package's env reading.
func WithConfig(cfg Config) *PwaFavicon {
	return &PwaFavicon{config: cfg, favicon: favicon.WithConfig(cfg.Favicon)}
}

// Register reads PWA_*, installs the service and, when enabled, GET /manifest.json (web group).
func (p *PwaFavicon) Register(app *laravel.Registrar) error {
	env := app.Env()
	filled := func(key, fallback string) string {
		if v := env.String(key, ""); v != "" {
			return v
		}
		return fallback
	}
	cfg := DefaultConfig()
	cfg.Enabled = env.Bool("PWA_ENABLED", true)
	cfg.Name = filled("PWA_NAME", filled("APP_NAME", cfg.Name))
	cfg.ShortName = filled("PWA_SHORT_NAME", cfg.Name)
	cfg.Description = filled("PWA_DESCRIPTION", cfg.Description)
	cfg.StartURL = filled("PWA_START_URL", cfg.StartURL)
	cfg.ThemeColor = filled("PWA_THEME_COLOR", cfg.ThemeColor)
	cfg.BackgroundColor = filled("PWA_BACKGROUND_COLOR", cfg.BackgroundColor)
	cfg.Lang = filled("PWA_LANG", cfg.Lang)
	cfg.AppleStatusBarStyle = filled("PWA_STATUS_BAR_STYLE", cfg.AppleStatusBarStyle)
	for _, c := range p.configure {
		c(&cfg)
	}
	p.config, p.favicon = cfg, favicon.WithConfig(cfg.Favicon)
	app.Services(p)
	if cfg.Enabled {
		app.Web(func(route *routing.Router, _ *config.Config) {
			route.Get("/manifest.json", p.ManifestHandler).Name("pwa-favicon.manifest")
		})
	}
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *PwaFavicon { return laravel.ServicesOf[*PwaFavicon](ctx) }

// Favicon is the favicon set the tags come from.
func (p *PwaFavicon) Favicon() *favicon.Favicon { return p.favicon }

// ThemeColor is the configured theme color.
func (p *PwaFavicon) ThemeColor() string { return p.config.ThemeColor }

// WebAppMeta are the web app <meta> name/content pairs; title defaults to the short name.
func (p *PwaFavicon) WebAppMeta(title string) [][2]string {
	title = cmpOr(title, p.config.ShortName, p.config.Name)
	return [][2]string{{"mobile-web-app-capable", "yes"}, {"apple-mobile-web-app-capable", "yes"},
		{"apple-mobile-web-app-title", title}, {"apple-mobile-web-app-status-bar-style", p.config.AppleStatusBarStyle}}
}

func cmpOr(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// Icons are the manifest icons: density icons, then the 512 master and its maskable variant.
func (p *PwaFavicon) Icons() []map[string]any {
	asset := func(file string) string { return p.favicon.Asset("resources/favicon/" + file) }
	icons := []map[string]any{}
	for _, i := range p.config.Icons {
		size := fmt.Sprintf("%dx%d", i.Size, i.Size)
		icons = append(icons, map[string]any{"src": asset("android-icon-" + size + ".png"), "sizes": size, "type": "image/png", "density": i.Density})
	}
	for _, i := range [][2]string{{"icon-512x512.png", "any"}, {"icon-512x512-maskable.png", "maskable"}} {
		icons = append(icons, map[string]any{"src": asset(i[0]), "sizes": "512x512", "type": "image/png", "purpose": i[1]})
	}
	return icons
}

// Manifest is the web app manifest.
func (p *PwaFavicon) Manifest() map[string]any {
	c := p.config
	manifest := map[string]any{"name": c.Name, "short_name": c.ShortName, "description": c.Description,
		"start_url": c.StartURL, "scope": c.Scope, "display": c.Display, "orientation": c.Orientation,
		"theme_color": c.ThemeColor, "background_color": c.BackgroundColor, "lang": c.Lang, "dir": c.Dir,
		"categories": c.Categories, "icons": p.Icons(), "id": "/"}
	maps.Copy(manifest, c.Extra)
	return manifest
}

func esc(value string) string {
	return strings.NewReplacer("&#39;", "&#039;", "&#34;", "&quot;").Replace(html.EscapeString(value))
}

// Head is every PWA <head> tag: the favicon set, the manifest link, theme-color (with
// themeColorID as its id unless empty, for live light/dark switches) and the web app metas.
func (p *PwaFavicon) Head(manifestURL, themeColorID, title string) template.HTML {
	var b strings.Builder
	b.WriteString(string(p.favicon.Head()))
	fmt.Fprintf(&b, "<link rel=\"manifest\" href=\"%s\">\n", esc(manifestURL))
	id := ""
	if themeColorID != "" {
		id = ` id="` + esc(themeColorID) + `"`
	}
	fmt.Fprintf(&b, "<meta name=\"theme-color\"%s content=\"%s\">\n", id, esc(p.config.ThemeColor))
	for _, m := range p.WebAppMeta(title) {
		fmt.Fprintf(&b, "<meta name=\"%s\" content=\"%s\">\n", m[0], esc(m[1]))
	}
	return template.HTML(b.String())
}

// DefaultHead is Head with /manifest.json, id theme-color-meta and the short name.
func (p *PwaFavicon) DefaultHead() template.HTML {
	return p.Head("/manifest.json", "theme-color-meta", "")
}

// ManifestHandler is GET /manifest.json.
func (p *PwaFavicon) ManifestHandler(*web.Request) *web.Response {
	b, err := json.Marshal(p.Manifest())
	if err != nil {
		return web.Fail(err)
	}
	res := web.Text(string(b))
	res.Header.Set("Content-Type", "application/manifest+json")
	return res
}
