![Laravel Go PWA Favicon](banners/laravel-go-pwa-favicon.png)

# Laravel Go PWA Favicon

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-pwa-favicon?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-pwa-favicon/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-pwa-favicon/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-pwa-favicon/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-pwa-favicon?style=flat-square)](LICENSE.md)

A PWA favicon set for [Laravel for Go](https://go.laravel.com), on top of [laravel-go-favicon](https://github.com/jeffersongoncalves/laravel-go-favicon): a `/manifest.json` web app manifest whose icons come from the Vite build, plus the manifest link, `theme-color` and Apple web app `<head>` tags.

Go port of [jeffersongoncalves/laravel-pwa-favicon](https://github.com/jeffersongoncalves/laravel-pwa-favicon).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-pwa-favicon
```

```go
import pwafavicon "github.com/jeffersongoncalves/laravel-go-pwa-favicon"

laravel.Options{
	Packages: []laravel.Package{
		favicon.New(), // /favicon.ico and /browserconfig.xml
		pwafavicon.New(func(cfg *pwafavicon.Config) {
			cfg.Extra = map[string]any{"shortcuts": shortcuts}
		}),
	},
}
```

Besides the favicon icons, put `android-icon-<size>x<size>.png` (36 to 192), `icon-512x512.png` and `icon-512x512-maskable.png` in `resources/favicon/`.

| Env | Default | |
|---|---|---|
| `PWA_ENABLED` | `true` | Registers `/manifest.json` |
| `PWA_NAME` | `APP_NAME` | |
| `PWA_SHORT_NAME` | the name | |
| `PWA_DESCRIPTION` | | |
| `PWA_START_URL` | `/?source=pwa` | Tells installs apart in analytics |
| `PWA_THEME_COLOR` | `#ffffff` | |
| `PWA_BACKGROUND_COLOR` | `#ffffff` | |
| `PWA_LANG` | `en` | |
| `PWA_STATUS_BAR_STYLE` | `black-translucent` | |

`Config` also holds scope, display, orientation, dir, categories, the density icons, `Extra` manifest members (merged last) and `Favicon` (the `favicon.Config` locating the Vite build).

## Usage

```go
pwa := pwafavicon.From(ctx)
pwa.DefaultHead() // favicon tags + manifest link + theme-color (id theme-color-meta) + web app metas
pwa.Head("/app.webmanifest", "", "Shop")
pwa.Manifest()    // map[string]any
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
