package contract

import (
	"context"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yourusername/syncage/internal/ovhclient"
)

type completeMultipartRequest struct {
	XMLName xml.Name                `xml:"CompleteMultipartUpload"`
	Parts   []completeMultipartPart `xml:"Part"`
}

type completeMultipartPart struct {
	PartNumber int    `xml:"PartNumber"`
	ETag       string `xml:"ETag"`
}

func TestOVHCompleteMultipartUploadContract(t *testing.T) {
	var requestBody []byte

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/archive-container/big-object.bin", r.URL.Path)
		require.Equal(t, "UPLOAD123", r.URL.Query().Get("uploadId"))

		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		requestBody = body

		w.Header().Set("ETag", "\"final-etag\"")
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<CompleteMultipartUploadResult>
  <Location>https://example.ovh/test</Location>
  <Bucket>archive-container</Bucket>
  <Key>big-object.bin</Key>
  <ETag>"final-etag"</ETag>
</CompleteMultipartUploadResult>`))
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

	out, err := client.CompleteMultipartUpload(context.Background(), ovhclient.CompleteMultipartUploadInput{
		Container: "archive-container",
		Key:       "big-object.bin",
		UploadID:  "UPLOAD123",
		Parts: []ovhclient.CompletedPart{
			{PartNumber: 1, ETag: "part1"},
			{PartNumber: 2, ETag: "part2"},
		},
	})
	require.NoError(t, err)

	var parsed completeMultipartRequest
	require.NoError(t, xml.Unmarshal(requestBody, &parsed))

	assert.Len(t, parsed.Parts, 2)
	assert.Equal(t, completeMultipartPart{PartNumber: 1, ETag: "part1"}, parsed.Parts[0])
	assert.Equal(t, completeMultipartPart{PartNumber: 2, ETag: "part2"}, parsed.Parts[1])
	assert.Equal(t, "final-etag", out.ETag)
}
