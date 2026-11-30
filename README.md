# Facebook-HTMXGO

A Facebook-style social app built server-first with Go, [templ](https://templ.guide), HTMX 2.0 and Tailwind, with no client-side framework.

<!-- TODO: add screenshot/GIF/demo -->

## Why it's interesting

- **Hypermedia instead of a SPA.** Every page is a Go `templ` component. Handlers check the `HX-Request` header and return either a full page (layout + navigation) or just the fragment HTMX swaps in, so navigation feels like an SPA while all state stays on the server.
- **Small, typed stack.** `chi` router, `templ` compiled to Go (`*_templ.go`), SQLite via `mattn/go-sqlite3`. The binary serves its own static assets.
- **Live search.** `/blog/search?query=&category=` returns filtered article fragments as you type.

Built July 2024 as a learning project for the HTMX + Go ("GOTH") stack.

## Architecture

```text
browser ──HTMX──► chi router (main.go)
                    ├─ /home /friends /games /blog /login   ─► handlers/*.go ─► views/**/*.templ
                    ├─ /blog/search                          ─► handlers/blog.go (fragment)
                    ├─ /admin/blog, /admin/blog/create        ─► AdminAuthMiddleware ─► blog admin
                    ├─ /static/*  (pong.html mini-game)
                    └─ /*         public assets (Tailwind CSS)
views/blog/data.go ─► SQLite ./blog.db (articles table, created on first run)
```

## How to run

Requirements: Go 1.22+, `templ` CLI (only if you edit `.templ` files), Node (only to rebuild Tailwind CSS).

```bash
cat > .env <<'ENV'
LISTEN_ADDR=:3000
ADMIN_PASSWORD=change-me   # admin routes are disabled if unset
ENV

make run          # go build -o bin/app . && ./bin/app
# open http://localhost:3000
```

Development helpers:

```bash
templ generate    # regenerate *_templ.go after editing .templ files
make css          # tailwind watch: views/css/app.css -> public/styles.css
```

`blog.db` is created automatically (`CREATE TABLE IF NOT EXISTS articles`) and is git-ignored.

## Status / known gaps

- Friends, games and login pages are mostly static UI; there is no real user/auth model yet.
- Admin auth is a single shared password passed as `admin_pass` (query string or form). Fine for a demo, not for production.
- No tests.
- Older commits contain build binaries (`bin/app`, `tmp/main`, `facebookhtmx`); they are no longer tracked.

## Repo layout

```text
main.go               router, static files, server start
handlers/             page + fragment handlers, admin middleware
views/                templ components (layouts, components, home, blog, friends, games, auth)
views/blog/data.go    SQLite access for articles
static/games/         pong.html mini-game
tailwind.config.js    Tailwind config
```

## License

MIT, see [LICENSE](LICENSE).
