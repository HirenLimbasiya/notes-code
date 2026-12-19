package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

// The shapes the rest of the platform sees. No provider types leak past here.
type ToolCall struct {
	ID    string
	Name  string
	Input json.RawMessage // always a JSON object
}

type ToolResult struct {
	CallID  string
	Name    string // Gemini matches results by function name, so keep it
	Output  string
	IsError bool
}

type Tool struct {
	Name        string
	Description string
	Schema      json.RawMessage // JSON Schema for the input
}

type Message struct {
	Role        string // "user" or "assistant"
	Text        string
	ToolCalls   []ToolCall   // assistant turns
	ToolResults []ToolResult // user turns
}

type ChatRequest struct {
	Model     string
	System    string
	Messages  []Message
	Tools     []Tool
	MaxTokens int
}

// Usage is normalized: Input counts only uncached input tokens.
type Usage struct {
	Input, CacheRead, CacheWrite, Output int64
}

type ChatResponse struct {
	Text      string
	ToolCalls []ToolCall
	Usage     Usage
}

// A codec turns our types into one provider's JSON and back. It does no I/O,
// so every codec is tested with recorded JSON and no network.
type Codec interface {
	Endpoint(model string) string
	Headers(apiKey string) map[string]string
	EncodeRequest(req ChatRequest) ([]byte, error)
	DecodeResponse(raw []byte) (ChatResponse, error)
}

type Gateway struct {
	codecs         map[string]Codec  // "openai", "anthropic", "gemini"
	keys           map[string]string // API keys live here and nowhere else
	http           *http.Client
	attemptTimeout time.Duration
}

// APIError carries what the fallback logic needs to decide what to do next.
type APIError struct {
	Status     int
	RetryAfter time.Duration
	Body       string
}

func (e *APIError) Error() string { return fmt.Sprintf("provider returned %d: %s", e.Status, e.Body) }

func (g *Gateway) Chat(ctx context.Context, provider string, req ChatRequest) (ChatResponse, error) {
	codec, ok := g.codecs[provider]
	if !ok {
		return ChatResponse{}, fmt.Errorf("unknown provider %q", provider)
	}
	body, err := codec.EncodeRequest(req)
	if err != nil {
		return ChatResponse{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, codec.Endpoint(req.Model), bytes.NewReader(body))
	if err != nil {
		return ChatResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	for k, v := range codec.Headers(g.keys[provider]) {
		httpReq.Header.Set(k, v)
	}
	resp, err := g.http.Do(httpReq)
	if err != nil {
		return ChatResponse{}, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return ChatResponse{}, err
	}
	if resp.StatusCode >= 300 {
		secs, _ := strconv.Atoi(resp.Header.Get("Retry-After"))
		return ChatResponse{}, &APIError{Status: resp.StatusCode, RetryAfter: time.Duration(secs) * time.Second, Body: string(raw)}
	}
	return codec.DecodeResponse(raw)
}
