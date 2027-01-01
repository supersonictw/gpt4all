package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/database"
)

const legacyMigrationSchema = `
	CREATE TABLE IF NOT EXISTS chats (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		name       TEXT NOT NULL,
		model_path TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS messages (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		chat_id    INTEGER NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
		role       TEXT NOT NULL,
		content    TEXT NOT NULL,
		created_at TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_messages_chat_id ON messages(chat_id);
	CREATE TABLE IF NOT EXISTS collections (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		name       TEXT NOT NULL,
		created_at TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS documents (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
		name          TEXT NOT NULL,
		source_path   TEXT NOT NULL DEFAULT '',
		created_at    TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS chunks (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		document_id INTEGER NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
		chunk_index INTEGER NOT NULL,
		content     TEXT NOT NULL,
		embedding   BLOB NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_chunks_document_id ON chunks(document_id);
	CREATE INDEX IF NOT EXISTS idx_documents_collection_id ON documents(collection_id);
	CREATE TABLE IF NOT EXISTS settings (
		key   TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);
`

func openRawMigrationDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func createLegacyMigrationDB(t *testing.T, dir string) *sql.DB {
	t.Helper()
	db := openRawMigrationDB(t, filepath.Join(dir, "gpt4all-chat.db"))
	if _, err := db.Exec(legacyMigrationSchema); err != nil {
		t.Fatalf("create legacy schema: %v", err)
	}
	return db
}

func newMigrationVersionStore(t *testing.T) database.Store {
	t.Helper()
	versionStore, err := database.NewStore(goose.DialectSQLite3, goose.DefaultTablename)
	if err != nil {
		t.Fatalf("new goose version store: %v", err)
	}
	return versionStore
}

func closeMigrationDB(t *testing.T, db *sql.DB) {
	t.Helper()
	if err := db.Close(); err != nil {
		t.Fatalf("close raw database: %v", err)
	}
}

func requireGooseVersion(t *testing.T, db *sql.DB, want int64) {
	t.Helper()
	var got int64
	if err := db.QueryRow(`
		SELECT version_id FROM goose_db_version
		WHERE is_applied = 1 ORDER BY id DESC LIMIT 1`).Scan(&got); err != nil {
		t.Fatalf("read goose version: %v", err)
	}
	if got != want {
		t.Fatalf("goose version = %d, want %d", got, want)
	}
}

func migrationTableExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var exists int
	if err := db.QueryRow(`
		SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?)`, name,
	).Scan(&exists); err != nil {
		t.Fatalf("check table %s: %v", name, err)
	}
	return exists == 1
}

func preGooseBackups(t *testing.T, dir string) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, "gpt4all-chat.pre-goose-*.db"))
	if err != nil {
		t.Fatalf("glob backups: %v", err)
	}
	return paths
}

func TestGooseNewDatabaseAndReopen(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("Open new database: %v", err)
	}
	requireGooseVersion(t, s.db, initialSchemaVersion)
	for _, table := range []string{"chats", "messages", "collections", "documents", "chunks", "settings"} {
		if !migrationTableExists(t, s.db, table) {
			t.Errorf("new database is missing table %s", table)
		}
	}
	var versionRowsBeforeReopen int
	if err := s.db.QueryRow(`SELECT count(*) FROM goose_db_version`).Scan(&versionRowsBeforeReopen); err != nil {
		t.Fatalf("count goose versions before reopen: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := Open(dir)
	if err != nil {
		t.Fatalf("reopen migrated database: %v", err)
	}
	defer reopened.Close()
	requireGooseVersion(t, reopened.db, initialSchemaVersion)
	var versionRowsAfterReopen int
	if err := reopened.db.QueryRow(`SELECT count(*) FROM goose_db_version`).Scan(&versionRowsAfterReopen); err != nil {
		t.Fatalf("count goose versions after reopen: %v", err)
	}
	if versionRowsAfterReopen != versionRowsBeforeReopen {
		t.Fatalf(
			"goose version history changed after idempotent reopen: before=%d after=%d",
			versionRowsBeforeReopen,
			versionRowsAfterReopen,
		)
	}
	if backups := preGooseBackups(t, dir); len(backups) != 0 {
		t.Fatalf("new database unexpectedly created backups: %v", backups)
	}
}

func TestGooseBaselinesLegacyDatabaseAndPreservesData(t *testing.T) {
	dir := t.TempDir()
	legacy := createLegacyMigrationDB(t, dir)
	created := "2026-02-03T04:05:06Z"
	if _, err := legacy.Exec(`
		INSERT INTO chats (id, name, model_path, created_at, updated_at) VALUES (41, 'Legacy chat', '/models/legacy.gguf', ?, ?)`,
		created, created,
	); err != nil {
		t.Fatalf("insert legacy chat: %v", err)
	}
	if _, err := legacy.Exec(`
		INSERT INTO messages (id, chat_id, role, content, created_at) VALUES (51, 41, 'user', 'legacy message', ?)`,
		created,
	); err != nil {
		t.Fatalf("insert legacy message: %v", err)
	}
	if _, err := legacy.Exec(`INSERT INTO collections (id, name, created_at) VALUES (61, 'Legacy collection', ?)`, created); err != nil {
		t.Fatalf("insert legacy collection: %v", err)
	}
	if _, err := legacy.Exec(`
		INSERT INTO documents (id, collection_id, name, source_path, created_at)
		VALUES (71, 61, 'legacy.md', '/docs/legacy.md', ?)`, created,
	); err != nil {
		t.Fatalf("insert legacy document: %v", err)
	}
	wantEmbedding := []float32{1.25, -2.5, 8}
	if _, err := legacy.Exec(`
		INSERT INTO chunks (id, document_id, chunk_index, content, embedding)
		VALUES (81, 71, 3, 'legacy chunk', ?)`, floatsToBlob(wantEmbedding),
	); err != nil {
		t.Fatalf("insert legacy chunk: %v", err)
	}
	if _, err := legacy.Exec(`INSERT INTO settings (key, value) VALUES ('server_port', '9090')`); err != nil {
		t.Fatalf("insert legacy setting: %v", err)
	}
	closeMigrationDB(t, legacy)

	s, err := Open(dir)
	if err != nil {
		t.Fatalf("Open legacy database: %v", err)
	}
	requireGooseVersion(t, s.db, initialSchemaVersion)

	chats, err := s.ListChats()
	if err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	if len(chats) != 1 || chats[0].ID != 41 || chats[0].Name != "Legacy chat" || chats[0].ModelPath != "/models/legacy.gguf" {
		t.Fatalf("legacy chat was not preserved: %+v", chats)
	}
	messages, err := s.ListMessages(41)
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if len(messages) != 1 || messages[0].ID != 51 || messages[0].Content != "legacy message" {
		t.Fatalf("legacy message was not preserved: %+v", messages)
	}
	collections, err := s.ListCollections()
	if err != nil {
		t.Fatalf("ListCollections: %v", err)
	}
	if len(collections) != 1 || collections[0].ID != 61 || collections[0].Name != "Legacy collection" {
		t.Fatalf("legacy collection was not preserved: %+v", collections)
	}
	documents, err := s.ListDocuments(61)
	if err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	if len(documents) != 1 || documents[0].ID != 71 || documents[0].SourcePath != "/docs/legacy.md" {
		t.Fatalf("legacy document was not preserved: %+v", documents)
	}
	chunks, docNames, err := s.ListChunksWithDocs(61)
	if err != nil {
		t.Fatalf("ListChunksWithDocs: %v", err)
	}
	if len(chunks) != 1 || chunks[0].ID != 81 || chunks[0].ChunkIndex != 3 || !slices.Equal(chunks[0].Embedding, wantEmbedding) {
		t.Fatalf("legacy chunk or embedding was not preserved: %+v", chunks)
	}
	if len(docNames) != 1 || docNames[0] != "legacy.md" {
		t.Fatalf("legacy document name was not preserved: %v", docNames)
	}
	if got := s.GetSetting("server_port", ""); got != "9090" {
		t.Fatalf("legacy setting = %q, want 9090", got)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close migrated store: %v", err)
	}

	backups := preGooseBackups(t, dir)
	if len(backups) != 1 {
		t.Fatalf("pre-goose backups = %v, want exactly one", backups)
	}
	backup := openRawMigrationDB(t, backups[0])
	if err := checkDatabase(context.Background(), backup); err != nil {
		t.Fatalf("verify backup database: %v", err)
	}
	var backedUpName string
	if err := backup.QueryRow(`SELECT name FROM chats WHERE id = 41`).Scan(&backedUpName); err != nil {
		t.Fatalf("read backup chat: %v", err)
	}
	if backedUpName != "Legacy chat" {
		t.Fatalf("backup chat = %q, want Legacy chat", backedUpName)
	}
	if migrationTableExists(t, backup, "goose_db_version") {
		t.Fatal("pre-goose backup unexpectedly contains a version table")
	}
	closeMigrationDB(t, backup)

	reopened, err := Open(dir)
	if err != nil {
		t.Fatalf("reopen baselined database: %v", err)
	}
	requireGooseVersion(t, reopened.db, initialSchemaVersion)
	if err := reopened.Close(); err != nil {
		t.Fatalf("close reopened store: %v", err)
	}
	if backups := preGooseBackups(t, dir); len(backups) != 1 {
		t.Fatalf("idempotent reopen created extra backups: %v", backups)
	}
}

func TestGooseRejectsMismatchedLegacySchema(t *testing.T) {
	dir := t.TempDir()
	legacy := createLegacyMigrationDB(t, dir)
	if _, err := legacy.Exec(`ALTER TABLE chats ADD COLUMN unexpected TEXT`); err != nil {
		t.Fatalf("alter legacy schema: %v", err)
	}
	closeMigrationDB(t, legacy)

	if _, err := Open(dir); err == nil {
		t.Fatal("Open succeeded with a mismatched legacy schema")
	} else if !strings.Contains(err.Error(), "does not match goose version 1") {
		t.Fatalf("unexpected mismatch error: %v", err)
	}

	db := openRawMigrationDB(t, filepath.Join(dir, "gpt4all-chat.db"))
	if migrationTableExists(t, db, "goose_db_version") {
		t.Fatal("mismatched database was partially versioned")
	}
	if backups := preGooseBackups(t, dir); len(backups) != 0 {
		t.Fatalf("schema validation happened after backup: %v", backups)
	}
}

func TestGooseRejectsForeignKeyViolations(t *testing.T) {
	dir := t.TempDir()
	legacy := createLegacyMigrationDB(t, dir)
	if _, err := legacy.Exec(`PRAGMA foreign_keys = OFF`); err != nil {
		t.Fatalf("disable foreign keys for fixture: %v", err)
	}
	if _, err := legacy.Exec(`
		INSERT INTO messages (id, chat_id, role, content, created_at)
		VALUES (1, 999, 'user', 'orphaned', '2026-02-03T04:05:06Z')`); err != nil {
		t.Fatalf("insert orphaned message: %v", err)
	}
	closeMigrationDB(t, legacy)

	if _, err := Open(dir); err == nil {
		t.Fatal("Open succeeded with a foreign key violation")
	} else if !strings.Contains(err.Error(), "foreign_key_check") {
		t.Fatalf("unexpected foreign key error: %v", err)
	}
	if backups := preGooseBackups(t, dir); len(backups) != 0 {
		t.Fatalf("foreign key validation happened after backup: %v", backups)
	}
}

func TestGooseLegacyMetadataStatesBaselineWithoutRerunningDDL(t *testing.T) {
	for _, test := range []struct {
		name     string
		zeroOnly bool
	}{
		{name: "empty version table"},
		{name: "zero only", zeroOnly: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			legacy := createLegacyMigrationDB(t, dir)
			if _, err := legacy.Exec(`
				INSERT INTO chats (id, name, model_path, created_at, updated_at)
				VALUES (7, 'Retry chat', '', '2026-02-03T04:05:06Z', '2026-02-03T04:05:06Z')`); err != nil {
				t.Fatalf("insert legacy chat: %v", err)
			}
			ctx := context.Background()
			versionStore := newMigrationVersionStore(t)
			if err := versionStore.CreateVersionTable(ctx, legacy); err != nil {
				t.Fatalf("create version table: %v", err)
			}
			if test.zeroOnly {
				if err := versionStore.Insert(ctx, legacy, database.InsertRequest{Version: 0}); err != nil {
					t.Fatalf("insert zero version: %v", err)
				}
			}
			closeMigrationDB(t, legacy)

			s, err := Open(dir)
			if err != nil {
				t.Fatalf("Open legacy metadata retry: %v", err)
			}
			requireGooseVersion(t, s.db, initialSchemaVersion)
			chats, err := s.ListChats()
			if err != nil {
				t.Fatalf("ListChats: %v", err)
			}
			if len(chats) != 1 || chats[0].ID != 7 || chats[0].Name != "Retry chat" {
				t.Fatalf("legacy retry data was not preserved: %+v", chats)
			}
			if err := s.Close(); err != nil {
				t.Fatalf("Close: %v", err)
			}
			if backups := preGooseBackups(t, dir); len(backups) != 1 {
				t.Fatalf("legacy retry backups = %v, want one", backups)
			}
		})
	}
}

func TestGooseZeroOnlyMismatchedLegacySchemaIsRejected(t *testing.T) {
	dir := t.TempDir()
	legacy := createLegacyMigrationDB(t, dir)
	if _, err := legacy.Exec(`ALTER TABLE chats ADD COLUMN unexpected TEXT`); err != nil {
		t.Fatalf("alter legacy schema: %v", err)
	}
	ctx := context.Background()
	versionStore := newMigrationVersionStore(t)
	if err := versionStore.CreateVersionTable(ctx, legacy); err != nil {
		t.Fatalf("create version table: %v", err)
	}
	if err := versionStore.Insert(ctx, legacy, database.InsertRequest{Version: 0}); err != nil {
		t.Fatalf("insert zero version: %v", err)
	}
	closeMigrationDB(t, legacy)

	if _, err := Open(dir); err == nil {
		t.Fatal("Open succeeded with zero-only metadata and a mismatched schema")
	} else if !strings.Contains(err.Error(), "does not match goose version 1") {
		t.Fatalf("unexpected zero-only mismatch error: %v", err)
	}
	if backups := preGooseBackups(t, dir); len(backups) != 0 {
		t.Fatalf("zero-only schema validation happened after backup: %v", backups)
	}
	db := openRawMigrationDB(t, filepath.Join(dir, "gpt4all-chat.db"))
	var positiveVersions int
	if err := db.QueryRow(`SELECT count(*) FROM goose_db_version WHERE version_id > 0`).Scan(&positiveVersions); err != nil {
		t.Fatalf("count positive versions: %v", err)
	}
	if positiveVersions != 0 {
		t.Fatalf("mismatched zero-only database recorded %d positive versions", positiveVersions)
	}
}

func TestGooseRejectsPartialMetadataWithoutApplicationSchema(t *testing.T) {
	for _, test := range []struct {
		name     string
		zeroOnly bool
	}{
		{name: "empty version table"},
		{name: "zero only", zeroOnly: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			db := openRawMigrationDB(t, filepath.Join(dir, "gpt4all-chat.db"))
			ctx := context.Background()
			versionStore := newMigrationVersionStore(t)
			if err := versionStore.CreateVersionTable(ctx, db); err != nil {
				t.Fatalf("create version table: %v", err)
			}
			if test.zeroOnly {
				if err := versionStore.Insert(ctx, db, database.InsertRequest{Version: 0}); err != nil {
					t.Fatalf("insert zero version: %v", err)
				}
			}
			closeMigrationDB(t, db)

			if _, err := Open(dir); err == nil {
				t.Fatal("Open succeeded with partial metadata and no application schema")
			} else if !strings.Contains(err.Error(), "partial goose metadata") {
				t.Fatalf("unexpected partial metadata error: %v", err)
			}
		})
	}
}

func TestGooseRejectsPositiveVersionWithoutApplicationSchema(t *testing.T) {
	dir := t.TempDir()
	db := openRawMigrationDB(t, filepath.Join(dir, "gpt4all-chat.db"))
	provider, err := newMigrationProvider(db, goose.WithLogger(goose.NopLogger()))
	if err != nil {
		t.Fatalf("new provider: %v", err)
	}
	ctx := context.Background()
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("migrate fixture up: %v", err)
	}
	for _, table := range []string{"chunks", "documents", "collections", "messages", "chats", "settings"} {
		if _, err := db.Exec(`DROP TABLE ` + table); err != nil {
			t.Fatalf("drop fixture table %s: %v", table, err)
		}
	}
	closeMigrationDB(t, db)

	if _, err := Open(dir); err == nil {
		t.Fatal("Open succeeded with a positive version and no application schema")
	} else if !strings.Contains(err.Error(), "application schema is missing") {
		t.Fatalf("unexpected missing schema error: %v", err)
	}
}

func TestGooseConcurrentOpenSerializesLegacyBaseline(t *testing.T) {
	dir := t.TempDir()
	legacy := createLegacyMigrationDB(t, dir)
	if _, err := legacy.Exec(`
		INSERT INTO chats (id, name, model_path, created_at, updated_at)
		VALUES (1, 'Concurrent chat', '', '2026-02-03T04:05:06Z', '2026-02-03T04:05:06Z')`); err != nil {
		t.Fatalf("insert legacy chat: %v", err)
	}
	closeMigrationDB(t, legacy)

	type openResult struct {
		store *Store
		err   error
	}
	start := make(chan struct{})
	results := make(chan openResult, 2)
	for range 2 {
		go func() {
			<-start
			s, err := Open(dir)
			results <- openResult{store: s, err: err}
		}()
	}
	close(start)
	for range 2 {
		result := <-results
		if result.err != nil {
			t.Fatalf("concurrent Open: %v", result.err)
		}
		if err := result.store.Close(); err != nil {
			t.Fatalf("close concurrent store: %v", err)
		}
	}

	db := openRawMigrationDB(t, filepath.Join(dir, "gpt4all-chat.db"))
	requireGooseVersion(t, db, initialSchemaVersion)
	rows, err := db.Query(`SELECT version_id FROM goose_db_version ORDER BY id`)
	if err != nil {
		t.Fatalf("list version history: %v", err)
	}
	defer rows.Close()
	var versions []int64
	for rows.Next() {
		var version int64
		if err := rows.Scan(&version); err != nil {
			t.Fatalf("scan version history: %v", err)
		}
		versions = append(versions, version)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read version history: %v", err)
	}
	if !slices.Equal(versions, []int64{0, 1}) {
		t.Fatalf("concurrent Open produced version history %v, want [0 1]", versions)
	}
	if backups := preGooseBackups(t, dir); len(backups) != 1 {
		t.Fatalf("concurrent Open produced backups %v, want one", backups)
	}
}

func TestGooseInitialMigrationDown(t *testing.T) {
	db := openRawMigrationDB(t, ":memory:")
	provider, err := newMigrationProvider(db, goose.WithLogger(goose.NopLogger()))
	if err != nil {
		t.Fatalf("new provider: %v", err)
	}
	ctx := context.Background()
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	if _, err := provider.DownTo(ctx, 0); err != nil {
		t.Fatalf("migrate down: %v", err)
	}
	for _, table := range []string{"chats", "messages", "collections", "documents", "chunks", "settings"} {
		if migrationTableExists(t, db, table) {
			t.Errorf("table %s remains after down migration", table)
		}
	}
}
