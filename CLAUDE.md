# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Development Commands

### Build & Run
- `go run cmd/main.go serve` - Start the GraphQL API server
- `go run cmd/main.go relay outbox` - Publish `outbox_events` rows (activity events) to NATS JetStream; deployed as its own pod
- `go build -o main cmd/main.go` - Build the binary
- Database is Postgres (DBHOST/DBPORT/DBUSERNAME/DBPASSWORD/DBNAME/DBSSL); NATS via NATSURL

### Testing
- `go test ./...` - Run all tests (`internal/services/*` tests are pure; `internal/events` too)
- `make test-integration` - End-to-end tests (build tag `integration`) against a real Postgres with the migrations applied
- `go test -v ./http/handlers/...` - Run specific handler tests

### Code Generation
- `make gql` or `go run github.com/99designs/gqlgen generate` - Generate GraphQL code
- `make generate` - Generate mocks and GraphQL code
- `make mocks` - Generate mock files

### Database Operations
- `go run cmd/main.go migrate up` - Run database migrations
- `make migrate` - Run migrations (alias)
- `make create-migration name=migration_name` - Create new migration
- `migrate create -ext sql -dir db/migrations -seq migration_name` - Alternative migration creation

## Activity events
- `AddAnime`/`UpdateAnime`/`AddWork`/`UpdateWork` upsert inside a transaction and, when the row was created or its status or score changed, write an `outbox_events` row (subject `user-activity`, see `internal/events`). Progress-only saves (episodes, chapters, tags, rewatch) emit nothing, so the feed stays quiet.
- `DeleteAnime`/`DeleteWork` emit `anime.removed`/`work.removed`.
- `MarkEpisodeWatched`/`MarkChapterRead` go through the repository directly and never emit.
- `relay outbox` (go-outbox-lib) publishes rows with `Nats-Msg-Id` = event id; consumers dedupe on the payload `id`.

## Architecture Overview

This is a Go-based GraphQL microservice for anime list management with the following structure:

### Core Components
- **GraphQL API**: Built with gqlgen, provides federated GraphQL schema
- **Database**: MySQL with GORM as ORM, managed migrations in `db/migrations/`
- **Message Queue**: Apache Pulsar integration for event publishing
- **Metrics**: Prometheus and DataDog integration via `weeb-vip/go-metrics-lib`

### Directory Structure
- `cmd/` - Application entry point with Cobra CLI commands
- `graph/` - GraphQL schema definitions, resolvers, and generated code
- `internal/` - Core business logic:
  - `commands/` - CLI command implementations (serve, migrate, etc.)
  - `db/` - Database connection and repository pattern implementations
  - `resolvers/` - GraphQL resolver implementations
  - `services/` - Business logic layer
- `http/` - HTTP server setup, middleware (logging, CORS, request info)
- `metrics/` - Metrics collection and publishing

### Key Features
- **User Lists**: CRUD operations for anime lists per user
- **User Anime**: Track anime in lists with status, progress, ratings
- **Authentication**: Uses `@Authenticated` directive (external auth service)
- **Admin-only fields**: `@hasRole(role: "admin")` on a field restricts it to users whose gateway-set `x-user-roles` header carries that role (UNAUTHORIZED without a user, FORBIDDEN without the role); implemented in `internal/directives/hasrole.go`.
- **Federation**: GraphQL federation support with `@key` directives

### Database Entities
- `user_list` - User's anime lists
- `user_anime` - Anime entries within lists with metadata

### Configuration
- Environment-specific configs in `config/` directory
- Docker containerization with distroless final image
- Runs on port 3000 in container

### Development Dependencies
- Go 1.23
- MySQL 8.0.33 (via docker-compose)
- Redis 5.0.5 (via docker-compose)