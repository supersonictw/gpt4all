package rag

import (
	"strings"
	"testing"
)

func TestChunk(t *testing.T) {
	// Short text stays in one chunk.
	chunks := Chunk("hello world", 2000, 200)
	if len(chunks) != 1 || chunks[0] != "hello world" {
		t.Errorf("unexpected chunks: %v", chunks)
	}

	// Long text splits on paragraph boundaries with overlap.
	var sb strings.Builder
	for i := 0; i < 10; i++ {
		sb.WriteString(strings.Repeat("x", 500))
		sb.WriteString("\n\n")
	}
	chunks = Chunk(sb.String(), 1200, 100)
	if len(chunks) < 2 {
		t.Fatalf("expected multiple chunks, got %d", len(chunks))
	}
	for _, c := range chunks {
		if len(c) > 1400 { // maxChars + overlap slack
			t.Errorf("chunk too large: %d chars", len(c))
		}
	}

	// Empty input yields no chunks.
	if chunks := Chunk("   ", 2000, 200); len(chunks) != 0 {
		t.Errorf("expected no chunks for empty input, got %v", chunks)
	}
}

func TestCosine(t *testing.T) {
	a := []float32{1, 0, 0}
	b := []float32{1, 0, 0}
	c := []float32{0, 1, 0}
	if got := Cosine(a, b); got < 0.999 {
		t.Errorf("identical vectors should score ~1, got %f", got)
	}
	if got := Cosine(a, c); got > 0.001 {
		t.Errorf("orthogonal vectors should score ~0, got %f", got)
	}
	if got := Cosine(a, []float32{1, 2}); got != 0 {
		t.Errorf("mismatched lengths should score 0, got %f", got)
	}
}

func TestBuildContextPrompt(t *testing.T) {
	prompt := BuildContextPrompt([]Source{
		{DocumentName: "doc1.txt", Content: "fact one", Score: 0.9},
		{DocumentName: "doc2.txt", Content: "fact two", Score: 0.8},
	}, "what is fact one?")
	for _, want := range []string{"[1]", "doc1.txt", "fact one", "[2]", "doc2.txt", "Question: what is fact one?"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt missing %q:\n%s", want, prompt)
		}
	}
}
