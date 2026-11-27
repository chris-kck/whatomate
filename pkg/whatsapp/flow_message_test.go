package whatsapp_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/shridarpatil/whatomate/pkg/whatsapp"
	"github.com/shridarpatil/whatomate/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sentFlowParameters(t *testing.T, flowAction string) map[string]any {
	t.Helper()
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&body)
		_ = json.NewEncoder(w).Encode(map[string]any{"messages": []map[string]string{{"id": "wamid.test"}}})
	}))
	defer server.Close()

	client := whatsapp.NewWithTimeout(testutil.NopLogger(), 5*time.Second)
	client.HTTPClient = &http.Client{Transport: &testServerTransport{serverURL: server.URL}}
	account := &whatsapp.Account{PhoneID: "123", BusinessID: "456", APIVersion: "v21.0", AccessToken: "test-token"}

	_, err := client.SendFlowMessage(testutil.TestContext(t), account, whatsapp.Recipient{Phone: "263771234567"},
		"flow-1", "", "How was your delivery?", "Rate delivery", "token-1", "RATE", flowAction)
	require.NoError(t, err)
	return body["interactive"].(map[string]any)["action"].(map[string]any)["parameters"].(map[string]any)
}

func TestClient_SendFlowMessage_NavigatesByDefault(t *testing.T) {
	t.Parallel()

	params := sentFlowParameters(t, "")

	assert.Equal(t, "navigate", params["flow_action"])
	assert.Equal(t, map[string]any{"screen": "RATE"}, params["flow_action_payload"])
	assert.Equal(t, "token-1", params["flow_token"])
}

func TestClient_SendFlowMessage_DataExchangeSendsNoScreen(t *testing.T) {
	t.Parallel()

	params := sentFlowParameters(t, "data_exchange")

	assert.Equal(t, "data_exchange", params["flow_action"])
	assert.NotContains(t, params, "flow_action_payload")
	assert.Equal(t, "token-1", params["flow_token"])
}
