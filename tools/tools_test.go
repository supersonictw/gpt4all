package tools

import (
	"strings"
	"testing"

	"github.com/supersonictw/gpt4all-wails/inference"
)

func TestParseCall(t *testing.T) {
	call, ok := ParseCall(`Let me check. <tool_call>{"name": "get_current_time", "arguments": {}}</tool_call>`)
	if !ok {
		t.Fatal("expected to parse tool call")
	}
	if call.Name != "get_current_time" {
		t.Errorf("unexpected name: %s", call.Name)
	}

	if _, ok := ParseCall("just a plain answer"); ok {
		t.Error("plain text should not parse as a tool call")
	}
	if _, ok := ParseCall("<tool_call>not json</tool_call>"); ok {
		t.Error("invalid JSON should not parse")
	}
}

func TestRegistryExecute(t *testing.T) {
	r := DefaultRegistry()
	out, err := r.Execute("word_count", map[string]any{"text": "one two three"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out != "3" {
		t.Errorf("unexpected word count: %s", out)
	}
	if _, err := r.Execute("nonexistent", nil); err == nil {
		t.Error("expected unknown tool error")
	}
	out, err = r.Execute("get_current_time", map[string]any{})
	if err != nil || out == "" {
		t.Errorf("get_current_time failed: %v %q", err, out)
	}
}

// scriptedCompleter returns predefined outputs in sequence and records prompts.
type scriptedCompleter struct {
	outputs  []string
	calls    int
	prompts  []string
	template func(msgs []inference.ChatMessage) string
}

func (s *scriptedCompleter) Complete(prompt string, params inference.SamplerParams, onToken func(piece string)) error {
	s.prompts = append(s.prompts, prompt)
	out := s.outputs[s.calls]
	s.calls++
	if onToken != nil {
		onToken(out)
	}
	return nil
}

func (s *scriptedCompleter) ApplyChatTemplate(msgs []inference.ChatMessage, addAssistant bool) (string, error) {
	var sb strings.Builder
	for _, m := range msgs {
		sb.WriteString(m.Role + ": " + m.Content + "\n")
	}
	return sb.String(), nil
}

func TestRunLoopToolCall(t *testing.T) {
	c := &scriptedCompleter{outputs: []string{
		`<tool_call>{"name": "word_count", "arguments": {"text": "one two three"}}</tool_call>`,
		"The text has 3 words.",
	}}
	r := DefaultRegistry()

	var streamed string
	answer, err := RunLoop(c, r, "how many words in 'one two three'?", 4, func(piece string) {
		streamed += piece
	})
	if err != nil {
		t.Fatalf("RunLoop: %v", err)
	}
	if answer != "The text has 3 words." {
		t.Errorf("unexpected answer: %q", answer)
	}
	if streamed != answer {
		t.Errorf("streamed %q != answer %q", streamed, answer)
	}
	if c.calls != 2 {
		t.Errorf("expected 2 completion calls, got %d", c.calls)
	}
	// The second prompt must contain the tool result.
	if !strings.Contains(c.prompts[1], "Tool result for word_count: 3") {
		t.Errorf("tool result not fed back:\n%s", c.prompts[1])
	}
	// The system prompt must describe the tools.
	if !strings.Contains(c.prompts[0], "word_count") {
		t.Error("system prompt missing tool descriptions")
	}
}

func TestRunLoopDirectAnswer(t *testing.T) {
	c := &scriptedCompleter{outputs: []string{"42"}}
	answer, err := RunLoop(c, DefaultRegistry(), "meaning of life?", 4, nil)
	if err != nil {
		t.Fatalf("RunLoop: %v", err)
	}
	if answer != "42" {
		t.Errorf("unexpected answer: %q", answer)
	}
	if c.calls != 1 {
		t.Errorf("expected 1 completion call, got %d", c.calls)
	}
}

func TestRunLoopMaxIterations(t *testing.T) {
	c := &scriptedCompleter{outputs: []string{
		`<tool_call>{"name": "get_current_time", "arguments": {}}</tool_call>`,
		`<tool_call>{"name": "get_current_time", "arguments": {}}</tool_call>`,
		`<tool_call>{"name": "get_current_time", "arguments": {}}</tool_call>`,
	}}
	if _, err := RunLoop(c, DefaultRegistry(), "loop forever", 2, nil); err == nil {
		t.Error("expected max iterations error")
	}
}
