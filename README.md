# GoreeCloud Tasks

Your tasks. Your time. Your control.

Personal and family task management for web and native Android. This is an independent backend-first Rebranded Import, not an upstream frontend reskin. The present source increment is an isolated recurrence library, product adapter, deterministic task lifecycle domain and PostgreSQL storage component, not a working app or deployed server.

## Build and test

Go 1.27.5 (module minimum 1.27.0): `go test ./...`, `go vet ./...`. The PostgreSQL integration test uses the pinned pgx database driver. Set TASKS_TEST_POSTGRES_DSN only to a disposable, empty test database; the integration test creates synthetic records. Hosted CI provisions an isolated service. Without that variable the integration test is explicitly skipped. No application or production server is available.

- [Features](docs/FEATURES.md)
- [Objectives](docs/OBJECTIVES.md)
- [Roadmap](docs/ROADMAP.md)
- [Architecture](ARCHITECTURE.md)
- [Import provenance](IMPORTS.md)
- [Security](SECURITY.md)

AGPL-3.0-or-later; original Vikunja notices retained. See LICENSE and licenses/vikunja/LICENSE.
