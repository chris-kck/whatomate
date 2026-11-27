package handlers

import (
	"testing"

	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEndpointFlowJSON_KeepsAnEndpointFlowAsItIs(t *testing.T) {
	screens := []any{map[string]any{"id": "RATE_FORM", "terminal": true, "layout": map[string]any{}}}
	flow := &models.WhatsAppFlow{JSONVersion: "6.0", FlowJSON: models.JSONB{
		"version":          "7.3",
		"data_api_version": "3.0",
		"routing_model":    map[string]any{"RATE_FORM": []any{}},
		"screens":          screens,
	}}

	got := endpointFlowJSON(flow)

	require.NotNil(t, got)
	assert.Equal(t, "7.3", got.Version)
	assert.Equal(t, "3.0", got.DataAPIVersion)
	assert.Equal(t, map[string]any{"RATE_FORM": []any{}}, got.RoutingModel)
	// Screen IDs stay as written: no sanitizing.
	assert.Equal(t, screens, got.Screens)
}

func TestEndpointFlowJSON_NilForAStaticFlow(t *testing.T) {
	screens := []any{map[string]any{"id": "WELCOME"}}
	assert.Nil(t, endpointFlowJSON(&models.WhatsAppFlow{FlowJSON: models.JSONB{"version": "6.0", "screens": screens}}))
	assert.Nil(t, endpointFlowJSON(&models.WhatsAppFlow{}))
	assert.Nil(t, endpointFlowJSON(&models.WhatsAppFlow{FlowJSON: models.JSONB{"routing_model": map[string]any{}, "screens": []any{}}}))
}
