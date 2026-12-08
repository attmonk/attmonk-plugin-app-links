# App Links for Silo

An Apps launcher maintained by [ATTMonk](https://github.com/attmonk).
Admins manage HTTP/HTTPS links, categories, ordering and icons. Users search
and open enabled links in a new tab or Silo's fullscreen iframe shell.
If a service blocks embedding, **Open externally** remains available.
Builds use Silo Plugin SDK v0.40.0.

## Setup and storage

Install the platform's `.silo-plugin.zip`, then manage links at
`/app-links/admin`. The user launcher is `/app-links`; the iframe shell is
`/app-links/open?id=<link-id>`.

Persist `app-links.json` under `/var/lib/continuum/plugins/<plugin_id>/` using
the identity in [manifest.json](manifest.json), or set
`APP_LINKS_DATA_FILE=/path/to/app-links.json`. Updates replace the file atomically.

## Development and releases

```sh
go test -race ./...
go vet ./...
node --test scripts/*.test.mjs
go run . manifest
```

A `feat`/`fix` push to `main` releases through `attmonk-ci` and updates the catalog.
No source license has been chosen; the manifest uses `NOASSERTION`.
