package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/supersonictw/gpt4all-wails/inference"
)

// ServerService exposes an OpenAI-compatible HTTP API backed by the
// chat model loaded in ChatService:
//   - GET  /v1/models
//   - POST /v1/chat/completions
//   - POST /v1/completions
type ServerService struct {
	chat *ChatService

	mu   sync.Mutex
	srv  *http.Server
	addr string
	ln   net.Listener
}

// NewServerService creates a ServerService backed by the given ChatService.
func NewServerService(chat *ChatService) *ServerService {
	return &ServerService{chat: chat}
}

// chatRequest is the OpenAI chat completions request shape.
type chatRequest struct {
	Model    string `json:"model"`
	Messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
	MaxTokens int `json:"max_tokens"`
}

// completionRequest is the legacy completions request shape.
type completionRequest struct {
	Model     string `json:"model"`
	Prompt    string `json:"prompt"`
	MaxTokens int    `json:"max_tokens"`
}

// Start launches the HTTP server on 127.0.0.1:port. Port 0 selects an
// ephemeral port; the actual address is available via Addr().
func (s *ServerService) Start(port int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.srv != nil {
		return errors.New("server already running")
	}
	if port < 0 || port > 65535 {
		return fmt.Errorf("invalid port: %d", port)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/models", s.handleModels)
	mux.HandleFunc("POST /v1/chat/completions", s.handleChatCompletions)
	mux.HandleFunc("POST /v1/completions", s.handleCompletions)

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	s.ln = ln
	s.addr = ln.Addr().String()
	s.srv = &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}

	go func() {
		_ = s.srv.Serve(ln)
	}()
	return nil
}

// Stop shuts the HTTP server down.
func (s *ServerService) Stop() error {
	s.mu.Lock()
	srv := s.srv
	s.mu.Unlock()
	if srv == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := srv.Shutdown(ctx)
	s.mu.Lock()
	s.srv = nil
	s.ln = nil
	s.addr = ""
	s.mu.Unlock()
	return err
}

// Addr returns the listening address, or "" when stopped.
func (s *ServerService) Addr() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.addr
}

// Status returns "running at <addr>" or "stopped".
func (s *ServerService) Status() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.srv == nil {
		return "stopped"
	}
	return "running at http://" + s.addr
}

func (s *ServerService) handleModels(w http.ResponseWriter, r *http.Request) {
	modelPath := s.chat.ModelPath()
	id := "none"
	if modelPath != "" {
		id = strings.TrimSuffix(filepath.Base(modelPath), ".gguf")
	}
	writeJSON(w, map[string]any{
		"object": "list",
		"data": []map[string]any{
			{"id": id, "object": "model", "owned_by": "gpt4all-wails"},
		},
	})
}

func (s *ServerService) handleChatCompletions(w http.ResponseWriter, r *http.Request) {
	var req chatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	msgs := make([]inference.ChatMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		if m.Role != "user" && m.Role != "assistant" && m.Role != "system" {
			continue
		}
		msgs = append(msgs, inference.ChatMessage{Role: m.Role, Content: m.Content})
	}
	answer, err := s.chat.CompleteChat(msgs, int32(req.MaxTokens))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"id":      "chatcmpl-gpt4all-wails",
		"object":  "chat.completion",
		"created": time.Now().Unix(),
		"model":   req.Model,
		"choices": []map[string]any{
			{
				"index":         0,
				"message":       map[string]any{"role": "assistant", "content": answer},
				"finish_reason": "stop",
			},
		},
	})
}

func (s *ServerService) handleCompletions(w http.ResponseWriter, r *http.Request) {
	var req completionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	if req.Prompt == "" {
		http.Error(w, "prompt must not be empty", http.StatusBadRequest)
		return
	}
	answer, err := s.chat.CompleteChat([]inference.ChatMessage{
		{Role: "user", Content: req.Prompt},
	}, int32(req.MaxTokens))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"id":      "cmpl-gpt4all-wails",
		"object":  "text_completion",
		"created": time.Now().Unix(),
		"model":   req.Model,
		"choices": []map[string]any{
			{"index": 0, "text": answer, "finish_reason": "stop"},
		},
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
