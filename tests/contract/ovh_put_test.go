package contract

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yourusername/syncage/internal/ovhclient"
)

func TestOVHPutObjectContract(t *testing.T) {
	var capturedHeaders http.Header
	var capturedBody []byte

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		require.Equal(t, "/archive-container/object.txt", r.URL.Path)

		capturedHeaders = r.Header.Clone()
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		capturedBody = body

		w.Header().Set("ETag", "\"etag-value\"")
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(ts.Close)

	cfg := ovhclient.Config{
		Endpoint:   ts.URL,
		Region:     "gra",
		AccessKey:  "AKIAEXAMPLE",
		SecretKey:  "secret",
		HTTPClient: ts.Client(),
	}

	client, err := ovhclient.NewClient(cfg)
	require.NoError(t, err)

	input := ovhclient.PutObjectInput{
		Container:    "archive-container",
		Key:          "object.txt",
		Body:         bytes.NewBufferString("hello world"),
		Size:         int64(len("hello world")),
		Metadata:     map[string]string{"x-amz-meta-mtime": "2025-10-01T10:00:00Z"},
		StorageClass: "STANDARD",
	}

	output, err := client.PutObject(context.Background(), input)
	require.NoError(t, err)

	require.NotNil(t, capturedHeaders)
	assert.Equal(t, "2025-10-01T10:00:00Z", capturedHeaders.Get("x-amz-meta-mtime"))
	assert.Equal(t, "STANDARD", capturedHeaders.Get("x-amz-storage-class"))
	assert.Equal(t, []byte("hello world"), capturedBody)
	assert.Equal(t, "etag-value", output.ETag)
}
