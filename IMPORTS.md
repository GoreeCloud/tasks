# Import register

## Vikunja recurrence increment

Upstream: https://github.com/go-vikunja/vikunja, v2.8.0, verified commit 6e788bf87cebe50e2b8d034b213fcf94ae5449ee (GitHub commit signature verification valid). Retrieved 2026-12-14.

- Source: pkg/models/tasks.go, SHA-256 498050486c0b0b8fecddf8b36783e8bd00e9c6dcde37497341764e82f479c9. Extract addRepeatIntervalToTime with original copyright and license header, imports math/time only; export a narrow Advance wrapper. Constant-time arithmetic and saturation/overflow guards retained.
- Tests: pkg/models/tasks_test.go, SHA-256 726a919235a9445d97fd65f982794a9fb1174964530b304d917ace59a03eef19. Extract TestAddRepeatIntervalToTime, replace testify assertion with stdlib time equality; all nine cases retained. Original header retained.
- License: AGPL-3.0-or-later; upstream LICENSE SHA-256 0d96a4ff68ad6d4b6f1f30f713b18d5184912ba8dd389f86aa7710db079abcb0. Exact license copy retained.
- Excluded: original frontend, desktop, database models, migrations, permissions, routes, assets, integrations and unrelated utilities. Full backend is not yet imported; frontend embedding, model dependency closure and database authorization require additional qualification. No exposed endpoint.
- Ownership: GoreeCloud maintains the extracted component and adapter; monitor upstream advisory/release changes, review exact diff and rerun tests before upgrades. Full revision dependency/security audit pending.
- Product adapter: input validation, explicit timezone, fixed/completion-relative/monthly modes, no state mutation. DST gaps/overlaps, repeated month-end anchor, reminder offsets and missed-month policy require separate product decisions and tests.

Tududi, Tasks.org and OpenTodo remain candidates only; no code from them imported.
