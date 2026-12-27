package models

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

const catalogFixture = `[
  {
    "name": "Model B", "filename": "b.gguf", "filesize": "2000000000",
    "order": "b", "isDefault": "true", "sha256sum": "abc123",
    "description": "second", "ramrequired": "8", "parameters": "7B", "quant": "Q4"
  },
  {
    "name": "Model A", "filename": "a.gguf", "filesize": "1000000000",
    "order": "a", "md5sum": "def456", "embeddingModel": true
  },
  {
    "name": "Hidden", "filename": "h.gguf", "disableGUI": "true", "order": "a"
  }
]`

func TestParseCatalog(t *testing.T) {
	entries, err := ParseCatalog([]byte(catalogFixture))
	if err != nil {
		t.Fatalf("ParseCatalog: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries (disableGUI filtered), got %d", len(entries))
	}
	// Ordered by "order" field.
	if entries[0].Name != "Model A" || entries[1].Name != "Model B" {
		t.Errorf("unexpected order: %s, %s", entries[0].Name, entries[1].Name)
	}
	// Stringly boolean parsed.
	if !entries[1].IsDefault {
		t.Error("isDefault string \"true\" not parsed")
	}
	// Hash preference: sha256 over md5.
	algo, val := entries[1].Hash()
	if algo != "sha256" || val != "abc123" {
		t.Errorf("unexpected hash: %s %s", algo, val)
	}
	algo, val = entries[0].Hash()
	if algo != "md5" || val != "def456" {
		t.Errorf("unexpected md5 fallback: %s %s", algo, val)
	}
	// Default download URL fallback.
	if got := entries[0].DownloadURL(); got != DefaultModelBaseURL+"a.gguf" {
		t.Errorf("unexpected download URL: %s", got)
	}
}

func TestSafeModelFilename(t *testing.T) {
	for _, bad := range []string{"", "../evil.gguf", "a/b.gguf", "model.bin", ".."} {
		if err := SafeModelFilename(bad); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
	if err := SafeModelFilename("model.gguf"); err != nil {
		t.Errorf("valid filename rejected: %v", err)
	}
}

func TestDownloadVerifiesHash(t *testing.T) {
	content := []byte("fake gguf content for testing")
	sum := sha256.Sum256(content)
	wantHash := hex.EncodeToString(sum[:])

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(len(content)))
		w.Write(content)
	}))
	defer srv.Close()

	dir := t.TempDir()
	entry := CatalogEntry{
		Name:     "Test",
		Filename: "test.gguf",
		URL:      srv.URL + "/test.gguf",
		SHA256:   wantHash,
	}

	var progresses []DownloadProgress
	path, err := Download(entry, dir, func(p DownloadProgress) {
		progresses = append(progresses, p)
	})
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	if path != filepath.Join(dir, "test.gguf") {
		t.Errorf("unexpected path: %s", path)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read downloaded file: %v", err)
	}
	if string(got) != string(content) {
		t.Error("downloaded content mismatch")
	}
	if len(progresses) == 0 {
		t.Error("no progress callbacks")
	}
	last := progresses[len(progresses)-1]
	if last.Downloaded != int64(len(content)) {
		t.Errorf("final progress downloaded=%d, want %d", last.Downloaded, len(content))
	}
	// No partial file left behind.
	if _, err := os.Stat(path + ".part"); !os.IsNotExist(err) {
		t.Error("partial file left behind")
	}
}

func TestDownloadHashMismatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("tampered content"))
	}))
	defer srv.Close()

	dir := t.TempDir()
	entry := CatalogEntry{
		Name:     "Test",
		Filename: "test.gguf",
		URL:      srv.URL,
		SHA256:   "0000000000000000000000000000000000000000000000000000000000000000",
	}
	if _, err := Download(entry, dir, nil); err == nil {
		t.Fatal("expected hash mismatch error")
	}
	// Partial file must be cleaned up.
	if _, err := os.Stat(filepath.Join(dir, "test.gguf.part")); !os.IsNotExist(err) {
		t.Error("partial file not cleaned up after hash mismatch")
	}
	if _, err := os.Stat(filepath.Join(dir, "test.gguf")); !os.IsNotExist(err) {
		t.Error("final file should not exist after hash mismatch")
	}
}

func TestListInstalled(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"b.gguf", "a.gguf", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	installed, err := ListInstalled(dir)
	if err != nil {
		t.Fatalf("ListInstalled: %v", err)
	}
	if len(installed) != 2 {
		t.Fatalf("expected 2 .gguf files, got %d", len(installed))
	}
	if installed[0].Name != "a.gguf" || installed[1].Name != "b.gguf" {
		t.Errorf("unexpected order: %+v", installed)
	}
	// Missing directory is not an error.
	if _, err := ListInstalled(filepath.Join(dir, "nope")); err != nil {
		t.Errorf("missing dir should return nil, nil: %v", err)
	}
}
