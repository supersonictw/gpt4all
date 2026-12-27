// Package store provides SQLite persistence for chats and messages.
package store

import (
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Chat is a conversation record.
type Chat struct {
	ID        int64
	Name      string
	ModelPath string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Message is a single chat message.
type Message struct {
	ID        int64
	ChatID    int64
	Role      string // "user", "assistant", or "system"
	Content   string
	CreatedAt time.Time
}

// Store wraps the SQLite database.
type Store struct {
	db *sql.DB
}

// DefaultDir returns the default data directory for the application.
func DefaultDir() (string, error) {
	if dir := os.Getenv("GPT4ALL_WAILS_DATA_DIR"); dir != "" {
		return dir, nil
	}
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dataHome = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dataHome, "gpt4all-wails"), nil
}

// Open opens (creating if necessary) the database at dir/gpt4all-wails.db
// and applies the schema.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "gpt4all-wails.db"))
	if err != nil {
		return nil, err
	}
	// SQLite allows only one writer; a single connection keeps things simple
	// and avoids "database is locked" errors under concurrent access.
	db.SetMaxOpenConns(1)

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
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
	`)
	return err
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// CreateChat inserts a new chat and returns it.
func (s *Store) CreateChat(name, modelPath string) (*Chat, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(
		`INSERT INTO chats (name, model_path, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		name, modelPath, now, now,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &Chat{ID: id, Name: name, ModelPath: modelPath, CreatedAt: mustTime(now), UpdatedAt: mustTime(now)}, nil
}

// ListChats returns all chats, most recently updated first.
func (s *Store) ListChats() ([]Chat, error) {
	rows, err := s.db.Query(`SELECT id, name, model_path, created_at, updated_at FROM chats ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var chats []Chat
	for rows.Next() {
		var c Chat
		var created, updated string
		if err := rows.Scan(&c.ID, &c.Name, &c.ModelPath, &created, &updated); err != nil {
			return nil, err
		}
		c.CreatedAt = mustTime(created)
		c.UpdatedAt = mustTime(updated)
		chats = append(chats, c)
	}
	return chats, rows.Err()
}

// DeleteChat removes a chat and its messages.
func (s *Store) DeleteChat(id int64) error {
	if _, err := s.db.Exec(`DELETE FROM messages WHERE chat_id = ?`, id); err != nil {
		return err
	}
	res, err := s.db.Exec(`DELETE FROM chats WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("chat not found")
	}
	return nil
}

// AddMessage appends a message to a chat and bump the chat's updated_at.
func (s *Store) AddMessage(chatID int64, role, content string) (*Message, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(
		`INSERT INTO messages (chat_id, role, content, created_at) VALUES (?, ?, ?, ?)`,
		chatID, role, content, now,
	)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`UPDATE chats SET updated_at = ? WHERE id = ?`, now, chatID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &Message{ID: id, ChatID: chatID, Role: role, Content: content, CreatedAt: mustTime(now)}, nil
}

// ListMessages returns a chat's messages in chronological order.
func (s *Store) ListMessages(chatID int64) ([]Message, error) {
	rows, err := s.db.Query(
		`SELECT id, chat_id, role, content, created_at FROM messages WHERE chat_id = ? ORDER BY id ASC`,
		chatID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var msgs []Message
	for rows.Next() {
		var m Message
		var created string
		if err := rows.Scan(&m.ID, &m.ChatID, &m.Role, &m.Content, &created); err != nil {
			return nil, err
		}
		m.CreatedAt = mustTime(created)
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}

// RenameChat updates a chat's name.
func (s *Store) RenameChat(id int64, name string) error {
	if name == "" {
		return errors.New("name must not be empty")
	}
	res, err := s.db.Exec(`UPDATE chats SET name = ?, updated_at = ? WHERE id = ?`,
		name, time.Now().UTC().Format(time.RFC3339), id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("chat %d not found", id)
	}
	return nil
}

func mustTime(rfc3339 string) time.Time {
	t, err := time.Parse(time.RFC3339, rfc3339)
	if err != nil {
		return time.Time{}
	}
	return t
}

// Collection is a named group of documents for LocalDocs RAG.
type Collection struct {
	ID        int64
	Name      string
	CreatedAt time.Time
}

// Document is an indexed file within a collection.
type Document struct {
	ID           int64
	CollectionID int64
	Name         string
	SourcePath   string
	CreatedAt    time.Time
}

// Chunk is a text segment with its embedding vector.
type Chunk struct {
	ID         int64
	DocumentID int64
	ChunkIndex int
	Content    string
	Embedding  []float32
}

// CreateCollection inserts a new collection.
func (s *Store) CreateCollection(name string) (*Collection, error) {
	if name == "" {
		return nil, errors.New("collection name must not be empty")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`INSERT INTO collections (name, created_at) VALUES (?, ?)`, name, now)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &Collection{ID: id, Name: name, CreatedAt: mustTime(now)}, nil
}

// ListCollections returns all collections.
func (s *Store) ListCollections() ([]Collection, error) {
	rows, err := s.db.Query(`SELECT id, name, created_at FROM collections ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Collection
	for rows.Next() {
		var c Collection
		var created string
		if err := rows.Scan(&c.ID, &c.Name, &created); err != nil {
			return nil, err
		}
		c.CreatedAt = mustTime(created)
		out = append(out, c)
	}
	return out, rows.Err()
}

// DeleteCollection removes a collection and its documents and chunks.
func (s *Store) DeleteCollection(id int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM chunks WHERE document_id IN (SELECT id FROM documents WHERE collection_id = ?)`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM documents WHERE collection_id = ?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM collections WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("collection not found")
	}
	return tx.Commit()
}

// AddDocument inserts a document into a collection.
func (s *Store) AddDocument(collectionID int64, name, sourcePath string) (*Document, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(
		`INSERT INTO documents (collection_id, name, source_path, created_at) VALUES (?, ?, ?, ?)`,
		collectionID, name, sourcePath, now,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &Document{ID: id, CollectionID: collectionID, Name: name, SourcePath: sourcePath, CreatedAt: mustTime(now)}, nil
}

// ListDocuments returns a collection's documents.
func (s *Store) ListDocuments(collectionID int64) ([]Document, error) {
	rows, err := s.db.Query(
		`SELECT id, collection_id, name, source_path, created_at FROM documents WHERE collection_id = ? ORDER BY id ASC`,
		collectionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Document
	for rows.Next() {
		var d Document
		var created string
		if err := rows.Scan(&d.ID, &d.CollectionID, &d.Name, &d.SourcePath, &created); err != nil {
			return nil, err
		}
		d.CreatedAt = mustTime(created)
		out = append(out, d)
	}
	return out, rows.Err()
}

// AddChunks inserts a document's chunks in one transaction.
// Embeddings are stored as little-endian float32 blobs.
func (s *Store) AddChunks(documentID int64, contents []string, embeddings [][]float32) error {
	if len(contents) != len(embeddings) {
		return errors.New("contents and embeddings length mismatch")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT INTO chunks (document_id, chunk_index, content, embedding) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for i, content := range contents {
		if _, err := stmt.Exec(documentID, i, content, floatsToBlob(embeddings[i])); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListChunksWithDocs returns collection chunks with originating document names.
func (s *Store) ListChunksWithDocs(collectionID int64) ([]Chunk, []string, error) {
	rows, err := s.db.Query(`
		SELECT c.id, c.document_id, c.chunk_index, c.content, c.embedding, d.name
		FROM chunks c JOIN documents d ON c.document_id = d.id
		WHERE d.collection_id = ? ORDER BY c.id ASC`, collectionID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var chunks []Chunk
	var docNames []string
	for rows.Next() {
		var c Chunk
		var blob []byte
		var docName string
		if err := rows.Scan(&c.ID, &c.DocumentID, &c.ChunkIndex, &c.Content, &blob, &docName); err != nil {
			return nil, nil, err
		}
		c.Embedding = blobToFloats(blob)
		chunks = append(chunks, c)
		docNames = append(docNames, docName)
	}
	return chunks, docNames, rows.Err()
}

func floatsToBlob(f []float32) []byte {
	buf := make([]byte, 4*len(f))
	for i, v := range f {
		binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(v))
	}
	return buf
}

func blobToFloats(b []byte) []float32 {
	n := len(b) / 4
	out := make([]float32, n)
	for i := 0; i < n; i++ {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:]))
	}
	return out
}

// GetSetting returns the value for key, or def when unset.
func (s *Store) GetSetting(key, def string) string {
	var value string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if err != nil {
		return def
	}
	return value
}

// SetSetting upserts a setting value.
func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(
		`INSERT INTO settings (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		key, value,
	)
	return err
}
