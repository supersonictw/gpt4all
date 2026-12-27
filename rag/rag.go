// Package rag implements retrieval-augmented generation helpers:
// text chunking, cosine similarity, and context prompt construction.
package rag

import (
	"fmt"
	"math"
	"strings"
)

// Chunk splits text into overlapping chunks of at most maxChars characters,
// preferring paragraph boundaries. overlap controls how many characters of
// the previous chunk are repeated at the start of the next.
func Chunk(text string, maxChars, overlap int) []string {
	if maxChars <= 0 {
		maxChars = 2000
	}
	if overlap < 0 || overlap >= maxChars {
		overlap = maxChars / 10
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}

	paragraphs := strings.Split(text, "\n\n")
	var chunks []string
	var current strings.Builder

	flush := func() {
		chunk := strings.TrimSpace(current.String())
		if chunk != "" {
			chunks = append(chunks, chunk)
		}
		current.Reset()
	}

	for _, p := range paragraphs {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		// A single paragraph larger than maxChars is hard-split.
		for len(p) > maxChars {
			if current.Len() > 0 {
				flush()
			}
			chunks = append(chunks, strings.TrimSpace(p[:maxChars]))
			p = p[maxChars-overlap:]
		}
		if current.Len()+len(p)+2 > maxChars && current.Len() > 0 {
			flush()
			// Carry over the tail of the previous chunk as overlap.
			if overlap > 0 && len(chunks) > 0 {
				prev := chunks[len(chunks)-1]
				if len(prev) > overlap {
					current.WriteString(prev[len(prev)-overlap:])
					current.WriteString("\n\n")
				}
			}
		}
		if current.Len() > 0 {
			current.WriteString("\n\n")
		}
		current.WriteString(p)
	}
	flush()
	return chunks
}

// Cosine returns the cosine similarity between two equal-length vectors.
func Cosine(a, b []float32) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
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

// Source describes a retrieved chunk with its origin document.
type Source struct {
	DocumentName string
	Content      string
	Score        float64
}

// BuildContextPrompt assembles a RAG user message from retrieved sources
// and the user's question, instructing the model to cite sources.
func BuildContextPrompt(sources []Source, question string) string {
	var sb strings.Builder
	sb.WriteString("Use the following context to answer the question. ")
	sb.WriteString("Cite sources using [n] markers.\n\nContext:\n")
	for i, s := range sources {
		fmt.Fprintf(&sb, "[%d] (source: %s)\n%s\n\n", i+1, s.DocumentName, s.Content)
	}
	fmt.Fprintf(&sb, "Question: %s\nAnswer:", question)
	return sb.String()
}
