# Project trendmerch-api

One Paragraph of project description goes here

## Engineering Guidelines

This project follows a domain-driven modular monolith architecture with clean repository seams. Read [docs/architecture-guidelines.md](docs/architecture-guidelines.md) before adding new modules, repositories, handlers, or workflows.

## Getting Started

These instructions will get you a copy of the project up and running on your local machine for development and testing purposes. See deployment for notes on how to deploy the project on a live system.

## Configuration

Application configuration is loaded once at startup from `internal/config`. Local development can use a `.env` file; production and Docker deployments should provide normal environment variables. Missing `.env` files are ignored.

Create a local `.env` from the example file:

```bash
cp .env.example .env
```

`JWT_SECRET` is required. Optional values fall back to the defaults shown in `.env.example`; invalid explicit integer or duration values fail startup.

`DATABASE_URL` can be used as a full PostgreSQL connection string override. When it is empty, the app builds the connection string from the `TRENDMERCH_DB_*` variables.

## MakeFile

Run build make command with tests
```bash
make all
```

Build the application
```bash
make build
```

Run the application
```bash
make run
```

Seed local admin users after database migrations have been applied:
```bash
make seed
```

The local seed command creates missing users only and leaves existing rows unchanged:

| Email | Password | Role |
|---|---|---|
| `admin@example.com` | `SecurePass123` | `admin` |
| `manager@example.com` | `SecurePass123` | `manager` |

Create DB container
```bash
make docker-run
```

Shutdown DB Container
```bash
make docker-down
```

DB Integrations Test:
```bash
make itest
```

Live reload the application:
```bash
make watch
```

Run the test suite:
```bash
make test
```

Clean up binary from the last build:
```bash
make clean
```
