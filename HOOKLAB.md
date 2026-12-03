# HookLab 0.1.0 — Local MVP

Capture. Inspect. Replay. Debug. (Replay is planned, not implemented.)

## Scope and acceptance criteria

- Create a named endpoint with a random 128-bit token.
- Receive requests at `/api/hook/{token}` without browser CSRF requirements; store the method, path, redacted headers and query, body, encoding, byte count, and timestamp in PostgreSQL.
- Reject unknown endpoints with 404, oversized payloads with 413, and invalid names with 422. Payloads are limited to 64 KiB; binary or NUL-containing bodies use base64.
- Display up to 100 endpoints and the most recent 50 requests per endpoint; inspect individual bodies, headers and query parameters, filter the recent feed, copy URL/cURL/payload, send a sample and delete an endpoint and its history.
- Poll every 2.5 seconds while the feed is active; no WebSocket service needed in this release.
- Use local-only admin API access (loopback connection, exact localhost:8000 or 127.0.0.1:8000 or [::1]:8000 Host, explicit dashboard header and same-origin check). This is not user authentication.

## Apply the update

Stop `laravel dev` with Ctrl+C. Extract the update ZIP into the existing project, not into a new directory. The ZIP contains only modified/new application files. It does not replace `.env`, Compose, lockfiles, or framework dependencies.

```sh
cd ~/Desktop/hooklab
unzip -o ~/Downloads/hooklab-v0.1.0-update.zip -d .
docker compose up -d
go test ./...
npm run types:check
laravel migrate
laravel dev
```

Use a separate test database if configuring test database variables; inspect the framework's `testing.md` for the exact version. Do not run tests against production or valuable data. The starter uses `laraveltest.RefreshDatabase`. If the full tests fail due to test database setup, resolve that before relying on test results. Run `laravel migrate` (not `migrate:fresh`) to preserve the existing database.

Open http://localhost:8000, create an endpoint called `Payment test`, then press **Send test request**. A POST should appear within a few seconds. Inspect Body, Headers, Query and Raw. Copy its URL and try:

```sh
curl -i -X POST 'PASTE_ENDPOINT_URL_HERE?source=terminal' \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer fake-test-token' \
  -d '{"event":"payment.completed","amount":1500}'
```

Expected: 200 JSON with `received: true` and `request_id`; the dashboard shows the new request; Authorization is redacted. An unknown 32-character token should return 404. Reload the page to verify persistence. Deleting the endpoint removes its history and invalidates its URL.

## Architecture

`routes/web.go` renders the Inertia page. `routes/api.go` defines the local dashboard JSON endpoints and capture receiver. `handlers/hooks` owns request processing and safety checks. `models/hook.go` contains ORM models; the new forward-only migration adds `hook_endpoints` and `hook_requests`, with a foreign key and cascade delete. `resources/js/pages/HookLab.tsx` implements the UI, with no new frontend dependency. PostgreSQL remains in the existing OrbStack container.

## Verification status

Go syntax formatting and four standard-library helper tests passed in the authoring environment; the TypeScript page received a syntax-only transpilation check. The full app build, framework integration tests, migration, browser layout and type check require the actual Go 1.27 / Laravel Go 0.1.1 and frontend dependencies on the Mac. The authoring environment cannot download the future-version modules. Framework API signatures were checked against the uploaded starter skills and public docs, not the locally installed module. If compilation fails, capture the exact output before changing dependencies.

## Limitations / security

Single-user local prototype. Do not expose it publicly or via a tunnel. No account authentication, rate limiting, retention, quotas, replay, forwarding, mock responses, or WebSockets yet. Body contents are stored as received, and header/query redaction is best effort by field name; avoid real credentials or personal data. Framework middleware may consume or normalize some HTTP requests (especially CORS preflights); this is not a byte-for-byte wire capture. The UI shows recent records only; database history is not automatically pruned. The app assumes port 8000 for local access. The endpoint token is a bearer-like URL secret; do not share it outside test environments.
