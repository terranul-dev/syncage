package contract

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yourusername/syncage/internal/encryption"
)

func TestVaultKMSContract(t *testing.T) {
	response := map[string]any{
		"data": map[string]any{
			"ciphertext":  "vault:v1:abcd",
			"key_version": 3,
			"key_id":      "1234",
			"plaintext":   "",
		},
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/v1/transit/datakey/plaintext/archive-key", r.URL.Path)
		require.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))

		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(response))
	}))
	t.Cleanup(ts.Close)

	client, err := encryption.NewVaultClient(encryption.VaultConfig{
		Address:    ts.URL,
		Token:      "test-token",
		MountPath:  "transit",
		Namespace:  "",
		HTTPClient: ts.Client(),
	})
	require.NoError(t, err)

	key, err := client.GenerateDataKey(context.Background(), encryption.GenerateDataKeyInput{
		KeyName: "archive-key",
	})
	require.NoError(t, err)

	assert.Equal(t, "vault:v1:abcd", key.Ciphertext)
	assert.Equal(t, 3, key.Version)
	assert.Equal(t, "1234", key.KeyID)
}
