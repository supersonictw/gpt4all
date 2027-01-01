# Current verification addendum

**Addendum written:** 2027-01-01T01:50:07.674Z
**Scope:** documentation-only follow-up. This file adds current, dated evidence; it does not rewrite the historical measurements in `.impeccable/review/verification.json` and does not authorize or claim application behavior changes.

## Current native runtime

Read-only checks during this addendum found:

- Binary: `/home/supersonic/工作區/gpt4all/bin/gpt4all-chat`
- OS process: `587986 /home/supersonic/工作區/gpt4all/bin/gpt4all-chat`
- Native AT-SPI preference verification returned:

  ```json
  {"uiTheme":"system","uiLocale":"zh-TW","db":{"theme":"system","locale":"zh-TW"}}
  ```

- The visible locale label remains exactly `正體中文`; locale values remain `en` and `zh-TW`.
- A separate read-only AT-SPI visibility check returned `closeVisible: true`, `reopenVisible: false`, and therefore `sidebarExpandedInferred: true`. The app was left running and expanded; no collapse/reopen action was performed for this documentation pass.

The older `572115` PID in `.impeccable/review/verification.json` belongs to that file's earlier capture. It is historical evidence, not the current process identity.

## Two preference storage systems

Theme and locale are **not** Go Settings SQLite rows.

### Go SQLite

Read-only inspection of:

```text
/home/supersonic/.local/share/gpt4all-chat/gpt4all-chat.db
```

found:

- goose version rows `(version_id, is_applied)`: `[(0, 1), (1, 1)]`.
- `PRAGMA integrity_check`: `ok`.
- `pragma_foreign_key_check` violations: `0`.
- Application tables: `chats`, `messages`, `collections`, `documents`, `chunks`, and `settings`, plus the separate `goose_db_version` table.
- The application schema and row counts match the manual pre-goose backup described below. At this check, all six application tables contained zero rows; this is an observation of this local database, not a general product claim.

The Go settings service reads/writes only `chat_model_path`, `embedding_model_path`, `server_port`, and `max_tokens` in this database. See `settings_service.go` and `store/README.md`.

### WebView localStorage

The current WebKit storage database is:

```text
/home/supersonic/.local/share/gpt4all-chat/storage/yUZUtPKNye9JTgj1yf2MorcgZExAncXDDdk0gD0CQm8/yUZUtPKNye9JTgj1yf2MorcgZExAncXDDdk0gD0CQm8/LocalStorage/localstorage.sqlite3
```

Read-only queries against `ItemTable` found these keys and UTF-16LE values:

| Key | Decoded value |
| --- | --- |
| `gpt4all-chat-theme` | `system` |
| `gpt4all-chat-locale` | `zh-TW` |

The `db` object in the native AT-SPI output above refers to this WebView storage check, not to the Go `settings` table. Documentation and any future Settings hint should keep those two storage systems distinct.

## Migration and backup evidence

The implementation uses embedded goose `v3.30.2`, `github.com/gofrs/flock v0.13.2`, and `modernc.org/sqlite v1.64.0`. It does not use GORM or `mattn/go-sqlite3`. The migration state machine, exact schema checks, lock, baseline recording, and backup behavior are documented in [`../store/README.md`](../store/README.md).

The following backups were re-opened read-only during this addendum. Both reported `integrity_check = ok`, zero foreign-key violations, no `goose_db_version` table, and the original six-table application schema:

| Backup | Mode | Size | SHA-256 |
| --- | --- | ---: | --- |
| `/home/supersonic/.local/share/gpt4all-chat/backups/gpt4all-chat.pre-goose-manual-20270101T012404161Z.db` | `0600` | 49152 bytes | `a66c20c0200bcc4d64d42f26fd87d3792abd64834dc62e78b30346f83a799ffd` |
| `/home/supersonic/.local/share/gpt4all-chat/gpt4all-chat.pre-goose-20270101T012432.829421332Z.db` | `0600` | 49152 bytes | `ec4bd4ac9a711423b141b6e3eb48aaab7f6d3305f38f3b23df91d01d6df549f2` |

An earlier controlled test using a copy of the real database with synthetic sentinel data also passed: versions `[0,1]`, application schema unchanged, sentinel chat/message/setting preserved, and one verified mode-`0600` backup. Temporary copies were deleted afterward. That controlled copy test is not a substitute for real GGUF or RAG E2E.

## Fresh command results for this addendum

The following commands completed successfully after the documentation edits began; no application source logic was changed by this addendum:

```text
go test ./... -count=1                 PASS
go test -race ./store -count=1         PASS
go vet ./...                           PASS
go mod verify                          PASS — all modules verified
npx --no-install vue-tsc --noEmit      PASS (run from frontend/)
```

The frontend typecheck emitted only npm's warning about the unknown project config `minimum-release-age`; it did not emit a TypeScript error. Earlier implementation records also contain successful frontend production and native production builds, but those build results are not represented here as a new real-inference test.

## Computed-style evidence

[`evidence/computed-styles-2027-01-01.json`](evidence/computed-styles-2027-01-01.json) was captured at `2027-01-01T01:45:08.443Z`. It records the measured control variants used by `DESIGN.md`, including:

- body `14px/21px`, weight `400`;
- welcome title `30px/36px`, weight `600`;
- primary single-line action `36px`, ghost single-line action `38px`, and compact primary action `36px`;
- settings input `40px`, compact inputs `36px`, composer textarea `14px/24px` with `40–160px` limits;
- desktop reopen `36×36`, small-viewport reopen `40×40`;
- a `1440px` touch-desktop context with `pointer: coarse = true` and a reopen button that remained `36×36`.

This is browser layout/computed-style evidence only. Wails backend services are unavailable in that browser session. The chip and source-strip fixtures are synthetic; the fixture's inline height is not a canonical chip height.

## Historical record and durability

`.impeccable/review/verification.json` retains its original `capturedAt`, old PID, old dependency flag, measurements, and scoped review verdicts. Its top-level capture time predates some later rechecks, and its `gormOrGooseDependenciesAdded: false` value was true only before goose was added. New metadata identifies the record as historical and points to this addendum; old measurements are not falsified or silently updated.

`.impeccable/review/.gitignore` contains `*` and describes that directory as local runtime state, never committed. Durable current documentation and computed-style evidence therefore live under `docs/`; the old review directory must not be treated as durable committed proof merely because it exists in this working session.

## Known gaps / not claimed

- The additional user-pinned **40px coarse-pointer** reopen override is not implemented. Current behavior is viewport-based: `36px` at widths `≥768px`, `40px` below `768px`. The touch-desktop measurement above directly demonstrates the gap.
- Real GGUF inference and real RAG-source rendering remain unexercised. Synthetic source/chip layouts are not E2E evidence.
- The build provenance scan returned `SCAN: 15 rasters, 14 missing`; see [`asset-provenance-status.md`](asset-provenance-status.md). The scoped asset sidecar is not an every-shipping-raster provenance claim.
- No commit was created for this documentation work.
