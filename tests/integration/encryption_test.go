package integration

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEncryptionWithExternalKMS(t *testing.T) {
	h := newHarness(t)

	plan := h.CreatePlan(PlanOptions{
		Name:        "encrypted-archive",
		Source:      h.dataset.Root,
		Bucket:      "integration-test-encrypted",
		Region:      "gra",
		Encryption:  true,
		KMSProvider: "vault",
		KMSEndpoint: "http://127.0.0.1:8200",
	})

	result := h.Sync(plan.ID, SyncOptions{Profile: "encryption-success"})
	require.False(t, result.DryRun)
	require.Equal(t, h.dataset.TotalFiles(), result.UploadedFiles)
	require.Equal(t, h.dataset.TotalBytes(), result.UploadedBytes)
	require.Zero(t, result.FailedFiles)
	require.NotEmpty(t, result.ManifestPath)

	manifest := h.ReadManifest(result.ManifestPath)
	require.Len(t, manifest.Entries, h.dataset.TotalFiles())

	for _, entry := range manifest.Entries {
		require.NotNilf(t, entry.Encryption, "expected encryption metadata for %s", entry.SourcePath)
		require.Equal(t, "AES-256-GCM", entry.Encryption.Algorithm)
		require.NotEmpty(t, entry.Encryption.KeyID)
	}
}
