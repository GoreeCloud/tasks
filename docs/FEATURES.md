# Features

Internal revision: rev.2 | External version: not assigned | Last edited: 2026-12-29T00:54:57+00:00

## Current increment
Standalone fixed-interval advancement (imported); validated fixed, completion-relative and one-month calendar recurrence adapter. Original task lifecycle domain library: validated creation, content/list/priority/due editing, completion and reopening, recurring completion with a history receipt, and revision-conflict rejection. PostgreSQL storage increment: scoped task creation/read/edit/completion/reopen, transactional revision checks, atomic completion receipts and paginated completion history. Tested against disposable PostgreSQL 16.16, including concurrent writers and rollback on receipt failure. Initial snapshot restore rejects revision-one snapshots that claim a later update or a completed task. No UI, API, authentication, notifications, sync or production integration.

## Planned
- Core: unlimited tasks/lists without artificial product limits; nested subtasks, checklists, descriptions, duplication, bulk editing, templates, completion history, trash/recovery, attachments.
- Organization: folders/groups, Inbox, favorites, tags, priorities, sorting, smart lists, saved filters, search, private/shared lists.
- Scheduling: start/due/deadline, complex recurrence, multiple and recurring reminders, all-day tasks, permission-controlled location reminders, snooze, task calendar, overdue management.
- Capture: natural language Quick Add, date recognition, label suggestions, task breakdown, voice, clipboard, Android sharing, approved email-to-task.
- Family: shared lists, assignments, comments, permissions, shopping, chores, reminders, activity history.
- Personalization: themes, list icons/colors, default views, gestures, shortcuts, notification settings, accessible scaling.
- Offline: persistent local editing, conflict recovery, Open Sync, JSON/CSV, CalDAV interoperability, migration, backup/restore.
- Signatures: Task Capture, Daily Command, Intelligent Recurrence, Reminder Assurance, Offline Continuity, Family Lists, Task Time Machine, Task Bridge.
- Web and Android only. No standalone notes, habit tracker, Pomodoro, issue tracking, sprint/Gantt or enterprise project management.

## Completion receipt readback increment

The branch adds scoped, exact-revision `CompletionReceipt` lookup without a task mutation. It validates the stored task and receipt revision relationship, and returns not found for absent/cross-scope receipts. A caller still needs authorization and command-bound idempotency; the receipt alone does not identify the original caller or make a mutation retry safe. Disposable PostgreSQL and race tests cover the lookup after subsequent task changes.
