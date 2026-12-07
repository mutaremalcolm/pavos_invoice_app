
# Repository Conventions

## Repository Structure

Pavos uses a monorepo containing separate frontend,
backend, infrastructure and documentation directories.

## Naming

- Repository: snake_case
- Directories: lowercase
- TypeScript files: kebab-case
- React components: PascalCase
- Go packages: lowercase
- Go files: snake_case
- SQL identifiers: snake_case
- Documentation files: kebab-case

## Git Branching

The main branch is `main`.

Work should be performed on descriptive branches:

- feature/
- fix/
- chore/
- docs/

## Commit Messages

Use Conventional Commits:

- feat:
- fix:
- chore:
- docs:
- test:
- refactor:
- build:
- ci:

## Environment Variables

- Never commit actual credentials.
- Commit `.env.example` templates.
- Keep local `.env` files ignored.
- Document required environment variables.

## Architecture

- Frontend owns presentation and client-side state.
- Backend owns business logic and authorisation.
- PostgreSQL owns persistent relational data.
- Infrastructure configuration is kept separate
  from application source code.

## Documentation

Significant architectural decisions must be
documented in `docs/adr/`.

Development instructions must be kept up to date.
