package contract

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yourusername/syncage/internal/ovhclient"
)

func TestOVHColdTierContract(t *testing.T) {
	var capturedCopySource string
	var capturedStorageClass string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		require.Equal(t, "/archive-container/object.txt", r.URL.Path)
		require.Equal(t, "storage-class=COLD_ARCHIVE", r.URL.RawQuery)

		_, err := io.ReadAll(r.Body)
		require.NoError(t, err)

		capturedCopySource = r.Header.Get("x-amz-copy-source")
		capturedStorageClass = r.Header.Get("x-amz-storage-class")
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

	_, err = client.ChangeStorageClass(context.Background(), ovhclient.ChangeStorageClassInput{
		Container:       "archive-container",
		Key:             "object.txt",
		SourceContainer: "archive-container",
		StorageClass:    "COLD_ARCHIVE",
		Mode:            ovhclient.ColdTierMove,
	})
	require.NoError(t, err)

	assert.Equal(t, "/archive-container/object.txt", capturedCopySource)
	assert.Equal(t, "COLD_ARCHIVE", capturedStorageClass)
}
