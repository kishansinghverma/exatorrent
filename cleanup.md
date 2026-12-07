# Local development cleanup

Temporary setup created to run this checkout locally. Remove these items when finished; keep `TODO.md` and this file.

## Installed/downloaded tools and caches

- Go 1.27.4 archive: `/private/tmp/go1.27.4.darwin-arm64.tar.gz`
- Go 1.27.4 toolchain: `/private/tmp/exatorrent-go-1.27.4`
- Go build cache: `/private/tmp/exatorrent-gocache`
- Go module cache and GOPATH: `/private/tmp/exatorrent-gopath`
- Temporary Go build output: `/private/tmp/exatorrent-build-check`
- This session's Go build used the default caches: `/Users/kishansinghverma/go/pkg/mod` and `/Users/kishansinghverma/Library/Caches/go-build`. These may contain pre-existing data; inspect before cleanup and remove only entries added by this build.
- npm cache: `/private/tmp/exatorrent-npm-cache`
- Temporary frontend dependency installation: `/private/tmp/exatorrent-webdev`
- Temporary UI review tools, scripts, and screenshots: `/private/tmp/exatorrent-ui-review` (Playwright Core and axe-core; uses the existing Google Chrome installation, no browser was installed).
- Temporary accessibility build logs: `/private/tmp/exatorrent-a11y-*.log`.

## Local runtime state

- Earlier development app data and SQLite databases: `/private/tmp/exatorrent-devdata` (preserve until checked for any user data).
- Current development app data and SQLite databases: `/private/tmp/exatorrent-dev-data`.
- The current backend and embedded frontend are served at `http://127.0.0.1:5001/`; the Vite server is stopped. The torrent listener uses a dynamic port.
- The disposable dev database was initialized with the documented bootstrap account `adminuser` / `adminpassword`; remove the data directory when finished.
- Stop the running backend and frontend processes with Ctrl+C in their corresponding terminal sessions before removing their files.

## Temporary frontend workaround

- The lockfile's `slocation@1.5.0` package was unpublished from npm, so dependencies were installed under `/private/tmp/exatorrent-webdev` without it.
- A small local `slocation` compatibility shim is placed at `/private/tmp/exatorrent-webdev/node_modules/slocation` for the Vite session.
- `/Users/kishansinghverma/Extras/Repos/exatorrent/internal/web/node_modules` is only a symlink to the temporary dependency tree; remove the symlink after stopping Vite.
- This workaround does not change `package.json` or `package-lock.json` and should not be used as a replacement for resolving the unpublished dependency in the project.

## Possible failed-install log

- An initial `npm ci` attempt used the user's default npm cache and reported a log path under `/Users/kishansinghverma/.npm/_logs/`. It may not have been writable; check for the reported log before deciding whether anything there needs cleanup.

## Repository-local files

- `TODO.md` is the requested audit checklist and should remain.
- `cleanup.md` is this cleanup record and should remain until cleanup is complete.
