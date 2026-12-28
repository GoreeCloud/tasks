# Architecture

Original React/TypeScript web and Kotlin/Jetpack Compose Android clients will use one versioned GoreeCloud API. Product domain services own validation and resource authorization; qualified Vikunja components remain isolated behind replaceable adapters. PostgreSQL is the planned server store; Room and consent-controlled IndexedDB support local persistence. Open Sync is the only planned cloud application-state synchronization platform; no competing sync backend.

Current source: engines/vikunja/recurrence and adapters/recurrence, standalone deterministic functions with no database, network or credentials. The full core engine, API, UI, data model, identity and integrations are not implemented. Keep private configuration outside public source.

The first-party core/tasks value-based lifecycle library validates fields, enforces revision preconditions on transitions, and uses the recurrence adapter on completion. Completion receipts and state must be committed atomically using stored-revision compare-and-swap by a future authorized service. This library is not an authentication or persistence boundary. Monthly anchor and missed-occurrence semantics remain unresolved.

The storage/postgres package uses database/sql, parameterized queries, scoped composite keys, row locking and stored-revision comparison. Task state and completion receipt commit in one transaction. JSONB preserves snapshot precision. Scope IDs must be supplied by a trusted authorized application service; scope filtering is not authentication or resource policy. The initial explicit schema is not a production migration framework. pgx v5.11.0 is pinned for integration tests; license notices and module checksums retained. Retry receipt replay, backup/restore and API integration are outstanding.
