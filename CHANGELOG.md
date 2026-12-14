# Changelog

## Unreleased — first import increment

- Extracted Vikunja fixed-interval recurrence calculation and regression tests.
- Added first-party validated recurrence adapter with completion-relative and monthly calculation.
- Product scope, objectives, import register and roadmap established. No app release.

- Added deterministic task creation, editing, completion, reopening, recurrence advancement and completion receipt generation with revision validation and negative tests. No persistent store or API yet.

- Added PostgreSQL persistence, validated snapshot restoration, scoped lookups, revision-safe transitions and atomic history; isolated PostgreSQL 16.16 test passes with eight concurrent completions (one success), receipt failure rollback and new-connection readback. Corrected initial DDL comment delimiter failure. Hosted CI qualification pending.
