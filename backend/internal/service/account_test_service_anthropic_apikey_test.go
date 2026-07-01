package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestShouldSetClaudeAccountTestForbiddenError_SkipsRawBodyPassthroughAPIKey(t *testing.T) {
	account := &Account{
		Platform: PlatformAnthropic,
		Type:     AccountTypeAPIKey,
		Extra: map[string]any{
			"anthropic_passthrough":          true,
			"anthropic_raw_body_passthrough": true,
		},
	}

	require.False(t, shouldSetClaudeAccountTestForbiddenError(account))
}

func TestShouldSetClaudeAccountTestForbiddenError_KeepsDefaultForNonRawPassthrough(t *testing.T) {
	require.True(t, shouldSetClaudeAccountTestForbiddenError(nil))
	require.True(t, shouldSetClaudeAccountTestForbiddenError(&Account{
		Platform: PlatformAnthropic,
		Type:     AccountTypeAPIKey,
		Extra:    map[string]any{"anthropic_passthrough": true},
	}))
	require.True(t, shouldSetClaudeAccountTestForbiddenError(&Account{
		Platform: PlatformAnthropic,
		Type:     AccountTypeOAuth,
	}))
}
