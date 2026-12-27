package main

import (
	"path/filepath"
	"testing"

	"github.com/supersonictw/gpt4all-wails/store"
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
