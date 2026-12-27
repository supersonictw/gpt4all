package inference

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// TestChatTemplate verifies the model's built-in chat template formats a
// conversation into a prompt ending with the assistant turn start.
func TestChatTemplate(t *testing.T) {
	modelPath := os.Getenv("GPT4ALL_WAILS_TEST_MODEL")
	if modelPath == "" {
		t.Skip("set GPT4ALL_WAILS_TEST_MODEL to a GGUF model path")
	}

	m, err := LoadModel(modelPath, 2048, 512)
	if err != nil {
		t.Fatalf("LoadModel: %v", err)
	}
	defer m.Close()

	prompt, err := m.ApplyChatTemplate([]ChatMessage{
		{Role: "user", Content: "Hello"},
	}, true)
	if err != nil {
		t.Fatalf("ApplyChatTemplate: %v", err)
	}
	t.Logf("templated prompt: %q", prompt)
	if prompt == "" {
		t.Fatal("empty templated prompt")
	}
	if prompt == "Hello" {
		t.Fatal("template had no effect; expected role markers around the message")
	}
}

// TestComplete is the Phase 0 acceptance gate: load a GGUF model and generate
// tokens through the cgo bridge. Set GPT4ALL_WAILS_TEST_MODEL to a GGUF path.
func TestComplete(t *testing.T) {
	modelPath := os.Getenv("GPT4ALL_WAILS_TEST_MODEL")
	if modelPath == "" {
		t.Skip("set GPT4ALL_WAILS_TEST_MODEL to a GGUF model path")
	}

	m, err := LoadModel(modelPath, 2048, 512)
	if err != nil {
		t.Fatalf("LoadModel: %v", err)
	}
	defer m.Close()

	params := DefaultSamplerParams()
	params.MaxTokens = 64

	var sb strings.Builder
	err = m.Complete("Question: What is the capital of France?\nAnswer:", params, func(piece string) {
		sb.WriteString(piece)
		fmt.Print(piece)
	})
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	fmt.Println()

	out := strings.TrimSpace(sb.String())
	t.Logf("generated %d chars: %q", len(out), out)
	if len(out) == 0 {
		t.Fatal("no tokens generated")
	}
}
