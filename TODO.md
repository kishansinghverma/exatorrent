# Audit TODO

Sorted from highest to lowest priority. Each item describes the issue and a suggested fix; check it off when the fix and its verification are complete.

## P0 — Critical security risks


- [x] **Keep downloaded active content out of the app's origin.** `TorrentServe` and `StreamFile` now force common HTML, SVG, script, XML, and WASM extensions to download, set an octet-stream content type with `nosniff`, and apply a sandbox CSP.


## P1 — High priority correctness, privacy, and data integrity

- [x] **Revoke sessions reliably.** Sign-out now revokes the server-side token and closes the active socket; password and user-type changes atomically rotate the token, and deletion or disablement closes active sockets. Password-update handlers return on database errors.



- [x] **Serialize torrent mutations that must happen in order.** Torrent state-changing socket commands now run through a FIFO worker per WebSocket; read-only and streaming commands remain independently handled.

- [x] **Make completion listeners and hooks run once for the correct completion event.** Completion watching is now idempotent per infohash, has separate cancellation, notifies linked owners, and sends hooks with a timeout and HTTP status check.

- [x] **Write runtime config atomically and report persistence errors.** New config values are validated and written to a synced temporary file before atomic replacement; failed saves leave the live config unchanged and return an error.

- [x] **Shut down the HTTP server and torrent engine in a safe order.** A single signal-aware path gracefully stops HTTP, cancels background routines, closes the torrent client before draining WebSocket handlers, then closes storage and databases while reporting close errors. Normal handled signals exit successfully.

## P2 — Functional issues and maintainability

- [x] **Keep torrents active until explicitly stopped and seed automatically.** The periodic seed-ratio stop routine is removed, so slow or peerless torrents stay active and completed torrents continue seeding. Seeding is enabled by default. The admin-triggered ratio check remains explicit, skips stopped torrents, and handles zero downloaded bytes safely; `StopTorrent` now returns when already stopped.

- [x] **Validate scheduler intervals and make loops stoppable.** The tracker refresh interval is validated both at startup and when saving config, out-of-range values fall back to the 60-minute default defensively, and the tracker loop's HTTP requests and timer are canceled during shutdown. The seed-ratio scheduler was removed.

- [ ] **Stop swallowing operational errors.** `AddfromSpec` ignores failures from torrent/user database writes and default locking, so the torrent can appear loaded without being recoverable or accessible; tracker-list scans ignore scanner errors, and `trackerdbrefresh` reports success even if all fetches fail. Sample client-config generation also ignores marshal/write errors. **Suggested fix:** propagate persistence failures before reporting success, return tracker refresh status and check `scanner.Err`, and handle sample-config write errors at startup.

- [x] **Fix frontend state initialization and reconnect behavior.** The saved `dontstart` choice is loaded once; HTTP authentication now completes before the WebSocket opens, signed-in state follows socket open/close, stale socket events are ignored, and server-backed stores clear on disconnect.

- [x] **Preserve the “don't start” choice when adding torrents.** The preference now restores from local storage, and magnet, infohash, and torrent-file add paths already pass it to the backend. Startup recovery follows the server's saved started state; the browser's “on add” preference does not override that state.

- [x] **Encode torrent paths as URL path segments.** Frontend media, streaming, individual-file, and archive URLs now encode each path segment independently while preserving `/`. The server decodes escaped segments once and rejects malformed escapes, empty segments, traversal components, and decoded separators before serving a file.

- [x] **Use one password-length rule everywhere.** Passwords must contain at least 6 Unicode characters. Creation, updates, database validation, Basic and JSON authentication, and frontend checks now share that rule; the API docs state the minimum.

- [ ] **Repair release artifact generation and publishing.** `.github/workflows/docker.yml` uploads artifacts with `actions/upload-artifact@v4` but downloads them with `actions/download-artifact@v3`, which are not compatible. The Darwin jobs also write into `build/` without first ensuring that directory exists, and the Docker workflow only triggers branch pushes even though its tag metadata/release configuration expects version tags. **Suggested fix:** use the matching v4 download action with explicit artifact paths, create the build output directory before compiling, and trigger the image/release jobs for version tags.

- [x] **Make interactive controls keyboard- and screen-reader-accessible.** Clickable cards and rows now use buttons, icon-only controls have accessible names and expanded state, form labels point to their inputs, and all interactive controls receive a visible keyboard focus indicator.

- [ ] **Add regression coverage for the security and state bugs above.** No Go test files were found in the audit, and the frontend regressions have no focused checks. **Suggested fix:** add tests for lock authorization/canonical hashes, bootstrap behavior, token redaction/revocation, private tracker handling, zero-download seed ratios, URL path escaping, and saved `dontstart`; run Go race detection for shared state after Go is available.

## Follow-up — Not confirmed as bugs

- [ ] **Check dependency advisories and deployment configuration.** These were outside the original static review, so this is follow-up work rather than a confirmed bug. **Suggested fix:** review Go and npm dependency advisories and inspect production proxy/TLS, cookie, storage, and container settings before deployment.

## Verification limits

- The audit was static. Go was unavailable during the audit, so Go builds, server execution, and race/load checks were not run then.
- Dependency vulnerability databases and production deployment configuration were not checked.
