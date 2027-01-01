# Store and goose migrations

This package owns the application's SQLite persistence: chats, messages, LocalDocs collections/documents/chunks, and the Go-backed settings rows. It uses `modernc.org/sqlite` and an embedded [goose](https://github.com/pressly/goose) provider. The migration path also uses `github.com/gofrs/flock` for an OS-level migration lock.

The intentional dependency choice is **goose only**: do not add GORM or `mattn/go-sqlite3` to this store. The current direct versions are goose `v3.30.2`, flock `v0.13.2`, and `modernc.org/sqlite v1.64.0`.

Theme and locale are not store settings. They live in WebView localStorage under `gpt4all-chat-theme` and `gpt4all-chat-locale`; the Go `settings` table stores model paths, server port, and max tokens. See `../docs/verification-current.md` for the storage evidence.

## Files

- `store.go` — the `Store` API and SQLite connection lifecycle.
- `migrate.go` — embedded provider, state inspection, exact schema validation, locking, legacy baseline recording, backups, and post-migration checks.
- `migrations/00001_initial_schema.sql` — the original six-table application schema and its Down annotation.
- `migrate_test.go` — new/reopen, legacy baseline, rejection, concurrency, backup, and provider Down tests.
- `store_test.go` — chat/message/settings persistence tests.

The default database is `$XDG_DATA_HOME/gpt4all-chat/gpt4all-chat.db`, or `~/.local/share/gpt4all-chat/gpt4all-chat.db` when `XDG_DATA_HOME` is unset. `GPT4ALL_CHAT_DATA_DIR` overrides the directory.

## Adding a migration

1. Add the next file as `store/migrations/00002_<description>.sql` (then `00003_...`, and so on). Versions must be contiguous starting at `1`; do not leave a gap or reuse a released version.
2. Use goose annotations:

   ```sql
   -- +goose Up
   -- The forward schema change.

   -- +goose Down
   -- The reverse change, if a reverse is safe and supported.
   ```

   Use goose statement annotations when a migration contains trigger bodies or other statements that require them.
3. Treat released migrations as immutable. Never edit `00001_initial_schema.sql` or another released file to make a new database look different; add a new version instead.
4. Do not add `IF NOT EXISTS` to conceal schema drift. In particular, the initial `CREATE TABLE` and `CREATE INDEX` statements deliberately omit it so an unexpected existing object fails instead of being silently accepted. The existing Down statements use `IF EXISTS` for teardown; that does not make an Up migration a drift-tolerant baseline.
5. Keep the Up and Down changes explicit and review data backfills separately from DDL. A Down migration can destroy data; it is not a casual recovery command.

## What Open checks

`Open(dir)` opens `dir/gpt4all-chat.db` and calls the migration path before returning a `Store`.

### Locking

The migration path acquires an OS-level `flock` at:

```text
<dir>/gpt4all-chat.db.goose.lock
```

The acquisition timeout is **30 seconds**, with a **50ms** retry interval. The lock covers inspection, backup, baseline/migration, and post-checks, so two application instances cannot run the legacy baseline concurrently. It is a migration lock only: `SetMaxOpenConns(1)` serializes connections within one Go pool, but neither that setting nor this flock prevents every cross-process `database is locked` error during normal Store operations. Stop other app instances before manual database work.

Do not delete the lock file as a recovery step. It is coordination state, not the database.

### State machine and validation

The migration path distinguishes new, legacy/unversioned, versioned, and partial states:

- A new database has no application objects and no goose version table; goose applies the embedded migrations.
- A legacy database with application objects but no positive applied version can be baselined only when its application schema exactly matches version 1. Missing, empty, and zero-only metadata are baseline candidates in this narrow case; the initial DDL is not rerun.
- Positive version history must be contiguous and include the expected zero row. Malformed, duplicate, out-of-order, negative, down/unapplied, missing-zero, newer-than-supported, and missing-application-schema states fail closed.
- Metadata without the required application schema is not treated as a valid new database.

Before migration, the code runs SQLite `integrity_check` and `foreign_key_check`, then compares the application objects in `sqlite_master` with a fresh reference database migrated to the expected version. The comparison excludes SQLite internal objects and `goose_db_version`, and normalizes SQL whitespace. The same integrity, foreign-key, and exact target-schema checks run after migration. A version match alone is never sufficient proof that the schema is correct.

### Legacy baseline and backups

A verified backup is created **only on the legacy-baseline path** (an exact-v1 application schema with no positive applied version). It is not created for every ordinary version-to-version upgrade and is not created for a new database.

The backup name is:

```text
<dir>/gpt4all-chat.pre-goose-<UTC timestamp>.db
```

The timestamp is generated in UTC with fractional seconds. The backup is created with SQLite `VACUUM INTO`, which does not overwrite an existing file; the code then sets mode `0600` and verifies integrity, foreign keys, and equality with the original application schema. `VACUUM INTO` provides a consistent SQLite backup while the migration lock is held.

A pre-backup rejection can mean that no backup exists. If a backup was created and a later step fails, the returned error includes its path. Preserve any reported backup and the original database for diagnosis; do not assume a failed open produced a usable backup.

For the real migration performed on 2027-01-01, the recorded manual and automatic backup paths and hashes are listed in `../docs/verification-current.md`.

## Required tests for a future v1 → v2 change

The current suite tests the v1 baseline and reopen behavior; it does not yet contain a v2 migration. When adding `00002`, add a dedicated pending-migration test that:

1. Creates a real version-1 database using the released v1 schema.
2. Inserts sentinel chat/message/settings/LocalDocs data, including an embedding where applicable.
3. Opens it with the new embedded v2 migration and asserts the applied version is 2.
4. Compares the resulting application schema with a fresh v2 reference schema and runs integrity/foreign-key checks.
5. Verifies every sentinel row and value survived, and verifies the expected backup behavior for that path.
6. Closes and reopens the database, asserting that the version history and data do not change on the idempotent reopen.
7. Adds rejection coverage for a mismatched v1 schema, malformed/partial metadata, and a failed v2 migration where practical.

Run at least:

```bash
go test ./store -count=1
go test -race ./store -count=1
go test ./... -count=1
go vet ./...
```

`TestGooseInitialMigrationDown` is a **provider test** that exercises goose's Down annotation against a temporary database. It is not a user-recovery runbook and must never be run against the real application database as a substitute for a backup/restore procedure.

## Recovery after a migration error

1. Stop all GPT4All Chat instances so no process holds the database or migration lock.
2. Preserve the original `gpt4all-chat.db`, every reported `*.pre-goose-*.db` backup, and the error text. Make a separate working copy before any inspection or repair.
3. Do not delete `goose_db_version`, do not delete the `.goose.lock` file, and do not rerun `00001_initial_schema.sql` manually. Those actions can destroy the evidence needed to distinguish a legacy, partial, or versioned database.
4. Check the reported state and backup with read-only SQLite queries where possible. If restoration is necessary, restore a verified backup to a new working copy, validate its integrity/foreign keys/schema, and only then replace the application database during a planned maintenance window.
5. If the state is malformed, partial, newer than the binary supports, or schema-mismatched, keep the application closed and ask the maintainer for a targeted recovery plan. Do not repeatedly reopen the app hoping the migration will succeed.

## Related documentation

- `../README.md` — build, data directory, and storage overview.
- `../docs/verification-current.md` — dated test and real-database evidence.
- `../PRODUCT.md` — product constraints and the goose-only dependency decision.
