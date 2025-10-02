package contract

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yourusername/syncage/internal/ovhclient"
)

func TestOVHInitiateMultipartUploadContract(t *testing.T) {
	var receivedQuery string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/archive-container/big-object.bin", r.URL.Path)
		receivedQuery = r.URL.RawQuery

		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<InitiateMultipartUploadResult>
  <Bucket>archive-container</Bucket>
  <Key>big-object.bin</Key>
  <UploadId>UPLOAD123</UploadId>
</InitiateMultipartUploadResult>`))
	}))
	t.Cleanup(ts.Close)

	client, err := ovhclient.NewClient(ovhclient.Config{
		Endpoint:   ts.URL,
		Region:     "gra",
		AccessKey:  "AKIAEXAMPLE",
		SecretKey:  "secret",
		HTTPClient: ts.Client(),
	})
	require.NoError(t, err)

	out, err := client.InitiateMultipartUpload(context.Background(), ovhclient.InitiateMultipartUploadInput{
		Container: "archive-container",
		Key:       "big-object.bin",
		Metadata:  map[string]string{"x-amz-meta-mtime": "2025-10-01T11:00:00Z"},
	})
	require.NoError(t, err)

	assert.Equal(t, "uploads=", receivedQuery)
	assert.Equal(t, "UPLOAD123", out.UploadID)
	assert.Equal(t, "archive-container", out.Bucket)
	assert.Equal(t, "big-object.bin", out.Key)
}
