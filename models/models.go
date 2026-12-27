// Package models implements the gpt4all model catalog (models3.json)
// and local model file management.
package models

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// DefaultCatalogURL is the gpt4all model catalog endpoint.
const DefaultCatalogURL = "https://gpt4all.io/models/models3.json"

// DefaultModelBaseURL is prepended to filenames when an entry has no URL.
const DefaultModelBaseURL = "https://gpt4all.io/models/gguf/"

// CatalogEntry is one model in the gpt4all catalog (models3.json).
type CatalogEntry struct {
	Name           string `json:"name"`
	Filename       string `json:"filename"`
	Filesize       string `json:"filesize"`
	URL            string `json:"url"`
	Description    string `json:"description"`
	Order          string `json:"order"`
	RAMRequired    string `json:"ramrequired"`
	Parameters     string `json:"parameters"`
	Quant          string `json:"quant"`
	Type           string `json:"type"`
	Requires       string `json:"requires"`
	RemovedIn      string `json:"removedIn"`
	IsDefault      bool   `json:"-"`
	DisableGUI     bool   `json:"-"`
	EmbeddingModel bool   `json:"embeddingModel"`
	SHA256         string `json:"sha256sum"`
	MD5            string `json:"md5sum"`
}

// UnmarshalJSON handles the catalog's stringly-typed booleans
// ("isDefault": "true") alongside real JSON booleans.
func (e *CatalogEntry) UnmarshalJSON(data []byte) error {
	type alias CatalogEntry
	var raw struct {
		alias
		IsDefault  any `json:"isDefault"`
		DisableGUI any `json:"disableGUI"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*e = CatalogEntry(raw.alias)
	e.IsDefault = truthy(raw.IsDefault)
	e.DisableGUI = truthy(raw.DisableGUI)
	return nil
}

func truthy(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t == "true"
	}
	return false
}

// DownloadURL returns the entry's URL, falling back to the default base.
func (e *CatalogEntry) DownloadURL() string {
	if e.URL != "" {
		return e.URL
	}
	return DefaultModelBaseURL + e.Filename
}

// Hash returns the preferred hash algorithm and value for verification.
func (e *CatalogEntry) Hash() (algo, value string) {
	if e.SHA256 != "" {
		return "sha256", e.SHA256
	}
	if e.MD5 != "" {
		return "md5", e.MD5
	}
	return "", ""
}

// FetchCatalog downloads and parses the model catalog, caching it to
// cachePath when non-empty (mirrors gpt4all's models.json cache).
func FetchCatalog(url, cachePath string) ([]CatalogEntry, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			err = fmt.Errorf("catalog request failed: %s", resp.Status)
		} else {
			body, rerr := io.ReadAll(resp.Body)
			if rerr != nil {
				err = rerr
			} else {
				if cachePath != "" {
					_ = os.MkdirAll(filepath.Dir(cachePath), 0o755)
					_ = os.WriteFile(cachePath, body, 0o644)
				}
				return ParseCatalog(body)
			}
		}
	}
	// Fall back to the cache on network failure.
	if cachePath != "" {
		if body, rerr := os.ReadFile(cachePath); rerr == nil {
			if entries, perr := ParseCatalog(body); perr == nil {
				return entries, nil
			}
		}
	}
	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("failed to fetch catalog from %s", url)
}

// ParseCatalog parses models3.json content.
func ParseCatalog(data []byte) ([]CatalogEntry, error) {
	var entries []CatalogEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("parse catalog: %w", err)
	}
	out := entries[:0]
	for _, e := range entries {
		if e.DisableGUI || e.Name == "" || e.Filename == "" {
			continue
		}
		out = append(out, e)
	}
	// Stable ordering by the catalog's "order" field, then name.
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Order != out[j].Order {
			return out[i].Order < out[j].Order
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// InstalledModel describes a .gguf file present in the models directory.
type InstalledModel struct {
	Name    string
	Path    string
	Size    int64
	ModTime time.Time
}

// ListInstalled scans dir for .gguf files.
func ListInstalled(dir string) ([]InstalledModel, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []InstalledModel
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".gguf") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, InstalledModel{
			Name:    e.Name(),
			Path:    filepath.Join(dir, e.Name()),
			Size:    info.Size(),
			ModTime: info.ModTime(),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// SafeModelFilename validates that name is a plain .gguf filename
// (no path components), preventing path traversal on delete/download.
func SafeModelFilename(name string) error {
	if name == "" || name != filepath.Base(name) || !strings.HasSuffix(name, ".gguf") {
		return fmt.Errorf("invalid model filename: %q", name)
	}
	return nil
}
