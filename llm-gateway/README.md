# llm-gateway

Go code from the note [An LLM Gateway in Go: Tool Calls, Fallbacks and Per-Tenant Costs](https://www.hirenlimbasiya.com/notes/llm-gateway/?utm_source=github&utm_medium=repo). Standard library only.

The code compiles, but it hasn't been run against any provider.

- `gateway.go`: the shared types, the `Codec` interface and the generic `Chat` call
- `tools.go`: tool-call conversion for OpenAI, Anthropic and Gemini
- `stream.go`: the builder for streamed tool calls
- `fallback.go`: retries and the fallback chain
- `cost.go`: token-count normalization and cost
- `budget.go`: reserving and settling per-tenant and per-user budgets

The note leaves out the package line, so each file here starts with `package gateway`. The note also leaves out the provider encoders, so there are no `Codec` implementations here.

## How to build

Requires Go 1.27. `go.sum` isn't committed, so run `go mod tidy` first:

```
go mod tidy && go build ./...
```
