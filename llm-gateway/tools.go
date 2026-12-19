package gateway

import (
	"encoding/json"
	"fmt"
)

// ---- OpenAI Chat Completions: tool_calls, arguments as a JSON *string* ----

type openAIToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func fromOpenAI(calls []openAIToolCall) ([]ToolCall, error) {
	out := make([]ToolCall, 0, len(calls))
	for _, c := range calls {
		args := c.Function.Arguments
		if args == "" {
			args = "{}"
		}
		if !json.Valid([]byte(args)) {
			return nil, fmt.Errorf("openai: tool %q: arguments are not valid JSON", c.Function.Name)
		}
		out = append(out, ToolCall{ID: c.ID, Name: c.Function.Name, Input: json.RawMessage(args)})
	}
	return out, nil
}

// Each result is its own message with role "tool". There is no error flag,
// so an error goes in the content.
func toOpenAIResult(r ToolResult) map[string]any {
	content := r.Output
	if r.IsError {
		content = "error: " + r.Output
	}
	return map[string]any{"role": "tool", "tool_call_id": r.CallID, "content": content}
}

// ---- Anthropic Messages: tool_use content blocks, input as an object ----

type anthropicBlock struct {
	Type  string          `json:"type"`
	Text  string          `json:"text,omitempty"`
	ID    string          `json:"id,omitempty"`
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`
}

func fromAnthropic(blocks []anthropicBlock) []ToolCall {
	var out []ToolCall
	for _, b := range blocks {
		if b.Type == "tool_use" {
			out = append(out, ToolCall{ID: b.ID, Name: b.Name, Input: b.Input})
		}
	}
	return out
}

// Results are tool_result blocks, and all results for one turn go back
// together in a single user message.
func toAnthropicResults(results []ToolResult) map[string]any {
	blocks := make([]map[string]any, 0, len(results))
	for _, r := range results {
		blocks = append(blocks, map[string]any{
			"type": "tool_result", "tool_use_id": r.CallID, "content": r.Output, "is_error": r.IsError,
		})
	}
	return map[string]any{"role": "user", "content": blocks}
}

// ---- Gemini generateContent: functionCall parts, id is optional ----

type geminiFunctionCall struct {
	ID   string          `json:"id,omitempty"`
	Name string          `json:"name"`
	Args json.RawMessage `json:"args,omitempty"`
}

type geminiPart struct {
	Text         string              `json:"text,omitempty"`
	FunctionCall *geminiFunctionCall `json:"functionCall,omitempty"`
}

const generatedPrefix = "gw_" // IDs we made up, never sent back to Gemini

func fromGemini(parts []geminiPart, newID func() string) []ToolCall {
	var out []ToolCall
	for _, p := range parts {
		fc := p.FunctionCall
		if fc == nil {
			continue
		}
		id := fc.ID
		if id == "" {
			id = generatedPrefix + newID() // callers still need something to match results on
		}
		args := fc.Args
		if len(args) == 0 {
			args = json.RawMessage("{}")
		}
		out = append(out, ToolCall{ID: id, Name: fc.Name, Input: args})
	}
	return out
}

// A functionResponse needs the function name; the response is an object.
func toGeminiResult(r ToolResult) map[string]any {
	response := map[string]any{"output": r.Output}
	if r.IsError {
		response = map[string]any{"error": r.Output}
	}
	fr := map[string]any{"name": r.Name, "response": response}
	if len(r.CallID) < len(generatedPrefix) || r.CallID[:len(generatedPrefix)] != generatedPrefix {
		fr["id"] = r.CallID
	}
	return map[string]any{"functionResponse": fr}
}
