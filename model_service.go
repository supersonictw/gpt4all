package main

import (
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/supersonictw/gpt4all-wails/models"
)

// ModelService exposes the model catalog, downloads, and local model
// management to the frontend. Download progress streams via events:
//   - "download-progress" (models.DownloadProgress)
//   - "download-done"     (string): filename
//   - "download-error"    (string): error message
type ModelService struct {
	events eventSink

	mu          sync.Mutex
	modelsDir   string
	cachePath   string
	downloading bool
}

// NewModelService creates a ModelService with models stored under
// dataDir/models and the catalog cache at dataDir/models3.json.
func NewModelService(events eventSink, dataDir string) *ModelService {
	return &ModelService{
		events:    events,
		modelsDir: filepath.Join(dataDir, "models"),
		cachePath: filepath.Join(dataDir, "models3.json"),
	}
}

// ModelsDir returns the directory where models are stored.
func (s *ModelService) ModelsDir() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.modelsDir
}

// ListInstalled returns the .gguf files present in the models directory.
func (s *ModelService) ListInstalled() ([]models.InstalledModel, error) {
	s.mu.Lock()
	dir := s.modelsDir
	s.mu.Unlock()
	return models.ListInstalled(dir)
}

// FetchCatalog downloads (or reads from cache) the gpt4all model catalog.
func (s *ModelService) FetchCatalog() ([]models.CatalogEntry, error) {
	s.mu.Lock()
	cache := s.cachePath
	s.mu.Unlock()
	return models.FetchCatalog(models.DefaultCatalogURL, cache)
}

// DownloadModel downloads a catalog entry in the background. It returns
// immediately; progress arrives via "download-progress" and completion via
// "download-done" (payload: filename) or "download-error".
func (s *ModelService) DownloadModel(entry models.CatalogEntry) error {
	s.mu.Lock()
	if s.downloading {
		s.mu.Unlock()
		return errors.New("another download is in progress")
	}
	s.downloading = true
	dir := s.modelsDir
	s.mu.Unlock()

	go func() {
		defer func() {
			s.mu.Lock()
			s.downloading = false
			s.mu.Unlock()
		}()
		_, err := models.Download(entry, dir, func(p models.DownloadProgress) {
			s.events.Emit("download-progress", p)
		})
		if err != nil {
			s.events.Emit("download-error", err.Error())
			return
		}
		s.events.Emit("download-done", entry.Filename)
	}()
	return nil
}

// IsDownloading reports whether a download is in progress.
func (s *ModelService) IsDownloading() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.downloading
}

// DeleteModel removes an installed model file. The name must be a plain
// .gguf filename inside the models directory.
func (s *ModelService) DeleteModel(name string) error {
	if err := models.SafeModelFilename(name); err != nil {
		return err
	}
	s.mu.Lock()
	dir := s.modelsDir
	s.mu.Unlock()
	path := filepath.Join(dir, name)
	if filepath.Dir(path) != dir {
		return errors.New("refusing to delete outside models directory")
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	return nil
}
