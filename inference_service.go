package main

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/supersonictw/gpt4all-wails/inference"
)

// InferenceService exposes local GGUF inference to the frontend.
// Tokens are streamed to the frontend via Wails events:
//   - "inference-token" (string): one text piece per event
//   - "inference-done"  (string): generation finished
//   - "inference-error" (string): error message
type InferenceService struct {
	app *application.App

	mu        sync.Mutex
	engine    *inference.Model
	modelPath string
}

// LoadModel loads a GGUF model from the given path, replacing any loaded model.
func (s *InferenceService) LoadModel(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	engine, err := inference.LoadModel(path, 2048, 512)
	if err != nil {
		return err
	}
	if s.engine != nil {
		s.engine.Close()
	}
	s.engine = engine
	s.modelPath = path
	return nil
}

// ModelPath returns the path of the currently loaded model, if any.
func (s *InferenceService) ModelPath() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.modelPath
}

// Generate starts a streaming completion for prompt. It returns immediately;
// tokens arrive via the "inference-token" event.
func (s *InferenceService) Generate(prompt string, maxTokens int) {
	s.mu.Lock()
	engine := s.engine
	s.mu.Unlock()

	if engine == nil {
		s.app.Event.Emit("inference-error", "no model loaded")
		return
	}

	go func() {
		params := inference.DefaultSamplerParams()
		params.MaxTokens = int32(maxTokens)
		err := engine.Complete(prompt, params, func(piece string) {
			s.app.Event.Emit("inference-token", piece)
		})
		if err != nil {
			s.app.Event.Emit("inference-error", err.Error())
			return
		}
		s.app.Event.Emit("inference-done", "")
	}()
}
