// Package tools implements a minimal tool-calling loop for local models:
// tool registry, call parsing, execution, and a completion loop driver.
package tools

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/supersonictw/gpt4all-wails/inference"
)

// Tool is a callable capability exposed to the model.
type Tool struct {
	Name        string
	Description string
	Handler     func(args map[string]any) (string, error)
}

// Registry holds the available tools.
type Registry struct {
	tools map[string]Tool
	order []string
}

// NewRegistry creates an empty registry.
func NewRegistry() *Registry {
	return &Registry{tools: map[string]Tool{}}
}

// DefaultRegistry returns a registry with the built-in tools:
// get_current_time and word_count.
func DefaultRegistry() *Registry {
	r := NewRegistry()
	r.Register(Tool{
		Name:        "get_current_time",
		Description: "Get the current date and time in RFC3339 format. Takes no arguments.",
		Handler: func(args map[string]any) (string, error) {
			return time.Now().Format(time.RFC3339), nil
		},
	})
	r.Register(Tool{
		Name:        "word_count",
		Description: "Count the words in a text. Argument: text (string).",
		Handler: func(args map[string]any) (string, error) {
			text, _ := args["text"].(string)
			if strings.TrimSpace(text) == "" {
				return "0", nil
			}
			return fmt.Sprint(len(strings.Fields(text))), nil
		},
	})
	return r
}

// Register adds a tool to the registry.
func (r *Registry) Register(t Tool) {
	if _, exists := r.tools[t.Name]; !exists {
		r.order = append(r.order, t.Name)
	}
	r.tools[t.Name] = t
}

// PromptFragment returns the system-prompt text describing the available
// tools and the expected call format.
func (r *Registry) PromptFragment() string {
	var sb strings.Builder
	sb.WriteString(`You have access to the following tools. To use a tool, output a single JSON object wrapped in <tool_call> tags, ` +
		`with fields "name" and "arguments". After the tool result is provided, continue answering.` + "\n\nTools:\n")
	for _, name := range r.order {
		t := r.tools[name]
		fmt.Fprintf(&sb, "- %s: %s\n", t.Name, t.Description)
	}
	sb.WriteString("\nExample: <tool_call>{\"name\": \"get_current_time\", \"arguments\": {}}</tool_call>")
	return sb.String()
}

var callPattern = regexp.MustCompile(`(?s)<tool_call>\s*(\{.*?\})\s*</tool_call>`)

// Call is a parsed tool invocation.
type Call struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

// ParseCall extracts the first tool call from model output.
func ParseCall(text string) (Call, bool) {
	m := callPattern.FindStringSubmatch(text)
	if m == nil {
		return Call{}, false
	}
	var c Call
	if err := json.Unmarshal([]byte(m[1]), &c); err != nil {
		return Call{}, false
	}
	if c.Name == "" {
		return Call{}, false
	}
	if c.Arguments == nil {
		c.Arguments = map[string]any{}
	}
	return c, true
}

// Execute runs the named tool with the given arguments.
func (r *Registry) Execute(name string, args map[string]any) (string, error) {
	t, ok := r.tools[name]
	if !ok {
		return "", fmt.Errorf("unknown tool: %s", name)
	}
	return t.Handler(args)
}

// Completer is the inference capability the loop needs.
// *inference.Model satisfies this interface.
type Completer interface {
	Complete(prompt string, params inference.SamplerParams, onToken func(piece string)) error
	ApplyChatTemplate(msgs []inference.ChatMessage, addAssistant bool) (string, error)
}

// RunLoop drives a tool-calling conversation: the model answers, a tool
// call is parsed and executed, the result is fed back, and the loop
// repeats until the model produces a final answer or maxIterations is
// reached. The final answer is returned (and streamed via onToken).
func RunLoop(c Completer, registry *Registry, question string, maxIterations int, onToken func(piece string)) (string, error) {
	if maxIterations <= 0 {
		maxIterations = 4
	}
	msgs := []inference.ChatMessage{
		{Role: "system", Content: registry.PromptFragment()},
		{Role: "user", Content: question},
	}

	for i := 0; i < maxIterations; i++ {
		prompt, err := c.ApplyChatTemplate(msgs, true)
		if err != nil {
			return "", fmt.Errorf("apply template: %w", err)
		}
		params := inference.DefaultSamplerParams()
		params.MaxTokens = 256
		var sb strings.Builder
		err = c.Complete(prompt, params, func(piece string) {
			sb.WriteString(piece)
		})
		if err != nil {
			return "", err
		}
		output := sb.String()

		call, ok := ParseCall(output)
		if !ok {
			// Final answer.
			answer := strings.TrimSpace(output)
			if onToken != nil && answer != "" {
				onToken(answer)
			}
			return answer, nil
		}

		result, err := registry.Execute(call.Name, call.Arguments)
		if err != nil {
			result = "error: " + err.Error()
		}
		msgs = append(msgs,
			inference.ChatMessage{Role: "assistant", Content: output},
			inference.ChatMessage{Role: "user", Content: fmt.Sprintf("Tool result for %s: %s", call.Name, result)},
		)
	}
	return "", errors.New("tool loop exceeded max iterations")
}
