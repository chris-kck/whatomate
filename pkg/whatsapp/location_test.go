package whatsapp_test

import (
	"context"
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

func TestClient_SendLocationMessage(t *testing.T) {
	t.Parallel()

	var capturedBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&capturedBody)
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"messages": []map[string]string{{"id": "wamid.location"}},
		})
	}))
	defer server.Close()

	client := whatsapp.NewWithTimeout(testutil.NopLogger(), 5*time.Second)
	client.HTTPClient = &http.Client{Transport: &testServerTransport{serverURL: server.URL}}
	account := &whatsapp.Account{PhoneID: "123456789", BusinessID: "987654321", APIVersion: "v21.0", AccessToken: "test-token"}
	rcpt := whatsapp.Recipient{Phone: "263771234567"}

	id, err := client.SendLocationMessage(context.Background(), account, rcpt, -17.7837, 31.0534, "4.2 km away, about 12 min", "Borrowdale Rd, Harare")
	require.NoError(t, err)
	assert.Equal(t, "wamid.location", id)
	assert.Equal(t, "location", capturedBody["type"])
	location := capturedBody["location"].(map[string]any)
	assert.Equal(t, "-17.7837", location["latitude"])
	assert.Equal(t, "31.0534", location["longitude"])
	assert.Equal(t, "4.2 km away, about 12 min", location["name"])
	assert.Equal(t, "Borrowdale Rd, Harare", location["address"])

	// Name and address are optional: they are left out, not sent empty.
	_, err = client.SendLocationMessage(context.Background(), account, rcpt, -17.7837, 31.0534, "", "")
	require.NoError(t, err)
	location = capturedBody["location"].(map[string]any)
	_, hasName := location["name"]
	_, hasAddress := location["address"]
	assert.False(t, hasName)
	assert.False(t, hasAddress)

	// A point that is not on the globe is refused before any request.
	_, err = client.SendLocationMessage(context.Background(), account, rcpt, 91, 0, "", "")
	require.Error(t, err)
}
