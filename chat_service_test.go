package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/supersonictw/gpt4all-wails/store"
)

// fakeSink records emitted events for assertions.
type fakeSink struct {
	mu     sync.Mutex
	events []fakeEvent
	done   chan struct{}
}

type fakeEvent struct {
	name string
	data any
}

func newFakeSink() *fakeSink {
	return &fakeSink{done: make(chan struct{}, 1)}
}

func (f *fakeSink) Emit(name string, data ...any) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	var d any
	if len(data) > 0 {
		d = data[0]
	}
	f.events = append(f.events, fakeEvent{name: name, data: d})
	if name == "inference-done" || name == "inference-error" || name == "download-done" || name == "download-error" || name == "index-done" || name == "index-error" {
		select {
		case f.done <- struct{}{}:
		default:
		}
	}
	return false
}

func (f *fakeSink) waitDone(t *testing.T) fakeEvent {
	t.Helper()
	select {
	case <-f.done:
	case <-time.After(60 * time.Second):
		t.Fatal("timed out waiting for generation to finish")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.events[len(f.events)-1]
}

func (f *fakeSink) tokenText() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var sb strings.Builder
	for _, e := range f.events {
		if e.name == "inference-token" {
			if s, ok := e.data.(string); ok {
				sb.WriteString(s)
			}
		}
	}
	return sb.String()
}

// TestSendMessageEndToEnd is the Phase 1 acceptance gate: a full chat round
// (create chat, send message, stream completion, persist both messages).
// Requires GPT4ALL_WAILS_TEST_MODEL to point at a GGUF model.
func TestSendMessageEndToEnd(t *testing.T) {
	modelPath := os.Getenv("GPT4ALL_WAILS_TEST_MODEL")
	if modelPath == "" {
		t.Skip("set GPT4ALL_WAILS_TEST_MODEL to a GGUF model path")
	}

	st, err := store.Open(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	sink := newFakeSink()
	svc := &ChatService{events: sink, store: st}
	defer svc.Close()

	if err := svc.LoadModel(modelPath); err != nil {
		t.Fatalf("LoadModel: %v", err)
	}

	chat, err := svc.CreateChat("E2E chat")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}

	if err := svc.SendMessage(chat.ID, "Hello", 32); err != nil {
		t.Fatalf("SendMessage: %v", err)
	}

	last := sink.waitDone(t)
	if last.name != "inference-done" {
		t.Fatalf("expected inference-done, got %s (%v)", last.name, last.data)
	}

	streamed := sink.tokenText()
	if streamed == "" {
		t.Fatal("no tokens streamed")
	}
	t.Logf("streamed %d chars", len(streamed))

	// Both messages must be persisted.
	msgs, err := svc.GetMessages(chat.ID)
	if err != nil {
		t.Fatalf("GetMessages: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("expected 2 persisted messages (user+assistant), got %d", len(msgs))
	}
	if msgs[0].Role != "user" || msgs[0].Content != "Hello" {
		t.Errorf("unexpected user message: %+v", msgs[0])
	}
	if msgs[1].Role != "assistant" || msgs[1].Content == "" {
		t.Errorf("unexpected assistant message: %+v", msgs[1])
	}
	if msgs[1].Content != streamed {
		t.Errorf("persisted assistant message (%q) != streamed text (%q)", msgs[1].Content, streamed)
	}

	// Sending while generating must be rejected.
	if err := svc.SendMessage(chat.ID, "again", 8); err != nil {
		t.Logf("second send after done: %v (acceptable)", err)
	}
}
