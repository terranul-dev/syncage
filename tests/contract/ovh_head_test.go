package contract

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yourusername/syncage/internal/ovhclient"
)

func TestOVHHeadObjectContract(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodHead, r.Method)
		require.Equal(t, "/archive-container/object.txt", r.URL.Path)

		w.Header().Set("ETag", "\"etag-value\"")
		w.Header().Set("Content-Length", "512")
		w.Header().Set("Last-Modified", "Wed, 01 Oct 2025 12:00:00 GMT")
		w.Header().Set("x-amz-meta-mtime", "2025-10-01T12:00:00Z")
		w.Header().Set("x-amz-storage-class", "COLD_ARCHIVE")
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

	out, err := client.HeadObject(context.Background(), ovhclient.HeadObjectInput{
		Container: "archive-container",
		Key:       "object.txt",
	})
	require.NoError(t, err)

	assert.Equal(t, "object.txt", out.Key)
	assert.EqualValues(t, 512, out.Size)
	assert.Equal(t, "etag-value", out.ETag)
	expectedTime := time.Date(2025, 10, 1, 12, 0, 0, 0, time.UTC)
	assert.Equal(t, expectedTime, out.LastModified)
	assert.Equal(t, map[string]string{"x-amz-meta-mtime": "2025-10-01T12:00:00Z"}, out.Metadata)
	assert.Equal(t, "COLD_ARCHIVE", out.StorageClass)
}
