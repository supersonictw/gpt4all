// Package inference provides a cgo bridge to llama.cpp for local GGUF inference.
//
// Phase 0 PoC: loads a GGUF model and generates tokens through llama.cpp's
// current extended batch API (llama_batch_ext_* / llama_process).
//
// Low-level cgo wrappers live in cgo.go; this file defines the high-level
// Model API used by the Wails service and the cmd/poc CLI harness.
package inference

import (
	"errors"
	"sync"
)

// SamplerParams controls sampling and generation length.
type SamplerParams struct {
	TopK      int32   // top-k sampling
	TopP      float32 // top-p sampling
	Temp      float32 // temperature
	Seed      uint32  // sampling seed
	MaxTokens int32   // maximum tokens to generate
}

// DefaultSamplerParams returns conservative defaults suitable for a PoC.
func DefaultSamplerParams() SamplerParams {
	return SamplerParams{
		TopK:      40,
		TopP:      0.9,
		Temp:      0.8,
		Seed:      42,
		MaxTokens: 128,
	}
}

// Model is a loaded GGUF model with a generation context.
// It is NOT safe for concurrent use; Complete serializes internally.
type Model struct {
	h         *pocHandle
	mu        sync.Mutex
	closed    bool
	embedding bool
}

// LoadModel loads a GGUF model from path with the given context and batch
// sizes, and initializes the sampler chain with default parameters.
func LoadModel(path string, nCtx, nBatch int32) (*Model, error) {
	h, err := pocLoad(path, nCtx, nBatch)
	if err != nil {
		return nil, err
	}
	if err := pocSetSampler(h, DefaultSamplerParams()); err != nil {
		pocFree(h)
		return nil, err
	}
	return &Model{h: h}, nil
}

// Complete processes prompt and generates up to params.MaxTokens tokens,
// invoking onToken for each text piece as it is produced.
// It blocks until generation finishes; run it in a goroutine for streaming UIs.
func (m *Model) Complete(prompt string, params SamplerParams, onToken func(piece string)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return errors.New("model is closed")
	}
	if params.MaxTokens <= 0 {
		params.MaxTokens = 128
	}

	if err := pocSetSampler(m.h, params); err != nil {
		return err
	}

	tokens, err := pocTokenize(m.h, prompt)
	if err != nil {
		return err
	}
	if err := pocProcessPrompt(m.h, tokens); err != nil {
		return err
	}

	// Prompt tokens occupy positions 0..n-1; generated tokens continue from n.
	pos := int32(len(tokens))
	for i := int32(0); i < params.MaxTokens; i++ {
		id := pocSample(m.h)
		if pocIsEOG(m.h, id) {
			break
		}
		piece, err := pocTokenToPiece(m.h, id)
		if err != nil {
			return err
		}
		if piece != "" {
			onToken(piece)
		}
		if err := pocProcessToken(m.h, id, pos); err != nil {
			return err
		}
		pos++
	}
	return nil
}

// LoadEmbeddingModel loads a GGUF model for embedding generation
// (mean-pooled sentence embeddings via llama.cpp).
func LoadEmbeddingModel(path string, nCtx, nBatch int32) (*Model, error) {
	m, err := LoadModel(path, nCtx, nBatch)
	if err != nil {
		return nil, err
	}
	pocSetEmbeddings(m.h, true)
	m.embedding = true
	return m, nil
}

// Embed returns the mean-pooled embedding vector for text.
// The model must have been loaded with LoadEmbeddingModel.
func (m *Model) Embed(text string) ([]float32, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, errors.New("model is closed")
	}
	if !m.embedding {
		return nil, errors.New("not an embedding model")
	}
	return pocEmbed(m.h, text)
}

// ApplyChatTemplate formats messages with the model's built-in chat template
// (from GGUF metadata). addAssistant appends the assistant turn start tokens.
// Note: llama.cpp supports a pre-defined list of templates, not arbitrary jinja.
func (m *Model) ApplyChatTemplate(msgs []ChatMessage, addAssistant bool) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return "", errors.New("model is closed")
	}
	return pocApplyTemplate(m.h, msgs, addAssistant)
}

// Close releases all llama.cpp resources held by the model.
func (m *Model) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return
	}
	m.closed = true
	pocFree(m.h)
	m.h = nil
}
