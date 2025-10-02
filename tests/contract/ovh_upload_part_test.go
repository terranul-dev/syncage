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

func TestOVHUploadPartContract(t *testing.T) {
	var capturedPartNumber string
	var capturedUploadID string
	var payload []byte

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		require.Equal(t, "/archive-container/big-object.bin", r.URL.Path)

		query := r.URL.Query()
		capturedPartNumber = query.Get("partNumber")
		capturedUploadID = query.Get("uploadId")

		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		payload = body

		w.Header().Set("ETag", "\"part-etag\"")
		w.WriteHeader(http.StatusOK)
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

	out, err := client.UploadPart(context.Background(), ovhclient.UploadPartInput{
		Container:  "archive-container",
		Key:        "big-object.bin",
		UploadID:   "UPLOAD123",
		PartNumber: 1,
		Body:       bytes.NewBufferString("chunk"),
		Size:       int64(len("chunk")),
	})
	require.NoError(t, err)

	assert.Equal(t, "1", capturedPartNumber)
	assert.Equal(t, "UPLOAD123", capturedUploadID)
	assert.Equal(t, []byte("chunk"), payload)
	assert.Equal(t, "part-etag", out.ETag)
}
