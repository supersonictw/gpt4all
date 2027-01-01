package store

import (
	"path/filepath"
	"testing"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestChatCRUD(t *testing.T) {
	s := openTestStore(t)

	chat, err := s.CreateChat("Test chat", "/models/x.gguf")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if chat.ID == 0 {
		t.Fatal("expected non-zero chat ID")
	}

	if _, err := s.AddMessage(chat.ID, "user", "hello"); err != nil {
		t.Fatalf("AddMessage user: %v", err)
	}
	if _, err := s.AddMessage(chat.ID, "assistant", "hi there"); err != nil {
		t.Fatalf("AddMessage assistant: %v", err)
	}

	msgs, err := s.ListMessages(chat.ID)
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}
	if msgs[0].Role != "user" || msgs[0].Content != "hello" {
		t.Errorf("unexpected first message: %+v", msgs[0])
	}
	if msgs[1].Role != "assistant" || msgs[1].Content != "hi there" {
		t.Errorf("unexpected second message: %+v", msgs[1])
	}

	chats, err := s.ListChats()
	if err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	if len(chats) != 1 || chats[0].Name != "Test chat" {
		t.Fatalf("unexpected chats: %+v", chats)
	}

	if err := s.RenameChat(chat.ID, "Renamed"); err != nil {
		t.Fatalf("RenameChat: %v", err)
	}
	chats, _ = s.ListChats()
	if chats[0].Name != "Renamed" {
		t.Errorf("rename did not persist: %+v", chats[0])
	}

	if err := s.DeleteChat(chat.ID); err != nil {
		t.Fatalf("DeleteChat: %v", err)
	}
	msgs, err = s.ListMessages(chat.ID)
	if err != nil {
		t.Fatalf("ListMessages after delete: %v", err)
	}
	if len(msgs) != 0 {
		t.Errorf("expected messages cascaded on delete, got %d", len(msgs))
	}
	if err := s.DeleteChat(chat.ID); err == nil {
		t.Error("expected error deleting non-existent chat")
	}
}

func TestPersistenceAcrossOpen(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	chat, err := s.CreateChat("Persistent", "")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if _, err := s.AddMessage(chat.ID, "user", "remember me"); err != nil {
		t.Fatalf("AddMessage: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	s2, err := Open(dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s2.Close()
	chats, err := s2.ListChats()
	if err != nil {
		t.Fatalf("ListChats after reopen: %v", err)
	}
	if len(chats) != 1 || chats[0].ID != chat.ID || chats[0].Name != "Persistent" {
		t.Fatalf("chat did not survive reopen: %+v", chats)
	}
	msgs, err := s2.ListMessages(chat.ID)
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if len(msgs) != 1 || msgs[0].Content != "remember me" {
		t.Fatalf("data did not survive reopen: %+v", msgs)
	}
}

func TestSettings(t *testing.T) {
	s := openTestStore(t)
	if got := s.GetSetting("missing", "fallback"); got != "fallback" {
		t.Errorf("expected fallback, got %q", got)
	}
	if err := s.SetSetting("server_port", "9090"); err != nil {
		t.Fatalf("SetSetting: %v", err)
	}
	if got := s.GetSetting("server_port", ""); got != "9090" {
		t.Errorf("expected 9090, got %q", got)
	}
	// Upsert overwrites.
	if err := s.SetSetting("server_port", "8080"); err != nil {
		t.Fatalf("SetSetting upsert: %v", err)
	}
	if got := s.GetSetting("server_port", ""); got != "8080" {
		t.Errorf("expected 8080 after upsert, got %q", got)
	}
}
