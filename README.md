# Pavos

Pavos is an invoicing and financial management application.

## Technology Stack

- Frontend: React, TypeScript and Vite
- Backend: Go
- Database: PostgreSQL
- Infrastructure: Docker and AWS
- Authentication: AWS Cognito

## Repository Structure

- `frontend/` - React application
- `backend/` - Go API
- `infrastructure/` - infrastructure configuration
- `docs/` - project and technical documentation

## Prerequisites

- Docker Desktop
- Docker Compose

## Local Development

You need Docker Desktop. From the repository root:

```bash
cp .env.example .env        # first time only; do not overwrite an existing .env
docker volume create backend_pavos_pgdata
docker compose up --build -d
```

Update `.env` with your local database credentials if required.

The API is available at `http://localhost:8080` and PostgreSQL at `localhost:5432`.

Use URL-safe characters for `POSTGRES_PASSWORD`, or percent-encode reserved characters when constructing `DATABASE_URL`.

### Useful Commands

| Task | Command |
| :--- | :--- |
| Service status | `docker compose ps` |
| API logs | `docker compose logs api` |
| Database logs | `docker compose logs postgres` |
| Database shell | `docker compose exec postgres psql -U pavos -d pavos_invoice` |
| API health | `curl http://localhost:8080/health` |
| API readiness | `curl http://localhost:8080/ready` |
| Stop (keeps data) | `docker compose down` |

Do not use `docker compose down -v`: it deletes the database volume.

### Troubleshooting

- **Password authentication failed:** `.env` differs from the password the volume was initialised with. Editing `.env` does not change the stored password.
- **Port already in use:** stop any local `go run` process on port 8080, or local PostgreSQL on port 5432 (or change `POSTGRES_PORT`).
- **API unhealthy or restarting:** check `docker compose logs api postgres`.
- **Code changes not showing:** run `docker compose up --build`.

## Testing

See [backend/docs/testing.md](backend/docs/testing.md) for backend unit and integration testing instructions.