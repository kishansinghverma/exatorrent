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

- [ ] **Validate scheduler intervals and make loops stoppable.** `UpdateTrackers` and `TorrentRoutine` build sleep/tick durations directly from runtime config. Zero or invalid intervals can panic, spin, or silently disable work, and the loops do not stop cleanly during shutdown. **Suggested fix:** validate configured intervals before saving, use a ticker with a sensible minimum/default, and stop it through a shared shutdown context.

- [ ] **Stop swallowing operational errors.** Several database calls, config writes, tracker scans, archive walks, and socket responses discard errors with `_ =`; some close failures call `Fatal`, which exits from library code. **Suggested fix:** propagate errors to the caller or log them with operation context, avoid reporting success after failure, and keep process exit decisions in `main` rather than database helpers.

- [ ] **Fix frontend state initialization and reconnect behavior.** In `internal/web/src/partials/core.ts`, the `dontstart` initialization condition resets a saved preference to `false` instead of restoring it. Connection/auth failures and socket close paths can also leave the UI stores inconsistent with the actual session. **Suggested fix:** load the preference once from storage without overwriting it, make socket/auth state transitions explicit, and clear or refresh affected stores on disconnect/reconnect.

- [ ] **Preserve the “don't start” choice when adding/restoring torrents.** The UI preference is reset during connection setup, so the add-torrent flow can start torrents against the user's saved choice. **Suggested fix:** initialize `dontstart` from its persisted value and pass that value through every add path, including recovered/restored torrents; only change it when the user toggles the setting.

- [ ] **Encode torrent paths as URL path segments.** `File.svelte` and `Torrent.svelte` interpolate torrent file paths directly into media, download, and archive URLs. Names containing `#` are treated as URL fragments, and spaces or reserved characters can address the wrong path. **Suggested fix:** encode each path segment independently (preserving `/` separators) when building URLs, and decode/validate paths once on the server.

- [ ] **Use one password-length rule everywhere.** User creation rejects passwords of length 5 or less, while password updates and both HTTP authentication helpers accept different boundaries; the frontend has another length check. **Suggested fix:** centralize the minimum-length rule and apply it consistently to create, update, Basic auth, JSON auth, and the UI. Keep the intended minimum explicit in docs.

- [ ] **Repair release artifact generation and publishing.** `.github/workflows/docker.yml` uploads artifacts with `actions/upload-artifact@v4` but downloads them with `actions/download-artifact@v3`, which are not compatible. The Darwin jobs also write into `build/` without first ensuring that directory exists, and the Docker workflow only triggers branch pushes even though its tag metadata/release configuration expects version tags. **Suggested fix:** use the matching v4 download action with explicit artifact paths, create the build output directory before compiling, and trigger the image/release jobs for version tags.

- [ ] **Make interactive controls keyboard- and screen-reader-accessible.** Several clickable `div` elements in the Svelte partials are not buttons and lack keyboard handling or useful accessible names; some labels do not point to their controls (for example, the stream toggle). **Suggested fix:** use semantic buttons/labels, add accessible names to icon-only buttons, provide focus indicators, and ensure custom toggles work with keyboard input.

- [ ] **Add regression coverage for the security and state bugs above.** No Go test files were found in the audit, and the frontend regressions have no focused checks. **Suggested fix:** add tests for lock authorization/canonical hashes, bootstrap behavior, token redaction/revocation, private tracker handling, zero-download seed ratios, URL path escaping, and saved `dontstart`; run Go race detection for shared state after Go is available.

## Follow-up — Not confirmed as bugs

- [ ] **Check dependency advisories and deployment configuration.** These were outside the original static review, so this is follow-up work rather than a confirmed bug. **Suggested fix:** review Go and npm dependency advisories and inspect production proxy/TLS, cookie, storage, and container settings before deployment.

## Verification limits

- The audit was static. Go was unavailable during the audit, so Go builds, server execution, and race/load checks were not run then.
- Dependency vulnerability databases and production deployment configuration were not checked.
