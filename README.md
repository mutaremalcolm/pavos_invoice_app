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

## Local Development

### Prerequisites

- Docker Desktop
- Docker Compose

### Environment Configuration

Copy the example environment file:

```bash
cp .env.example .env
```

Update the values in `.env` if required.

### Database Setup

The PostgreSQL database runs through Docker Compose from the repository root.

For a fresh local environment, create the persistent Docker volume:

```bash
docker volume create backend_pavos_pgdata
```

Start PostgreSQL:

```bash
docker compose up -d
```

Check the service status:

```bash
docker compose ps
```

View PostgreSQL logs:

```bash
docker compose logs -f postgres
```

### Database Access

Connect to PostgreSQL using:

```bash
docker compose exec postgres psql -U pavos -d pavos_invoice
```

### Stopping Services

Stop the running services:

```bash
docker compose down
```

The PostgreSQL data is stored in a persistent Docker volume and is retained when the Compose project is stopped.

**Important:** Do not remove the PostgreSQL volume during normal development, as this permanently deletes the local database data.