// Command poc is a CLI harness that verifies the cgo inference bridge
// without the GUI: it loads a GGUF model, runs one completion, and prints
// generated tokens to stdout as they are produced.
//
// Usage:
//
//	go run ./cmd/poc -model /path/to/model.gguf -prompt "Hello" -n 64
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/supersonictw/gpt4all-wails/inference"
)

func main() {
	modelPath := flag.String("model", "", "path to a GGUF model file (required)")
	prompt := flag.String("prompt", "Hello, how are you?", "prompt text")
	nCtx := flag.Int("ctx", 2048, "context size")
	nBatch := flag.Int("batch", 512, "batch size")
	maxTokens := flag.Int("n", 64, "max tokens to generate")
	flag.Parse()

	if *modelPath == "" {
		fmt.Fprintln(os.Stderr, "error: -model is required")
		os.Exit(2)
	}

	fmt.Printf("loading model: %s\n", *modelPath)
	start := time.Now()
	m, err := inference.LoadModel(*modelPath, int32(*nCtx), int32(*nBatch))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	defer m.Close()
	fmt.Printf("model loaded in %s\n", time.Since(start).Round(time.Millisecond))

	params := inference.DefaultSamplerParams()
	params.MaxTokens = int32(*maxTokens)

	fmt.Printf("prompt: %q\n", *prompt)
	fmt.Print("output: ")
	start = time.Now()
	n := 0
	err = m.Complete(*prompt, params, func(piece string) {
		fmt.Print(piece)
		n++
	})
	fmt.Println()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	elapsed := time.Since(start)
	fmt.Printf("generated %d tokens in %s (%.1f tok/s)\n", n, elapsed.Round(time.Millisecond), float64(n)/elapsed.Seconds())
}
