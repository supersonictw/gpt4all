package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"sync"

	"github.com/supersonictw/gpt4all-wails/docparse"
	"github.com/supersonictw/gpt4all-wails/inference"
	"github.com/supersonictw/gpt4all-wails/rag"
	"github.com/supersonictw/gpt4all-wails/store"
)

// IndexProgress reports document indexing state.
type IndexProgress struct {
	CollectionID int64
	Document     string
	Current      int
	Total        int
}

// LocalDocsService manages document collections for retrieval-augmented
// generation. Indexing runs in the background and reports via events:
//   - "index-progress" (IndexProgress)
//   - "index-done"     (string): collection ID
//   - "index-error"    (string): error message
type LocalDocsService struct {
	events eventSink
	store  *store.Store

	mu            sync.Mutex
	embedder      *inference.Model
	embeddingPath string
	indexing      bool
}

// NewLocalDocsService creates a LocalDocsService.
func NewLocalDocsService(events eventSink, st *store.Store) *LocalDocsService {
	return &LocalDocsService{events: events, store: st}
}

// LoadEmbeddingModel loads the GGUF model used to embed documents and queries.
func (s *LocalDocsService) LoadEmbeddingModel(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.indexing {
		return errors.New("cannot load embedding model while indexing")
	}
	m, err := inference.LoadEmbeddingModel(path, 2048, 512)
	if err != nil {
		return err
	}
	if s.embedder != nil {
		s.embedder.Close()
	}
	s.embedder = m
	s.embeddingPath = path
	return nil
}

// EmbeddingModelPath returns the loaded embedding model path.
func (s *LocalDocsService) EmbeddingModelPath() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.embeddingPath
}

// CreateCollection creates a document collection.
func (s *LocalDocsService) CreateCollection(name string) (store.Collection, error) {
	c, err := s.store.CreateCollection(name)
	if err != nil {
		return store.Collection{}, err
	}
	return *c, nil
}

// ListCollections returns all collections.
func (s *LocalDocsService) ListCollections() ([]store.Collection, error) {
	return s.store.ListCollections()
}

// DeleteCollection deletes a collection and its documents.
func (s *LocalDocsService) DeleteCollection(id int64) error {
	return s.store.DeleteCollection(id)
}

// ListDocuments returns a collection's documents.
func (s *LocalDocsService) ListDocuments(collectionID int64) ([]store.Document, error) {
	return s.store.ListDocuments(collectionID)
}

// AddDocument parses, chunks, embeds, and stores a document in the
// background. It returns immediately; progress arrives via events.
func (s *LocalDocsService) AddDocument(collectionID int64, path string) error {
	s.mu.Lock()
	if s.indexing {
		s.mu.Unlock()
		return errors.New("another document is being indexed")
	}
	embedder := s.embedder
	if embedder == nil {
		s.mu.Unlock()
		return errors.New("no embedding model loaded")
	}
	s.indexing = true
	s.mu.Unlock()

	go func() {
		defer func() {
			s.mu.Lock()
			s.indexing = false
			s.mu.Unlock()
		}()
		if err := s.indexDocument(collectionID, path, embedder); err != nil {
			s.events.Emit("index-error", err.Error())
			return
		}
		s.events.Emit("index-done", fmt.Sprint(collectionID))
	}()
	return nil
}

func (s *LocalDocsService) indexDocument(collectionID int64, path string, embedder *inference.Model) error {
	text, err := docparse.Parse(path)
	if err != nil {
		return fmt.Errorf("parse %s: %w", filepath.Base(path), err)
	}
	chunks := rag.Chunk(text, 2000, 200)
	if len(chunks) == 0 {
		return fmt.Errorf("no text extracted from %s", filepath.Base(path))
	}

	doc, err := s.store.AddDocument(collectionID, filepath.Base(path), path)
	if err != nil {
		return err
	}

	embeddings := make([][]float32, len(chunks))
	for i, chunk := range chunks {
		vec, err := embedder.Embed(chunk)
		if err != nil {
			return fmt.Errorf("embed chunk %d: %w", i, err)
		}
		embeddings[i] = vec
		s.events.Emit("index-progress", IndexProgress{
			CollectionID: collectionID,
			Document:     doc.Name,
			Current:      i + 1,
			Total:        len(chunks),
		})
	}
	return s.store.AddChunks(doc.ID, chunks, embeddings)
}

// IsIndexing reports whether a document is being indexed.
func (s *LocalDocsService) IsIndexing() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.indexing
}

// Retrieve embeds the query and returns the top-k most similar chunks
// with their source document names.
func (s *LocalDocsService) Retrieve(collectionID int64, query string, topK int) ([]rag.Source, error) {
	s.mu.Lock()
	embedder := s.embedder
	s.mu.Unlock()
	if embedder == nil {
		return nil, errors.New("no embedding model loaded")
	}
	if topK <= 0 {
		topK = 3
	}

	qvec, err := embedder.Embed(query)
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}

	chunks, docNames, err := s.store.ListChunksWithDocs(collectionID)
	if err != nil {
		return nil, err
	}
	if len(chunks) == 0 {
		return nil, errors.New("collection has no indexed documents")
	}

	type scored struct {
		source rag.Source
		score  float64
	}
	scoredChunks := make([]scored, len(chunks))
	for i, c := range chunks {
		scoredChunks[i] = scored{
			source: rag.Source{DocumentName: docNames[i], Content: c.Content},
			score:  rag.Cosine(qvec, c.Embedding),
		}
	}
	sort.Slice(scoredChunks, func(i, j int) bool { return scoredChunks[i].score > scoredChunks[j].score })

	if topK > len(scoredChunks) {
		topK = len(scoredChunks)
	}
	out := make([]rag.Source, topK)
	for i := 0; i < topK; i++ {
		out[i] = scoredChunks[i].source
		out[i].Score = scoredChunks[i].score
	}
	return out, nil
}

// Close releases the embedding model.
func (s *LocalDocsService) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.embedder != nil {
		s.embedder.Close()
		s.embedder = nil
	}
}
