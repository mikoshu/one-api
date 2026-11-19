package model

import (
	"encoding/json"
	"testing"
)

func TestUsageGetCachedTokens(t *testing.T) {
	tests := []struct {
		name     string
		rawJSON  string
		expected int
	}{
		{
			name:     "OpenAI prompt_tokens_details.cached_tokens",
			rawJSON:  `{"prompt_tokens": 17250, "completion_tokens": 37, "total_tokens": 17287, "prompt_tokens_details": {"cached_tokens": 16000}}`,
			expected: 16000,
		},
		{
			name:     "OpenAI input_tokens_details.cached_tokens",
			rawJSON:  `{"prompt_tokens": 5000, "completion_tokens": 100, "total_tokens": 5100, "input_tokens_details": {"cached_tokens": 4096}}`,
			expected: 4096,
		},
		{
			name:     "DeepSeek prompt_cache_hit_tokens",
			rawJSON:  `{"prompt_tokens": 10000, "completion_tokens": 200, "total_tokens": 10200, "prompt_cache_hit_tokens": 8500}`,
			expected: 8500,
		},
		{
			name:     "Direct cached_tokens field",
			rawJSON:  `{"prompt_tokens": 2000, "completion_tokens": 50, "total_tokens": 2050, "cached_tokens": 1500}`,
			expected: 1500,
		},
		{
			name:     "Anthropic cache_read_input_tokens",
			rawJSON:  `{"prompt_tokens": 3000, "completion_tokens": 80, "total_tokens": 3080, "cache_read_input_tokens": 2400}`,
			expected: 2400,
		},
		{
			name:     "No cached tokens",
			rawJSON:  `{"prompt_tokens": 1000, "completion_tokens": 50, "total_tokens": 1050}`,
			expected: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var u Usage
			if err := json.Unmarshal([]byte(tc.rawJSON), &u); err != nil {
				t.Fatalf("failed to unmarshal: %v", err)
			}
			if got := u.GetCachedTokens(); got != tc.expected {
				t.Errorf("GetCachedTokens() = %d, want %d", got, tc.expected)
			}
		})
	}
}
