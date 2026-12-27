package inference

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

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
