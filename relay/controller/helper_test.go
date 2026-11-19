package controller

import (
	"testing"

	relaymeta "github.com/songquanpeng/one-api/relay/meta"
)

func TestCalculateTextQuota(t *testing.T) {
	tests := []struct {
		name             string
		promptTokens     int
		cachedTokens     int
		completionTokens int
		ratio            float64
		completionRatio  float64
		want             int64
	}{
		{
			name:             "no cache",
			promptTokens:     12580,
			cachedTokens:     0,
			completionTokens: 104,
			ratio:            1.0,
			completionRatio:  1.0,
			want:             12684,
		},
		{
			name:             "with cache 10 percent",
			promptTokens:     12765,
			cachedTokens:     6016,
			completionTokens: 55,
			ratio:            1.0,
			completionRatio:  1.0,
			// (12765 - 6016) + 6016*0.1 + 55 = 6749 + 601.6 + 55 = 7405.6 -> 7406
			want: 7406,
		},
		{
			name:             "with cache and custom ratios",
			promptTokens:     1000,
			cachedTokens:     500,
			completionTokens: 200,
			ratio:            2.0,
			completionRatio:  3.0,
			// ((500 + 50) + 200*3) * 2 = (550 + 600) * 2 = 2300
			want: 2300,
		},
		{
			name:             "cached exceeds prompt clamped",
			promptTokens:     100,
			cachedTokens:     200,
			completionTokens: 50,
			ratio:            1.0,
			completionRatio:  1.0,
			// (0 + 100*0.1 + 50) * 1 = 60
			want: 60,
		},
		{
			name:             "zero ratio is free",
			promptTokens:     1000,
			cachedTokens:     200,
			completionTokens: 100,
			ratio:            0,
			completionRatio:  2.0,
			want:             0,
		},
		{
			name:             "zero total tokens",
			promptTokens:     0,
			cachedTokens:     0,
			completionTokens: 0,
			ratio:            1.0,
			completionRatio:  1.0,
			want:             0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateTextQuota(tc.promptTokens, tc.cachedTokens, tc.completionTokens, tc.ratio, tc.completionRatio)
			if got != tc.want {
				t.Fatalf("CalculateTextQuota() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestGetEffectiveModelRatio(t *testing.T) {
	custom := 2.5
	m := &relaymeta.Meta{ChannelModelRatio: &custom}
	if got := getEffectiveModelRatio(m, "gpt-4"); got != 2.5 {
		t.Fatalf("expected custom channel ratio 2.5, got %v", got)
	}

	zero := 0.0
	mZero := &relaymeta.Meta{ChannelModelRatio: &zero}
	if got := getEffectiveModelRatio(mZero, "gpt-4"); got != 0 {
		t.Fatalf("expected custom channel ratio 0, got %v", got)
	}
}
