package pwafavicon_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-pwa-favicon"
)

func pwa() *pwafavicon.PwaFavicon {
	cfg := pwafavicon.DefaultConfig()
	cfg.Name, cfg.ShortName, cfg.ThemeColor = "Acme Store", "Acme", `#111"`
	cfg.Icons = []pwafavicon.Icon{{192, "4.0"}}
	cfg.Extra = map[string]any{"id": "/app"}
	return pwafavicon.WithConfig(cfg)
}

func TestBuildsTheManifest(t *testing.T) {
	manifest := pwa().Manifest()
	if manifest["name"] != "Acme Store" || manifest["id"] != "/app" {
		t.Errorf("manifest = %v", manifest)
	}
	want := []map[string]any{
		{"src": "/build/resources/favicon/android-icon-192x192.png", "sizes": "192x192", "type": "image/png", "density": "4.0"},
		{"src": "/build/resources/favicon/icon-512x512.png", "sizes": "512x512", "type": "image/png", "purpose": "any"},
		{"src": "/build/resources/favicon/icon-512x512-maskable.png", "sizes": "512x512", "type": "image/png", "purpose": "maskable"},
	}
	if !reflect.DeepEqual(manifest["icons"], want) {
		t.Errorf("icons = %v", manifest["icons"])
	}
}

func TestRendersTheHead(t *testing.T) {
	p := pwa()
	head := string(p.DefaultHead())
	for _, want := range []string{`<meta name="msapplication-config"`, `<link rel="manifest" href="/manifest.json">`,
		`<meta name="theme-color" id="theme-color-meta" content="#111&quot;">`, `<meta name="apple-mobile-web-app-title" content="Acme">`} {
		if !strings.Contains(head, want) {
			t.Errorf("head misses %s", want)
		}
	}
	custom := string(p.Head("/app.webmanifest", "", "Shop"))
	if !strings.Contains(custom, `<meta name="theme-color" content=`) || !strings.Contains(custom, `content="Shop"`) {
		t.Errorf("custom = %s", custom)
	}
}

func TestServesTheManifest(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{pwafavicon.New()}},
		laraveltest.Env(map[string]string{"APP_NAME": "Acme", "PWA_THEME_COLOR": "#0f172a"}))
	res := client.Get("/manifest.json").AssertOK().AssertHeader("Content-Type", "application/manifest+json")
	var manifest map[string]any
	if err := json.Unmarshal([]byte(res.Body), &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest["name"] != "Acme" || manifest["short_name"] != "Acme" || manifest["theme_color"] != "#0f172a" {
		t.Errorf("manifest = %v", manifest)
	}

	laraveltest.New(t, laravel.Options{Packages: []laravel.Package{pwafavicon.New()}},
		laraveltest.Env(map[string]string{"PWA_ENABLED": "false"})).Get("/manifest.json").AssertStatus(404)
}
