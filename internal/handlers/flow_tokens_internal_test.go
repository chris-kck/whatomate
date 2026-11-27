package handlers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestResolveFlowTokens_FillsContactID(t *testing.T) {
	got := resolveFlowTokens(map[string]string{
		"0": "agent_{contact_id}_1700000000000000000",
		"1": "fixed-token",
	}, "0b7a8a52-4c1e-4f4e-9a55-2f1d3c7e9b10")

	assert.Equal(t, map[string]string{
		"0": "agent_0b7a8a52-4c1e-4f4e-9a55-2f1d3c7e9b10_1700000000000000000",
		"1": "fixed-token",
	}, got)
}

func TestResolveFlowTokens_NilWhenEmpty(t *testing.T) {
	assert.Nil(t, resolveFlowTokens(nil, "contact"))
	assert.Nil(t, resolveFlowTokens(map[string]string{}, "contact"))
}
