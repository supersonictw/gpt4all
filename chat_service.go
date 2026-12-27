package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/supersonictw/gpt4all-wails/inference"
	"github.com/supersonictw/gpt4all-wails/rag"
	"github.com/supersonictw/gpt4all-wails/store"
	"github.com/supersonictw/gpt4all-wails/tools"
)

// eventSink abstracts the Wails event manager so tests can inject a fake.
type eventSink interface {
	Emit(name string, data ...any) bool
}

// retriever abstracts LocalDocsService retrieval for ChatService.
type retriever interface {
	Retrieve(collectionID int64, query string, topK int) ([]rag.Source, error)
}

// RAGSourceInfo is the citation payload emitted with "rag-sources".
type RAGSourceInfo struct {
	Document string  `json:"document"`
	Score    float64 `json:"score"`
}

// maxHistoryMessages bounds the prompt built from chat history.
const maxHistoryMessages = 20

// ChatService exposes chat management and streaming completions to the
// frontend. Tokens stream via Wails events:
//   - "inference-token" (string): one text piece per event
//   - "inference-done"  (string): the chat ID that finished generating
//   - "inference-error" (string): error message
//   - "rag-sources"     (string): JSON array of RAGSourceInfo (RAG only)
type ChatService struct {
	events eventSink
	store  *store.Store
	docs   retriever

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
	return s.send(chatID, content, maxTokens, 0)
}

// SendMessageWithDocs is SendMessage augmented with LocalDocs retrieval:
// the top-k most relevant chunks of the collection are injected into the
// prompt and citations are emitted via "rag-sources".
func (s *ChatService) SendMessageWithDocs(chatID int64, content string, collectionID int64, maxTokens int32) error {
	if collectionID == 0 {
		return errors.New("collectionID must be non-zero")
	}
	return s.send(chatID, content, maxTokens, collectionID)
}

// SendMessageWithTools appends the user message, then runs a tool-calling
// loop in the background (built-in tools: get_current_time, word_count).
// The final answer streams via "inference-token" like SendMessage.
func (s *ChatService) SendMessageWithTools(chatID int64, content string) error {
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
	if _, err := s.store.AddMessage(chatID, "user", content); err != nil {
		s.finishGeneration()
		return err
	}

	go func() {
		answer, err := tools.RunLoop(model, tools.DefaultRegistry(), content, 4, func(piece string) {
			s.events.Emit("inference-token", piece)
		})
		if err != nil {
			s.events.Emit("inference-error", err.Error())
			s.finishGeneration()
			return
		}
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

func (s *ChatService) send(chatID int64, content string, maxTokens int32, collectionID int64) error {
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

	// Retrieve context before persisting, so failures don't save half state.
	var sources []rag.Source
	promptContent := content
	if collectionID != 0 {
		if s.docs == nil {
			s.finishGeneration()
			return errors.New("local docs service not available")
		}
		var err error
		sources, err = s.docs.Retrieve(collectionID, content, 3)
		if err != nil {
			s.finishGeneration()
			return fmt.Errorf("retrieve: %w", err)
		}
		promptContent = rag.BuildContextPrompt(sources, content)
		infos := make([]RAGSourceInfo, len(sources))
		for i, src := range sources {
			infos[i] = RAGSourceInfo{Document: src.DocumentName, Score: src.Score}
		}
		if data, err := json.Marshal(infos); err == nil {
			s.events.Emit("rag-sources", string(data))
		}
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
	// The just-added user message carries the augmented (RAG) prompt.
	if collectionID != 0 && len(msgs) > 0 {
		msgs[len(msgs)-1].Content = promptContent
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
		if len(sources) > 0 {
			answer += sourcesFooter(sources)
		}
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

// sourcesFooter appends a citation list to a persisted assistant message.
func sourcesFooter(sources []rag.Source) string {
	var sb strings.Builder
	sb.WriteString("\n\nSources:")
	for i, src := range sources {
		fmt.Fprintf(&sb, "\n[%d] %s", i+1, src.DocumentName)
	}
	return sb.String()
}

// CompleteChat runs a synchronous completion over the given messages
// (used by the OpenAI-compatible server). It does not persist anything.
func (s *ChatService) CompleteChat(messages []inference.ChatMessage, maxTokens int32) (string, error) {
	s.mu.Lock()
	model := s.model
	generating := s.generating
	s.mu.Unlock()
	if model == nil {
		return "", errors.New("no model loaded")
	}
	if generating {
		return "", errors.New("busy generating")
	}
	if len(messages) == 0 {
		return "", errors.New("messages must not be empty")
	}
	if maxTokens <= 0 {
		maxTokens = 256
	}
	prompt, err := model.ApplyChatTemplate(messages, true)
	if err != nil {
		return "", fmt.Errorf("apply chat template: %w", err)
	}
	params := inference.DefaultSamplerParams()
	params.MaxTokens = maxTokens
	var sb strings.Builder
	if err := model.Complete(prompt, params, func(piece string) { sb.WriteString(piece) }); err != nil {
		return "", err
	}
	return strings.TrimSpace(sb.String()), nil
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
