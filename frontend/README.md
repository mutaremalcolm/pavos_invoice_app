# Pavos Frontend

The frontend application for Pavos, an invoicing and financial management platform.

## Technology Stack

- **Framework:** React
- **Language:** TypeScript
- **Build Tool:** Vite
- **Styling:** Tailwind CSS
- **UI Components:** shadcn/ui
- **Data Fetching:** TanStack Query
- **Forms:** React Hook Form
- **Validation:** Zod
- **Testing:** Vitest and React Testing Library

## Getting Started

### Prerequisites

- Node.js (LTS)
- Yarn (managed through Corepack)

### Installation

From the `frontend/` directory:

```bash
corepack enable
yarn install
```

### Environment Variables

Create a local environment file:

```bash
cp .env.example .env.local
```

Configure the required environment variables in `.env.local`.

Never commit local environment files or credentials.

### Development

Start the development server:

```bash
yarn dev
```

### Available Scripts

Refer to `package.json` for the authoritative list of available scripts.

Common scripts include:

```bash
yarn dev
yarn build
yarn lint
yarn test
```

Only use scripts that are defined in the project configuration.

## Project Structure

```text
src/
├── app/           # Application providers and routing
├── components/    # Shared and reusable UI components
│   ├── ui/
│   └── shared/
├── features/      # Feature-specific modules
├── hooks/         # Shared React hooks
├── lib/           # Utilities and configuration
├── services/      # API and external service integrations
├── types/         # Shared TypeScript types
├── styles/        # Global styles
└── main.tsx       # Application entry point
```

## Development Conventions

- Use TypeScript for application code.
- Use PascalCase for React components and camelCase for variables and functions.
- Use kebab-case for file names.
- Organise application functionality by feature.
- Keep reusable components in the shared components directory.
- Use Zod for schema validation.
- Use TanStack Query for server-state management.
- Keep API communication separate from presentation components.

## Backend Integration

The frontend communicates with the Pavos Go API through REST endpoints.

API configuration should be managed through environment variables rather than hardcoded URLs.

Refer to the root project README and architecture documentation for additional information.