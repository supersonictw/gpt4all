package main

import (
	"path/filepath"
	"testing"

	"github.com/supersonictw/gpt4all-chat/store"
)

func TestSettingsServiceRoundTrip(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	svc := NewSettingsService(st)

	// Defaults when nothing persisted.
	def := svc.GetSettings()
	if def.ServerPort != 8080 || def.MaxTokens != 256 {
		t.Errorf("unexpected defaults: %+v", def)
	}

	want := Settings{
		ChatModelPath:      "/models/chat.gguf",
		EmbeddingModelPath: "/models/embed.gguf",
		ServerPort:         9090,
		MaxTokens:          512,
	}
	if err := svc.SaveSettings(want); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	got := svc.GetSettings()
	if got != want {
		t.Errorf("round trip mismatch: got %+v want %+v", got, want)
	}

	// Invalid persisted ints fall back to defaults.
	if err := st.SetSetting("server_port", "not-a-number"); err != nil {
		t.Fatal(err)
	}
	if got := svc.GetSettings().ServerPort; got != 8080 {
		t.Errorf("expected default port on invalid value, got %d", got)
	}
}

func TestSettingsServicePersistenceAcrossOpen(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	st, err := store.Open(dir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	want := Settings{
		ChatModelPath:      "/models/persisted-chat.gguf",
		EmbeddingModelPath: "/models/persisted-embed.gguf",
		ServerPort:         9191,
		MaxTokens:          768,
	}
	if err := NewSettingsService(st).SaveSettings(want); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	reopened, err := store.Open(dir)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer reopened.Close()
	if got := NewSettingsService(reopened).GetSettings(); got != want {
		t.Errorf("settings did not survive reopen: got %+v want %+v", got, want)
	}
}
