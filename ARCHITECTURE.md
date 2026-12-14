# Architecture

Original React/TypeScript web and Kotlin/Jetpack Compose Android clients will use one versioned GoreeCloud API. Product domain services own validation and resource authorization; qualified Vikunja components remain isolated behind replaceable adapters. PostgreSQL is the planned server store; Room and consent-controlled IndexedDB support local persistence. Open Sync is the only planned cloud application-state synchronization platform; no competing sync backend.

Current source: engines/vikunja/recurrence and adapters/recurrence, standalone deterministic functions with no database, network or credentials. The full core engine, API, UI, data model, identity and integrations are not implemented. Keep private configuration outside public source.
