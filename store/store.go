// Package store provides SQLite persistence for chats and messages.
package store

import (
	"database/sql"
	"errors"
	"fmt"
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
