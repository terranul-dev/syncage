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

func TestOVHListObjectsContract(t *testing.T) {
	respXML := `<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult>
  <Name>test-container</Name>
  <Prefix>logs/</Prefix>
  <IsTruncated>false</IsTruncated>
  <Contents>
    <Key>logs/file-1.txt</Key>
    <LastModified>2025-10-01T12:30:45Z</LastModified>
    <ETag>"abcd1234"</ETag>
    <Size>128</Size>
    <StorageClass>STANDARD</StorageClass>
  </Contents>
  <Contents>
    <Key>logs/file-2.txt</Key>
    <LastModified>2025-10-01T13:30:45Z</LastModified>
    <ETag>"efgh5678"</ETag>
    <Size>256</Size>
    <StorageClass>COLD_ARCHIVE</StorageClass>
  </Contents>
</ListBucketResult>`

	var received bool
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = true

		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "/test-container", r.URL.Path)
		require.Equal(t, "logs/", r.URL.Query().Get("prefix"))

		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(respXML))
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

	out, err := client.ListObjects(context.Background(), ovhclient.ListObjectsInput{
		Container: "test-container",
		Prefix:    "logs/",
	})
	require.NoError(t, err)
	require.True(t, received, "expected request to reach mock server")

	require.Len(t, out.Objects, 2)

	item1 := out.Objects[0]
	assert.Equal(t, "logs/file-1.txt", item1.Key)
	assert.EqualValues(t, 128, item1.Size)
	lm1 := time.Date(2025, 10, 1, 12, 30, 45, 0, time.UTC)
	assert.Equal(t, lm1, item1.LastModified)
	assert.Equal(t, "abcd1234", item1.ETag)
	assert.Equal(t, "STANDARD", item1.StorageClass)

	item2 := out.Objects[1]
	assert.Equal(t, "logs/file-2.txt", item2.Key)
	assert.EqualValues(t, 256, item2.Size)
	lm2 := time.Date(2025, 10, 1, 13, 30, 45, 0, time.UTC)
	assert.Equal(t, lm2, item2.LastModified)
	assert.Equal(t, "efgh5678", item2.ETag)
	assert.Equal(t, "COLD_ARCHIVE", item2.StorageClass)
}
