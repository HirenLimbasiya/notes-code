package gateway

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Streamed tool calls arrive in pieces: a start (id and name) and then
// fragments of the JSON input. OpenAI keys the pieces by tool_calls[].index,
// Anthropic by the content block index (input_json_delta.partial_json).
// Both map onto Start and Append; nothing is handed on until Done.
type toolCallBuilder struct {
	calls map[int]*partialCall
}

type partialCall struct {
	id, name string
	args     strings.Builder
}

func newToolCallBuilder() *toolCallBuilder {
	return &toolCallBuilder{calls: map[int]*partialCall{}}
}

func (b *toolCallBuilder) Start(index int, id, name string) {
	b.calls[index] = &partialCall{id: id, name: name}
}

func (b *toolCallBuilder) Append(index int, fragment string) error {
	c, ok := b.calls[index]
	if !ok {
		return fmt.Errorf("input fragment for tool call %d before its start", index)
	}
	c.args.WriteString(fragment)
	return nil
}

// Done returns the finished calls in index order, and fails if any input
// isn't valid JSON, e.g. because the response hit max tokens mid-call.
func (b *toolCallBuilder) Done() ([]ToolCall, error) {
	indexes := make([]int, 0, len(b.calls))
	for i := range b.calls {
		indexes = append(indexes, i)
	}
	sort.Ints(indexes)

	out := make([]ToolCall, 0, len(indexes))
	for _, i := range indexes {
		c := b.calls[i]
		args := c.args.String()
		if args == "" {
			args = "{}"
		}
		if !json.Valid([]byte(args)) {
			return nil, fmt.Errorf("tool %q: incomplete or invalid JSON input", c.name)
		}
		out = append(out, ToolCall{ID: c.id, Name: c.name, Input: json.RawMessage(args)})
	}
	return out, nil
}
