package models

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// DownloadProgress reports incremental download state.
type DownloadProgress struct {
	Name       string
	Downloaded int64
	Total      int64
}

// Download fetches a catalog entry into destDir, verifying its hash.
// The file is written to a temporary name and renamed into place only
// after the hash matches. progress is called periodically (may be nil).
// Returns the final file path.
func Download(entry CatalogEntry, destDir string, progress func(DownloadProgress)) (string, error) {
	if err := SafeModelFilename(entry.Filename); err != nil {
		return "", err
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", err
	}

	algo, wantHash := entry.Hash()

	client := &http.Client{Timeout: 30 * time.Minute}
	resp, err := client.Get(entry.DownloadURL())
	if err != nil {
		return "", fmt.Errorf("download %s: %w", entry.Name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download %s: %s", entry.Name, resp.Status)
	}

	finalPath := filepath.Join(destDir, entry.Filename)
	partPath := finalPath + ".part"
	f, err := os.Create(partPath)
	if err != nil {
		return "", err
	}
	defer func() {
		f.Close()
		// Clean up the partial file unless the download completed.
		if _, serr := os.Stat(partPath); serr == nil {
			_ = os.Remove(partPath)
		}
	}()

	var h hash.Hash
	switch algo {
	case "sha256":
		h = sha256.New()
	case "md5":
		h = md5.New()
	default:
		h = sha256.New() // hash computed but not verified when catalog lacks one
	}

	total := resp.ContentLength
	var downloaded int64
	buf := make([]byte, 256*1024)
	lastEmit := time.Now()
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return "", werr
			}
			h.Write(buf[:n])
			downloaded += int64(n)
			if progress != nil && time.Since(lastEmit) > 200*time.Millisecond {
				progress(DownloadProgress{Name: entry.Filename, Downloaded: downloaded, Total: total})
				lastEmit = time.Now()
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return "", fmt.Errorf("download %s: %w", entry.Name, rerr)
		}
	}
	if err := f.Close(); err != nil {
		return "", err
	}

	if wantHash != "" {
		got := hex.EncodeToString(h.Sum(nil))
		if got != wantHash {
			return "", fmt.Errorf("hash mismatch for %s: got %s, want %s", entry.Filename, got, wantHash)
		}
	}

	if err := os.Rename(partPath, finalPath); err != nil {
		return "", err
	}
	if progress != nil {
		progress(DownloadProgress{Name: entry.Filename, Downloaded: downloaded, Total: total})
	}
	return finalPath, nil
}
