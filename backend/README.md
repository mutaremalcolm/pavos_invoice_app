# Pavos Backend

## Database Setup
- **Engine & Pinned Version:** PostgreSQL \`16-alpine\` (defined in \`docker-compose.yml\`).
- **Database Name:** \`pavos_invoice\`

### 1. Start PostgreSQL Locally
\`\`\`bash
cp .env.example .env
docker compose up -d
\`\`\`

### 2. Environment Variables

| Variable | Description | Default / Example |
| :--- | :--- | :--- |
| \`PORT\` | HTTP server port | \`8080\` |
| \`APP_ENV\` | Runtime environment | \`development\` |
| \`DATABASE_URL\` | PostgreSQL connection URI | \`postgres://pavos:pavos_local_dev@localhost:5432/pavos_invoice?sslmode=disable\` |

### 3. Migrations (Goose)
Install the Goose CLI:
\`\`\`bash
go install $G/pressly/goose/v3/cmd/goose@latest
\`\`\`

**Conventions:**
- Migrations live in \`backend/migrations/\`.
- Use sequential numbering (\`00001_name.sql\`) via \`goose -dir migrations -s create <name> sql\`.
- Every migration file must include both \`-- +goose Up\` and \`-- +goose Down\` blocks.

**Run & Rollback:**
\`\`\`bash
export GOOSE_DRIVER=postgres
export GOOSE_DBSTRING="postgres://pavos:pavos_local_dev@localhost:5432/pavos_invoice?sslmode=disable"
export GOOSE_MIGRATION_DIR=./migrations

goose up       # Apply migrations
goose down     # Roll back last migration
goose status   # Check status
\`\`\`

## Testing
See [docs/testing.md](docs/testing.md).