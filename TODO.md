# Audit TODO

Sorted from highest to lowest priority. Each item describes the issue and a suggested fix; check it off when the fix and its verification are complete.

## P0 — Critical security risks

- [ ] **Keep passwords and session tokens out of browser storage, logs, API responses, and URLs.** The sign-in UI stores credentials and the session in `localStorage`; `core.ts` logs socket messages and outgoing requests; `GetUsers` can serialize each user's `Token`; and `File.svelte` places the session token in player/download URLs. **Suggested fix:** use an `HttpOnly`, `SameSite` session cookie for browser requests and websockets; omit tokens from user JSON; remove sensitive console logging; remove long-lived tokens from URLs. If external-player access must remain, use a short-lived, file-scoped credential instead of the account session token.

- [ ] **Keep downloaded active content out of the app's origin.** `TorrentServe` in `internal/core/serve.go` uses `http.FileServer` to serve torrent files from the app origin. A torrent can contain HTML, SVG, or script-like files; opening one in a browser can execute attacker-controlled content with the app's origin and access to its authenticated endpoints. **Suggested fix:** serve active-content extensions as downloads with a safe content type, `Content-Disposition: attachment`, `X-Content-Type-Options: nosniff`, and/or a restrictive sandbox policy. Apply equivalent headers to `StreamFile` where appropriate.

- [ ] **Enforce torrent locks on every access path.** `toggletorrentlock` in `internal/core/socket.go` lets a regular user who is linked to a torrent unlock it. That turns files intended to be protected by the lock into publicly served files. Some lock checks also compare the raw URL infohash, so differently cased hashes may not match the stored lowercase hash. **Suggested fix:** restrict lock changes to admins; canonicalize parsed infohashes before every lock lookup; apply the same locked-torrent authorization rule to torrent and stream HTTP handlers and relevant socket file operations. Check an owned regular user and an unrelated unauthenticated request against a locked torrent.

## P1 — High priority correctness, privacy, and data integrity

- [ ] **Revoke sessions reliably.** `SignOut` in `internal/web/src/partials/core.ts` only clears browser-side state/cookies, and open WebSocket connections can remain usable after a token change. Password-update handlers in `internal/core/socket.go` also continue after some database errors. **Suggested fix:** add a server-side logout/revoke operation that invalidates the session and closes the user's active socket; rotate tokens only after a successful password change; close sessions after account deletion or disablement; return immediately on update errors.

- [ ] **Never add public trackers to private torrents.** `updatetrackers` in `internal/core/routine.go` adds the global tracker list to every torrent; `AddfromSpec` and `AddTrackerstoTorrent` in `internal/core/engine.go` can also append trackers without consistently preserving private-torrent rules. **Suggested fix:** detect the private flag before adding trackers and reject public tracker additions on private torrents in every automatic and manual path. Preserve the private torrent's own announce list.

- [ ] **Protect shared connection and completion state from data races.** `MainHub.Conns` in `internal/core/connection.go` is read and written concurrently without consistent locking. `Engine.onCloseMap` in `internal/core/engine.go` is also accessed from socket handlers, torrent operations, and completion goroutines without a mutex. **Suggested fix:** guard every map access with the appropriate read/write lock, keep lock ownership around each read-modify-write, and avoid calling methods that reacquire the same lock while it is held.

- [ ] **Serialize torrent mutations that must happen in order.** `SocketAPI` launches a goroutine for every message, so rapid start/stop/remove/lock/config commands from one client can execute out of order and race over torrent state. **Suggested fix:** route state-changing commands through a serialized worker or a narrow mutation lock, while keeping long-running streaming commands cancellable and outside that critical section.

- [ ] **Make completion listeners and hooks run once for the correct completion event.** Completion watchers are registered in more than one place (`StartTorrent` and the `updateconfig` handler), and their shared map is unsynchronized. This can produce duplicate watchers/hooks or notifications tied only to the user who started the torrent. **Suggested fix:** centralize watcher registration by infohash, make it idempotent and synchronized, cancel it when listening is disabled or a torrent is removed, notify all linked owners when configured, and treat non-2xx hook responses and timeouts as failures.

- [ ] **Write runtime config atomically and report persistence errors.** `EngConfig.WriteConfig` in `internal/core/vars.go` removes the old file first, ignores JSON marshal and write errors, and then truncates the replacement. A failure can destroy the last valid config while still appearing successful. **Suggested fix:** validate new config values, marshal with errors checked, write to a temporary file in the config directory, sync/close it, then rename over the old file; send an error response if persistence fails.

- [ ] **Shut down the HTTP server and torrent engine in a safe order.** Shutdown handling is split between `main` and a signal goroutine in `Initialize`; the latter closes databases before the torrent client and exits with status 1 even on a normal signal. The TCP server does not use graceful shutdown. **Suggested fix:** use one signal-aware shutdown path, stop accepting HTTP requests, cancel background routines, close the torrent client/storage, then close databases, and return a normal exit status for handled signals while logging close failures.

## P2 — Functional issues and maintainability

- [ ] **Correct seed-ratio calculation and stop behavior.** `stoponseedratio` in `internal/core/routine.go` divides bytes uploaded by bytes downloaded without handling a zero denominator and launches a stop goroutine every scheduler pass, including for torrents already stopped. **Suggested fix:** define the zero-download ratio explicitly, consider only started torrents, and ensure one stop action is scheduled per torrent when the threshold is reached.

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
