package integration

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestArchiveWorkflow(t *testing.T) {
	h := newHarness(t)

	plan := h.CreatePlan(PlanOptions{
		Name:        "test-archive-plan",
		Source:      h.dataset.Root,
		Bucket:      "integration-test-bucket",
		Region:      "gra",
		Encryption:  true,
		KMSProvider: "vault",
		KMSEndpoint: "http://127.0.0.1:8200",
	})

	require.Equal(t, "test-archive-plan", plan.Name)
	require.NotEmpty(t, plan.ID)
	require.Len(t, plan.SourceDirs, 1)
	require.Equal(t, h.dataset.Root, plan.SourceDirs[0])

	dryRun := h.Sync(plan.ID, SyncOptions{DryRun: true})
	require.True(t, dryRun.DryRun)
	require.Equal(t, h.dataset.TotalFiles(), len(dryRun.PlannedFiles))
	require.Zero(t, dryRun.UploadedFiles)
	require.Zero(t, dryRun.UploadedBytes)

	planned := make(map[string]DryRunFile, len(dryRun.PlannedFiles))
	for _, file := range dryRun.PlannedFiles {
		planned[file.Source] = file
	}

	for _, file := range h.dataset.Files {
		absPath := filepath.Join(h.dataset.Root, file.RelPath)
		entry, ok := planned[absPath]
		require.Truef(t, ok, "expected %s in dry-run plan", absPath)
		require.Equalf(t, file.Size, entry.SizeBytes, "size mismatch for %s", absPath)
	}

	result := h.Sync(plan.ID, SyncOptions{})
	require.False(t, result.DryRun)
	require.Equal(t, h.dataset.TotalFiles(), result.UploadedFiles)
	require.Equal(t, h.dataset.TotalBytes(), result.UploadedBytes)
	require.Empty(t, result.FailedFiles)
	require.NotEmpty(t, result.ManifestPath)
	require.False(t, result.ResumeRequired)

	manifest := h.ReadManifest(result.ManifestPath)
	require.Equal(t, result.SessionID, manifest.SessionID)
	require.Len(t, manifest.Entries, h.dataset.TotalFiles())

	manifestEntries := make(map[string]ManifestEntry, len(manifest.Entries))
	for _, entry := range manifest.Entries {
		manifestEntries[entry.SourcePath] = entry
		require.NotEmpty(t, entry.DestinationKey)
		require.NotZero(t, entry.SizeBytes)
		require.NotEmpty(t, entry.ETag)
	}

	for _, file := range h.dataset.Files {
		absPath := filepath.Join(h.dataset.Root, file.RelPath)
		entry, ok := manifestEntries[absPath]
		require.Truef(t, ok, "expected manifest entry for %s", absPath)
		require.Equalf(t, file.Size, entry.SizeBytes, "manifest size mismatch for %s", absPath)
	}

	session := h.ReadSession(result.SessionID)
	require.Equal(t, "completed", session.Status)
	require.Equal(t, result.UploadedFiles, session.UploadedFiles)
	require.Equal(t, result.UploadedBytes, session.UploadedBytes)
}
