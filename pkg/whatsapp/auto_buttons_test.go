package whatsapp_test

import (
	"strings"
	"testing"

	"github.com/shridarpatil/whatomate/pkg/whatsapp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func flowToken(t *testing.T, component map[string]any) string {
	t.Helper()
	params := component["parameters"].([]map[string]any)
	require.Len(t, params, 1)
	return params[0]["action"].(map[string]any)["flow_token"].(string)
}

func TestAutoButtonComponents_UsesGivenFlowTokenPerButton(t *testing.T) {
	buttons := []any{
		map[string]any{"type": "FLOW", "text": "Rate delivery"},
		map[string]any{"type": "QUICK_REPLY", "text": "Report a problem"},
		map[string]any{"type": "flow", "text": "Book a delivery"},
	}

	components := whatsapp.AutoButtonComponents(buttons, map[string]string{"0": "rate-token", "2": "book-token"})

	require.Len(t, components, 2)
	assert.Equal(t, "0", components[0]["index"])
	assert.Equal(t, "rate-token", flowToken(t, components[0]))
	assert.Equal(t, "2", components[1]["index"])
	assert.Equal(t, "book-token", flowToken(t, components[1]))
}

func TestAutoButtonComponents_GeneratesTokenWhenNoneGiven(t *testing.T) {
	buttons := []any{map[string]any{"type": "FLOW", "text": "Rate delivery"}}

	for _, tokens := range []map[string]string{nil, {"1": "other-button"}, {"0": ""}} {
		components := whatsapp.AutoButtonComponents(buttons, tokens)

		require.Len(t, components, 1)
		assert.True(t, strings.HasPrefix(flowToken(t, components[0]), "flow_"))
	}
}
