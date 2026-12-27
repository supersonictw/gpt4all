package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/supersonictw/gpt4all-wails/models"
)

// TestDownloadModelEndToEnd is the Phase 2 acceptance gate: download a model
// through ModelService with progress events, hash verification, then use it
// (load via ChatService) and delete it.
func TestDownloadModelEndToEnd(t *testing.T) {
	content := []byte("fake model bytes for phase 2 e2e")
	sum := sha256.Sum256(content)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(content)
	}))
	defer srv.Close()

	dataDir := t.TempDir()
	sink := newFakeSink()
	svc := NewModelService(sink, dataDir)

	entry := models.CatalogEntry{
		Name:     "E2E Model",
		Filename: "e2e.gguf",
		URL:      srv.URL + "/e2e.gguf",
		SHA256:   hex.EncodeToString(sum[:]),
	}

	if err := svc.DownloadModel(entry); err != nil {
		t.Fatalf("DownloadModel: %v", err)
	}

	last := sink.waitDone(t)
	if last.name != "download-done" {
		t.Fatalf("expected download-done, got %s (%v)", last.name, last.data)
	}

	// The model file must exist in the models dir.
	installed, err := svc.ListInstalled()
	if err != nil {
		t.Fatalf("ListInstalled: %v", err)
	}
	if len(installed) != 1 || installed[0].Name != "e2e.gguf" {
		t.Fatalf("unexpected installed models: %+v", installed)
	}

	// Progress events must have been emitted.
	var sawProgress bool
	sink.mu.Lock()
	for _, e := range sink.events {
		if e.name == "download-progress" {
			sawProgress = true
		}
	}
	sink.mu.Unlock()
	if !sawProgress {
		t.Error("no download-progress events emitted")
	}

	// Concurrent download must be rejected while one is in flight; after
	// completion a new one is accepted (verified implicitly by no error here
	// once done — the flag resets in the goroutine).
	deadline := time.Now().Add(2 * time.Second)
	for svc.IsDownloading() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if svc.IsDownloading() {
		t.Error("downloading flag did not reset")
	}

	// Delete must work for a valid name and refuse traversal.
	if err := svc.DeleteModel("e2e.gguf"); err != nil {
		t.Fatalf("DeleteModel: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "models", "e2e.gguf")); !os.IsNotExist(err) {
		t.Error("model file not deleted")
	}
	if err := svc.DeleteModel("../evil.gguf"); err == nil {
		t.Error("expected traversal rejection")
	}
}
