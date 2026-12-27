package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/supersonictw/gpt4all-wails/inference"
	"github.com/supersonictw/gpt4all-wails/store"
)

// eventSink abstracts the Wails event manager so tests can inject a fake.
type eventSink interface {
	Emit(name string, data ...any) bool
}

// maxHistoryMessages bounds the prompt built from chat history.
const maxHistoryMessages = 20

// ChatService exposes chat management and streaming completions to the
// frontend. Tokens stream via Wails events:
//   - "inference-token" (string): one text piece per event
//   - "inference-done"  (string): the chat ID that finished generating
//   - "inference-error" (string): error message
type ChatService struct {
	events eventSink
	store  *store.Store

	mu         sync.Mutex
	model      *inference.Model
	modelPath  string
	generating bool
}

// LoadModel loads a GGUF model, replacing any previously loaded model.
func (s *ChatService) LoadModel(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.generating {
		return errors.New("cannot load model while generating")
	}
	m, err := inference.LoadModel(path, 2048, 512)
	if err != nil {
		return err
	}
	if s.model != nil {
		s.model.Close()
	}
	s.model = m
	s.modelPath = path
	return nil
}

// ModelPath returns the path of the currently loaded model.
func (s *ChatService) ModelPath() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.modelPath
}

// IsGenerating reports whether a completion is in progress.
func (s *ChatService) IsGenerating() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.generating
}

// ListChats returns all chats, most recently updated first.
func (s *ChatService) ListChats() ([]store.Chat, error) {
	return s.store.ListChats()
}

// CreateChat creates a new chat with the given name.
func (s *ChatService) CreateChat(name string) (store.Chat, error) {
	s.mu.Lock()
	modelPath := s.modelPath
	s.mu.Unlock()
	chat, err := s.store.CreateChat(name, modelPath)
	if err != nil {
		return store.Chat{}, err
	}
	return *chat, nil
}

// DeleteChat deletes a chat and its messages.
func (s *ChatService) DeleteChat(id int64) error {
	return s.store.DeleteChat(id)
}

// RenameChat renames a chat.
func (s *ChatService) RenameChat(id int64, name string) error {
	return s.store.RenameChat(id, name)
}

// GetMessages returns a chat's messages in chronological order.
func (s *ChatService) GetMessages(chatID int64) ([]store.Message, error) {
	return s.store.ListMessages(chatID)
}

// SendMessage appends the user message, then streams a completion in the
// background. It returns immediately; tokens arrive via "inference-token"
// and completion via "inference-done" (payload: chat ID as string).
func (s *ChatService) SendMessage(chatID int64, content string, maxTokens int32) error {
	s.mu.Lock()
	if s.generating {
		s.mu.Unlock()
		return errors.New("already generating")
	}
	model := s.model
	if model == nil {
		s.mu.Unlock()
		return errors.New("no model loaded")
	}
	s.generating = true
	s.mu.Unlock()

	if content == "" {
		s.finishGeneration()
		return errors.New("message must not be empty")
	}

	// Persist the user message first so it survives a crash mid-generation.
	if _, err := s.store.AddMessage(chatID, "user", content); err != nil {
		s.finishGeneration()
		return err
	}

	history, err := s.store.ListMessages(chatID)
	if err != nil {
		s.finishGeneration()
		return err
	}
	if len(history) > maxHistoryMessages {
		history = history[len(history)-maxHistoryMessages:]
	}

	msgs := make([]inference.ChatMessage, 0, len(history))
	for _, m := range history {
		if m.Role != "user" && m.Role != "assistant" && m.Role != "system" {
			continue
		}
		msgs = append(msgs, inference.ChatMessage{Role: m.Role, Content: m.Content})
	}

	prompt, err := model.ApplyChatTemplate(msgs, true)
	if err != nil {
		s.finishGeneration()
		return fmt.Errorf("apply chat template: %w", err)
	}

	go func() {
		params := inference.DefaultSamplerParams()
		params.MaxTokens = maxTokens
		var sb strings.Builder
		err := model.Complete(prompt, params, func(piece string) {
			sb.WriteString(piece)
			s.events.Emit("inference-token", piece)
		})
		if err != nil {
			s.events.Emit("inference-error", err.Error())
			s.finishGeneration()
			return
		}
		answer := sb.String()
		if answer != "" {
			if _, err := s.store.AddMessage(chatID, "assistant", answer); err != nil {
				s.events.Emit("inference-error", "save assistant message: "+err.Error())
				s.finishGeneration()
				return
			}
		}
		s.events.Emit("inference-done", strconv.FormatInt(chatID, 10))
		s.finishGeneration()
	}()
	return nil
}

func (s *ChatService) finishGeneration() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.generating = false
}

// Close releases the loaded model. The store is closed by main.
func (s *ChatService) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.model != nil {
		s.model.Close()
		s.model = nil
	}
}
