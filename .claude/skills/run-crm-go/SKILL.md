---
name: run-crm-go
description: Build, launch, and smoke-test the CRM-Go web server. Use when asked to run, start, test, or verify the CRM app.
---

# Run CRM-Go

CRM-Go is a Go + SQLite + server-rendered HTML CRM for small teams.
It runs as a single binary with an embedded SQLite database — no external
services needed.

The agent-facing driver is `.claude/skills/run-crm-go/smoke.sh`: it
builds the binary, launches the server on a fresh database, curls every
CRUD endpoint (7 modules × create/read/update/delete + linked-data
detail pages), and shuts down cleanly.

## Prerequisites

```bash
# Go toolchain (tested with 1.25 on Windows)
go version
```

No system packages needed — SQLite is compiled into the binary via
`modernc.org/sqlite` (pure Go, no CGO).

## Build

```bash
cd D:\crm-go
go build -o crm.exe .
```

## Run (agent path — smoke test)

```bash
bash .claude/skills/run-crm-go/smoke.sh [port]
```

- Default port: 8088
- Starts a fresh server (deletes old `~/.crm-go/crm.db`)
- Runs 48 checks across all 7 modules
- Prints PASS/FAIL for each
- Kills the server on exit (success or failure)
- Exit code 0 = all passed

To drive the server interactively (keep it running), start it yourself:

```bash
rm -f ~/.crm-go/crm.db
go build -o crm.exe . && ./crm.exe &
# Then curl http://localhost:8088/...
```

## Run (human path)

```bash
cd D:\crm-go
go run .
# Open http://localhost:8088 in a browser
```

## Key endpoints

| Method | Path | Action |
|--------|------|--------|
| GET | `/` | Dashboard with stats |
| GET/POST | `/customers` | List / Create |
| GET | `/customers/new` | New form |
| GET/POST | `/customers/{id}` | Detail / Update |
| GET/POST | `/customers/{id}/edit` | Edit form (GET) or Update (POST) |
| DELETE | `/customers/{id}` | Delete |

Same pattern for: `contacts`, `projects`, `products`, `contracts`,
`invoices`, `receivables`.

Detail pages embed related records — e.g. `/customers/{id}` shows
that customer's contacts, projects, contracts, invoices, and receivables
with clickable links.

## Gotchas

- **POST (not PUT) for updates.** HTML forms can only send GET and POST.
  The server accepts `POST /module/{id}` as an update (no `_method`
  override needed). PUT routes exist for API use.

- **Template `gt` with floats.** Go's `html/template` `gt` function
  does not compare `float64` to `int`. Always write `gt .Field 0.0`,
  not `gt .Field 0`, for float values (budget, amount, unit_price).

- **Database at `~/.crm-go/crm.db`.** The smoke test deletes this.
  For manual testing, remove it to start fresh.

- **Single writer.** SQLite allows one writer at a time — the server
  sets `SetMaxOpenConns(1)`.

## Troubleshooting

| Symptom | Fix |
|---------|-----|
| `bind: address already in use` | Kill the old process: `taskkill //F //IM crm.exe` |
| `Template error ... gt: incompatible types` | A float64 field is compared to `0` instead of `0.0` in a template |
| 405 Method Not Allowed on POST | POST route not registered for that pattern — add it in `main.go` |
| `superfluous response.WriteHeader` | Template error after headers already written — check server logs for the specific template error |
