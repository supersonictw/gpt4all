package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/gofrs/flock"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/database"
)

const initialSchemaVersion int64 = 1

//go:embed migrations/*.sql
var migrationFiles embed.FS

type migrationState struct {
	hasApplicationObjects bool
	hasVersionTable       bool
	hasPositiveVersion    bool
	currentVersion        int64
}

// migrate applies embedded goose migrations while holding an OS-level lock
// across inspection, backup, migration, and verification.
func migrate(db *sql.DB, dbPath string) (retErr error) {
	lockCtx, cancelLock := context.WithTimeout(context.Background(), 30*time.Second)
	unlock, err := lockMigration(lockCtx, dbPath)
	cancelLock()
	if err != nil {
		return err
	}

	backupPath := ""
	defer func() {
		if err := unlock(); err != nil && retErr == nil {
			retErr = fmt.Errorf("release goose migration lock: %w", err)
		}
		if retErr != nil && backupPath != "" {
			retErr = fmt.Errorf("%w (pre-migration backup: %s)", retErr, backupPath)
		}
	}()

	ctx := context.Background()
	if err := checkDatabase(ctx, db); err != nil {
		return err
	}
	provider, err := newMigrationProvider(db)
	if err != nil {
		return fmt.Errorf("create goose provider: %w", err)
	}
	targetVersion, err := targetMigrationVersion(provider)
	if err != nil {
		return err
	}
	state, err := inspectMigrationState(ctx, db)
	if err != nil {
		return err
	}

	switch {
	case state.hasPositiveVersion:
		if state.currentVersion > targetVersion {
			return fmt.Errorf("database goose version %d is newer than supported version %d", state.currentVersion, targetVersion)
		}
		if !state.hasApplicationObjects {
			return fmt.Errorf("goose version %d exists but the application schema is missing; no migration was applied", state.currentVersion)
		}
		if err := validateSchemaVersion(ctx, db, state.currentVersion); err != nil {
			return fmt.Errorf("verify current schema before goose migration: %w", err)
		}
	case state.hasApplicationObjects:
		// Missing, empty, and zero-only metadata are all baseline candidates,
		// but only when the application objects exactly match version 1.
		if err := validateSchemaVersion(ctx, db, initialSchemaVersion); err != nil {
			return fmt.Errorf("verify legacy schema before goose baseline: %w", err)
		}
		backupPath, err = backupDatabase(ctx, db, dbPath)
		if err != nil {
			return err
		}
		if err := recordLegacyBaseline(ctx, db); err != nil {
			return fmt.Errorf("record goose baseline: %w", err)
		}
	case state.hasVersionTable:
		return errors.New("partial goose metadata exists without an application schema; no migration was applied")
		// No application objects and no version table is a new database.
	}

	if state.hasPositiveVersion && state.currentVersion == targetVersion {
		// The preflight integrity and exact schema checks already passed.
		return nil
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("goose migration failed: %w", err)
	}
	if err := checkDatabase(ctx, db); err != nil {
		return fmt.Errorf("check database after goose migration: %w", err)
	}
	if err := validateSchemaVersion(ctx, db, targetVersion); err != nil {
		return fmt.Errorf("verify schema after goose migration: %w", err)
	}
	return nil
}

func lockMigration(ctx context.Context, dbPath string) (func() error, error) {
	fileLock := flock.New(dbPath + ".goose.lock")
	locked, err := fileLock.TryLockContext(ctx, 50*time.Millisecond)
	if err != nil {
		return nil, fmt.Errorf("acquire goose migration lock: %w", err)
	}
	if !locked {
		return nil, errors.New("acquire goose migration lock: lock was not acquired")
	}
	return fileLock.Unlock, nil
}

func newMigrationProvider(db *sql.DB, opts ...goose.ProviderOption) (*goose.Provider, error) {
	migrations, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return nil, err
	}
	options := []goose.ProviderOption{goose.WithDisableGlobalRegistry(true)}
	options = append(options, opts...)
	return goose.NewProvider(goose.DialectSQLite3, db, migrations, options...)
}

func targetMigrationVersion(provider *goose.Provider) (int64, error) {
	versions := make(map[int64]bool)
	var target int64
	for _, source := range provider.ListSources() {
		versions[source.Version] = true
		if source.Version > target {
			target = source.Version
		}
	}
	if target < initialSchemaVersion {
		return 0, fmt.Errorf("embedded goose migrations have no version %d baseline", initialSchemaVersion)
	}
	for version := int64(1); version <= target; version++ {
		if !versions[version] {
			return 0, fmt.Errorf("embedded goose migrations are missing version %d", version)
		}
	}
	return target, nil
}

// inspectMigrationState validates the simple, contiguous, applied history
// produced by this application's up-only migrations. Malformed, down, duplicate,
// out-of-order, negative, and zero-misplaced histories fail closed. Empty or
// zero-only metadata is not a positive history; migrate may accept it only as
// an exact-version-1 legacy baseline candidate after schema validation.
func inspectMigrationState(ctx context.Context, db database.DBTxConn) (migrationState, error) {
	var state migrationState
	var hasSchema int
	if err := db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM sqlite_master
			WHERE name NOT LIKE 'sqlite_%' AND name <> 'goose_db_version'
		)`,
	).Scan(&hasSchema); err != nil {
		return state, fmt.Errorf("inspect application schema: %w", err)
	}
	state.hasApplicationObjects = hasSchema == 1

	var objectType string
	err := db.QueryRowContext(ctx, `SELECT type FROM sqlite_master WHERE name = 'goose_db_version'`).Scan(&objectType)
	if errors.Is(err, sql.ErrNoRows) {
		return state, nil
	}
	if err != nil {
		return state, fmt.Errorf("inspect goose version table: %w", err)
	}
	if objectType != "table" {
		return state, fmt.Errorf("goose version object has type %q, not table", objectType)
	}
	state.hasVersionTable = true

	rows, err := db.QueryContext(ctx, `SELECT version_id, is_applied FROM goose_db_version ORDER BY id`)
	if err != nil {
		return state, fmt.Errorf("read goose version history: %w", err)
	}
	defer rows.Close()

	rowIndex := 0
	expectedVersion := int64(0)
	seenZero := false
	for rows.Next() {
		var version int64
		var applied bool
		if err := rows.Scan(&version, &applied); err != nil {
			return state, fmt.Errorf("read goose version row: %w", err)
		}
		if version < 0 || !applied {
			return state, fmt.Errorf("invalid goose version history at version %d (applied=%t)", version, applied)
		}
		if rowIndex == 0 && version == 0 {
			seenZero = true
			rowIndex++
			continue
		}
		if version == 0 {
			return state, errors.New("invalid goose version history: duplicate or misplaced version 0")
		}
		expectedVersion++
		if version != expectedVersion {
			return state, fmt.Errorf("invalid goose version history: got version %d, expected %d", version, expectedVersion)
		}
		state.hasPositiveVersion = true
		state.currentVersion = version
		rowIndex++
	}
	if err := rows.Err(); err != nil {
		return state, fmt.Errorf("read goose version history: %w", err)
	}
	if state.hasPositiveVersion && !seenZero {
		return state, errors.New("invalid goose version history: positive versions are missing version 0")
	}
	return state, nil
}

// recordLegacyBaseline writes version 0 when needed and version 1 in one
// transaction through goose's version store. It does not rerun the initial DDL.
func recordLegacyBaseline(ctx context.Context, db *sql.DB) error {
	versionStore, err := database.NewStore(goose.DialectSQLite3, goose.DefaultTablename)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	state, err := inspectMigrationState(ctx, tx)
	if err != nil {
		return err
	}
	if !state.hasApplicationObjects || state.hasPositiveVersion {
		return errors.New("database state changed before the legacy baseline could be recorded")
	}
	if !state.hasVersionTable {
		if err := versionStore.CreateVersionTable(ctx, tx); err != nil {
			return err
		}
	}
	var zeroRows int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM goose_db_version WHERE version_id = 0`).Scan(&zeroRows); err != nil {
		return err
	}
	if zeroRows == 0 {
		if err := versionStore.Insert(ctx, tx, database.InsertRequest{Version: 0}); err != nil {
			return err
		}
	}
	if err := versionStore.Insert(ctx, tx, database.InsertRequest{Version: initialSchemaVersion}); err != nil {
		return err
	}
	return tx.Commit()
}

// validateSchemaVersion compares application objects with a fresh reference
// database migrated to the requested version.
func validateSchemaVersion(ctx context.Context, db database.DBTxConn, version int64) error {
	reference, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return fmt.Errorf("open schema reference database: %w", err)
	}
	defer reference.Close()
	reference.SetMaxOpenConns(1)

	provider, err := newMigrationProvider(reference, goose.WithLogger(goose.NopLogger()))
	if err != nil {
		return fmt.Errorf("create schema reference provider: %w", err)
	}
	if _, err := provider.UpTo(ctx, version); err != nil {
		return fmt.Errorf("build goose version %d reference schema: %w", version, err)
	}

	existingSchema, err := schemaSnapshot(ctx, db)
	if err != nil {
		return fmt.Errorf("read existing schema: %w", err)
	}
	referenceSchema, err := schemaSnapshot(ctx, reference)
	if err != nil {
		return fmt.Errorf("read reference schema: %w", err)
	}
	if !slices.Equal(existingSchema, referenceSchema) {
		return fmt.Errorf(
			"database schema does not match goose version %d (existing objects: %d, reference objects: %d)",
			version,
			len(existingSchema),
			len(referenceSchema),
		)
	}
	return nil
}

type schemaObject struct {
	kind      string
	name      string
	tableName string
	sql       string
}

func schemaSnapshot(ctx context.Context, db database.DBTxConn) ([]schemaObject, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT type, name, tbl_name, COALESCE(sql, '')
		FROM sqlite_master
		WHERE name NOT LIKE 'sqlite_%' AND name <> 'goose_db_version'
		ORDER BY type, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var objects []schemaObject
	for rows.Next() {
		var object schemaObject
		if err := rows.Scan(&object.kind, &object.name, &object.tableName, &object.sql); err != nil {
			return nil, err
		}
		object.sql = strings.Join(strings.Fields(object.sql), " ")
		objects = append(objects, object)
	}
	return objects, rows.Err()
}

func checkDatabase(ctx context.Context, db database.DBTxConn) error {
	problems, err := integrityProblems(ctx, db)
	if err != nil {
		return fmt.Errorf("sqlite integrity_check: %w", err)
	}
	if len(problems) > 0 {
		return fmt.Errorf("sqlite integrity_check failed: %s", strings.Join(problems, "; "))
	}

	var violations int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM pragma_foreign_key_check`).Scan(&violations); err != nil {
		return fmt.Errorf("sqlite foreign_key_check: %w", err)
	}
	if violations != 0 {
		return fmt.Errorf("sqlite foreign_key_check found %d violation(s)", violations)
	}
	return nil
}

func integrityProblems(ctx context.Context, db database.DBTxConn) ([]string, error) {
	rows, err := db.QueryContext(ctx, `PRAGMA integrity_check`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var problems []string
	for rows.Next() {
		var result string
		if err := rows.Scan(&result); err != nil {
			return nil, err
		}
		if result != "ok" {
			problems = append(problems, result)
		}
	}
	return problems, rows.Err()
}

// backupDatabase creates and verifies a consistent SQLite backup before an
// unversioned database is baselined. VACUUM INTO never overwrites a file.
func backupDatabase(ctx context.Context, db *sql.DB, dbPath string) (string, error) {
	ext := filepath.Ext(dbPath)
	base := strings.TrimSuffix(dbPath, ext)
	backupPath := fmt.Sprintf(
		"%s.pre-goose-%s%s",
		base,
		time.Now().UTC().Format("20060102T150405.000000000Z"),
		ext,
	)
	if _, err := os.Stat(backupPath); err == nil {
		return "", fmt.Errorf("pre-goose backup already exists: %s", backupPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("inspect pre-goose backup path: %w", err)
	}

	if _, err := db.ExecContext(ctx, `VACUUM INTO ?`, backupPath); err != nil {
		return backupPath, fmt.Errorf("create pre-goose backup: %w", err)
	}
	if err := os.Chmod(backupPath, 0o600); err != nil {
		return backupPath, fmt.Errorf("protect pre-goose backup: %w", err)
	}

	backup, err := sql.Open("sqlite", backupPath)
	if err != nil {
		return backupPath, fmt.Errorf("open pre-goose backup for verification: %w", err)
	}
	defer backup.Close()
	backup.SetMaxOpenConns(1)
	if err := checkDatabase(ctx, backup); err != nil {
		return backupPath, fmt.Errorf("verify pre-goose backup: %w", err)
	}
	originalSchema, err := schemaSnapshot(ctx, db)
	if err != nil {
		return backupPath, fmt.Errorf("read original schema for backup verification: %w", err)
	}
	backupSchema, err := schemaSnapshot(ctx, backup)
	if err != nil {
		return backupPath, fmt.Errorf("read backup schema for verification: %w", err)
	}
	if !slices.Equal(originalSchema, backupSchema) {
		return backupPath, errors.New("pre-goose backup schema does not match the original database")
	}
	return backupPath, nil
}
