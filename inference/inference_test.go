package inference

import (
	"fmt"
	"math"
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

// TestEmbed verifies mean-pooled embedding generation.
func TestEmbed(t *testing.T) {
	modelPath := os.Getenv("GPT4ALL_WAILS_TEST_MODEL")
	if modelPath == "" {
		t.Skip("set GPT4ALL_WAILS_TEST_MODEL to a GGUF model path")
	}

	m, err := LoadEmbeddingModel(modelPath, 2048, 512)
	if err != nil {
		t.Fatalf("LoadEmbeddingModel: %v", err)
	}
	defer m.Close()

	a, err := m.Embed("The capital of France is Paris")
	if err != nil {
		t.Fatalf("Embed: %v", err)
	}
	b, err := m.Embed("Paris is the capital of France")
	if err != nil {
		t.Fatalf("Embed: %v", err)
	}
	c, err := m.Embed("Quantum chromodynamics lattice gauge theory")
	if err != nil {
		t.Fatalf("Embed: %v", err)
	}
	if len(a) == 0 || len(a) != len(b) || len(a) != len(c) {
		t.Fatalf("dimension mismatch: %d %d %d", len(a), len(b), len(c))
	}
	t.Logf("embedding dim: %d", len(a))

	simAB := cosineSimilarity(a, b)
	simAC := cosineSimilarity(a, c)
	t.Logf("cos(a,b)=%.4f cos(a,c)=%.4f", simAB, simAC)
	if simAB <= simAC {
		t.Errorf("expected semantically similar pair to score higher: ab=%.4f ac=%.4f", simAB, simAC)
	}
}

func cosineSimilarity(a, b []float32) float64 {
	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}
