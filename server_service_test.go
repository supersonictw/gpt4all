package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/supersonictw/gpt4all-wails/store"
)

// TestServerEndToEnd is the Phase 4 acceptance gate: the OpenAI-compatible
// endpoint responds to requests. Requires GPT4ALL_WAILS_TEST_MODEL.
func TestServerEndToEnd(t *testing.T) {
	modelPath := os.Getenv("GPT4ALL_WAILS_TEST_MODEL")
	if modelPath == "" {
		t.Skip("set GPT4ALL_WAILS_TEST_MODEL to a GGUF model path")
	}

	st, err := store.Open(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	chatSvc := &ChatService{events: newFakeSink(), store: st}
	defer chatSvc.Close()
	if err := chatSvc.LoadModel(modelPath); err != nil {
		t.Fatalf("LoadModel: %v", err)
	}

	svc := NewServerService(chatSvc)
	if err := svc.Start(0); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer svc.Stop()

	base := "http://" + svc.Addr()
	if !strings.HasPrefix(svc.Status(), "running at") {
		t.Errorf("unexpected status: %s", svc.Status())
	}

	// GET /v1/models
	resp, err := http.Get(base + "/v1/models")
	if err != nil {
		t.Fatalf("GET /v1/models: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/models status: %d", resp.StatusCode)
	}
	var modelsResp struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&modelsResp); err != nil {
		t.Fatalf("decode models: %v", err)
	}
	if len(modelsResp.Data) != 1 || modelsResp.Data[0].ID == "" || modelsResp.Data[0].ID == "none" {
		t.Errorf("unexpected models response: %+v", modelsResp)
	}

	// POST /v1/chat/completions
	body, _ := json.Marshal(map[string]any{
		"model": "test",
		"messages": []map[string]string{
			{"role": "user", "content": "Say hello in one word."},
		},
		"max_tokens": 24,
	})
	resp2, err := http.Post(base+"/v1/chat/completions", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST /v1/chat/completions: %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp2.Body)
		t.Fatalf("chat completions status: %d (%s)", resp2.StatusCode, b)
	}
	var chatResp struct {
		Choices []struct {
			Message struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp2.Body).Decode(&chatResp); err != nil {
		t.Fatalf("decode chat response: %v", err)
	}
	if len(chatResp.Choices) != 1 || chatResp.Choices[0].Message.Content == "" {
		t.Errorf("empty completion: %+v", chatResp)
	} else {
		t.Logf("completion: %q", chatResp.Choices[0].Message.Content)
	}
	if chatResp.Choices[0].Message.Role != "assistant" {
		t.Errorf("unexpected role: %s", chatResp.Choices[0].Message.Role)
	}

	// POST /v1/completions (legacy)
	body2, _ := json.Marshal(map[string]any{"prompt": "Hi", "max_tokens": 16})
	resp3, err := http.Post(base+"/v1/completions", "application/json", bytes.NewReader(body2))
	if err != nil {
		t.Fatalf("POST /v1/completions: %v", err)
	}
	defer resp3.Body.Close()
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("completions status: %d", resp3.StatusCode)
	}

	// Stop must shut down cleanly.
	if err := svc.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if svc.Status() != "stopped" {
		t.Errorf("expected stopped status, got %s", svc.Status())
	}
	if _, err := http.Get(base + "/v1/models"); err == nil {
		t.Error("server still responding after Stop")
	}
}
