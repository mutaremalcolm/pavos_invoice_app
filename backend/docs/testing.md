# Testing

Run all commands from `backend/`.

## Running tests

| What | Command |
| :--- | :--- |
| All unit tests (no database needed) | `go test ./...` |
| One package | `go test ./internal/config` |
| One test | `go test ./internal/config -run TestLoad -v` |
| Race detector | `go test -race ./...` |
| Integration tests | `go test -tags=integration -count=1 ./tests/integration` |
| Everything, with race detector | `go test -race -tags=integration -count=1 ./...` |

`-count=1` stops Go reusing a cached result when only the database has changed.

## Configuring the test database

| Database | Used for |
| :--- | :--- |
| `pavos_invoice` | Development |
| `pavos_invoice_test` | Integration tests (emptied by every test) |

From the repository root, start PostgreSQL and create the test database once:

```bash
docker volume create backend_pavos_pgdata   # new machines only
docker compose up -d
docker compose exec postgres createdb -U pavos pavos_invoice_test
```

Then, in the shell where you run the tests, using the password from your root `.env`:

```bash
export TEST_DATABASE_URL="postgres://pavos:<password>@localhost:5432/pavos_invoice_test?sslmode=disable"
```

## Conventions

- Unit test files sit next to the code they test.
- Use table-driven tests with `t.Run` when cases share the same steps
  (examples: `TestLoad`, `TestRoutes`).
- Use small hand-written test doubles (example: `fakePinger`).
- Integration tests live in `tests/integration/`, start with
  `//go:build integration` and get a connection from `setupDB(t)`.
- `setupDB` resets the database, applies the migrations and cleans up afterwards.
  It refuses to run against any database other than `pavos_invoice_test`.
- Do not use `t.Parallel` in integration tests; they share one database.
- Integration tests fail, rather than skip, if `TEST_DATABASE_URL` is missing.

## Service and repository boundaries

No domain packages exist yet. Follow these rules when adding them.

| Layer | Responsibility | How to test |
| :--- | :--- | :--- |
| Handler | HTTP decoding, status codes, response shape | Unit test with `httptest` and a fake service |
| Service | Business rules and authorisation | Unit test with a fake repository |
| Repository | SQL and row mapping | Integration test in `tests/integration/`; do not mock pgx |

Each consumer declares the small interface it needs (as `pinger` does for the
readiness handler), so a hand-written fake is enough.

## End-to-end tests

Not set up yet. They will run against the started application and are separate
from the two levels above.