package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/supersonictw/gpt4all-wails/store"
)

const ragTestDoc = `The ZX-9000 flux capacitor requires unobtainium coolant to operate safely.

It was invented in 2087 by Dr. Elena Vasquez at the Lorentz Institute.

Regular capacitors overheat within minutes; the ZX-9000 runs for years.`

// TestLocalDocsRAGEndToEnd is the Phase 3 acceptance gate: index a local
// document, ask a question about it, and verify the answer cites sources.
// Requires GPT4ALL_WAILS_TEST_MODEL (used as both chat and embedding model).
func TestLocalDocsRAGEndToEnd(t *testing.T) {
	modelPath := os.Getenv("GPT4ALL_WAILS_TEST_MODEL")
	if modelPath == "" {
		t.Skip("set GPT4ALL_WAILS_TEST_MODEL to a GGUF model path")
	}

	dir := t.TempDir()
	docPath := filepath.Join(dir, "flux_capacitor.txt")
	if err := os.WriteFile(docPath, []byte(ragTestDoc), 0o644); err != nil {
		t.Fatal(err)
	}

	st, err := store.Open(filepath.Join(dir, "data"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	sink := newFakeSink()
	docsSvc := NewLocalDocsService(sink, st)
	defer docsSvc.Close()
	if err := docsSvc.LoadEmbeddingModel(modelPath); err != nil {
		t.Fatalf("LoadEmbeddingModel: %v", err)
	}

	coll, err := docsSvc.CreateCollection("Engineering docs")
	if err != nil {
		t.Fatalf("CreateCollection: %v", err)
	}
	if err := docsSvc.AddDocument(coll.ID, docPath); err != nil {
		t.Fatalf("AddDocument: %v", err)
	}
	last := sink.waitDone(t)
	if last.name != "index-done" {
		t.Fatalf("expected index-done, got %s (%v)", last.name, last.data)
	}

	// Retrieval must find the right document.
	sources, err := docsSvc.Retrieve(coll.ID, "who invented the flux capacitor?", 3)
	if err != nil {
		t.Fatalf("Retrieve: %v", err)
	}
	if len(sources) == 0 {
		t.Fatal("no sources retrieved")
	}
	t.Logf("top source: %s (score %.3f)", sources[0].DocumentName, sources[0].Score)
	if sources[0].DocumentName != "flux_capacitor.txt" {
		t.Errorf("unexpected top source: %s", sources[0].DocumentName)
	}
	if !strings.Contains(sources[0].Content, "Elena Vasquez") &&
		!strings.Contains(sources[1].Content, "Elena Vasquez") &&
		(len(sources) < 3 || !strings.Contains(sources[2].Content, "Elena Vasquez")) {
		t.Error("retrieved chunks do not contain the answer fact")
	}

	// Full RAG chat round: question answered with citations.
	chatSvc := &ChatService{events: sink, store: st, docs: docsSvc}
	defer chatSvc.Close()
	if err := chatSvc.LoadModel(modelPath); err != nil {
		t.Fatalf("LoadModel: %v", err)
	}
	chat, err := chatSvc.CreateChat("RAG chat")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}

	sink.done = make(chan struct{}, 1) // reset for the chat round
	if err := chatSvc.SendMessageWithDocs(chat.ID, "Who invented the flux capacitor?", coll.ID, 48); err != nil {
		t.Fatalf("SendMessageWithDocs: %v", err)
	}
	last = sink.waitDone(t)
	if last.name != "inference-done" {
		t.Fatalf("expected inference-done, got %s (%v)", last.name, last.data)
	}

	// rag-sources event must cite the document.
	var sawRAGSources bool
	sink.mu.Lock()
	for _, e := range sink.events {
		if e.name == "rag-sources" {
			sawRAGSources = true
			var infos []RAGSourceInfo
			if err := json.Unmarshal([]byte(e.data.(string)), &infos); err != nil {
				t.Errorf("bad rag-sources payload: %v", err)
			} else if len(infos) == 0 || infos[0].Document != "flux_capacitor.txt" {
				t.Errorf("unexpected rag-sources: %+v", infos)
			}
		}
	}
	sink.mu.Unlock()
	if !sawRAGSources {
		t.Error("no rag-sources event emitted")
	}

	// Persisted messages: user question (original) + assistant answer with
	// a Sources footer citing the document.
	msgs, err := chatSvc.GetMessages(chat.ID)
	if err != nil {
		t.Fatalf("GetMessages: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}
	if msgs[0].Content != "Who invented the flux capacitor?" {
		t.Errorf("user message was not persisted verbatim: %q", msgs[0].Content)
	}
	if !strings.Contains(msgs[1].Content, "Sources:") ||
		!strings.Contains(msgs[1].Content, "flux_capacitor.txt") {
		t.Errorf("assistant message missing source citations: %q", msgs[1].Content)
	}
}
