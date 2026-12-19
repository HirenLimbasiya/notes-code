package gateway

import "time"

// Each provider counts cached input differently, so each codec normalizes
// its usage block into Usage, where Input is uncached input only.

type anthropicUsage struct {
	InputTokens              int64 `json:"input_tokens"` // already excludes cache reads and writes
	CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
	OutputTokens             int64 `json:"output_tokens"`
}

func (u anthropicUsage) normalize() Usage {
	return Usage{
		Input:      u.InputTokens,
		CacheRead:  u.CacheReadInputTokens,
		CacheWrite: u.CacheCreationInputTokens,
		Output:     u.OutputTokens,
	}
}

type openAIUsage struct {
	PromptTokens        int64 `json:"prompt_tokens"` // includes cached tokens
	CompletionTokens    int64 `json:"completion_tokens"`
	PromptTokensDetails struct {
		CachedTokens int64 `json:"cached_tokens"`
	} `json:"prompt_tokens_details"`
}

func (u openAIUsage) normalize() Usage {
	cached := u.PromptTokensDetails.CachedTokens
	return Usage{Input: u.PromptTokens - cached, CacheRead: cached, Output: u.CompletionTokens}
}

type geminiUsage struct {
	PromptTokenCount        int64 `json:"promptTokenCount"` // includes cached content
	CachedContentTokenCount int64 `json:"cachedContentTokenCount"`
	CandidatesTokenCount    int64 `json:"candidatesTokenCount"`
	ThoughtsTokenCount      int64 `json:"thoughtsTokenCount"` // reported separately
}

func (u geminiUsage) normalize() Usage {
	return Usage{
		Input:     u.PromptTokenCount - u.CachedContentTokenCount,
		CacheRead: u.CachedContentTokenCount,
		Output:    u.CandidatesTokenCount + u.ThoughtsTokenCount,
	}
}

// Price is per million tokens, in micro-dollars, from a prices table keyed
// by provider and model. A price change is a row update, not a deploy.
type Price struct {
	Input, CacheRead, CacheWrite, Output int64
}

// CostMicros keeps money in integers: float cents drift when you sum
// millions of rows.
func CostMicros(u Usage, p Price) int64 {
	return (u.Input*p.Input + u.CacheRead*p.CacheRead + u.CacheWrite*p.CacheWrite + u.Output*p.Output) / 1_000_000
}

// One row per call, written after the response, whatever the outcome.
type UsageRow struct {
	TenantID   string
	UserID     string
	Feature    string // "builder", "agents", ...
	Provider   string // the target that actually answered
	Model      string
	Usage      Usage
	CostMicros int64
	At         time.Time
}
