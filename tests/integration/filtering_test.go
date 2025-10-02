package integration

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSelectiveArchivalWithFilters(t *testing.T) {
	h := newHarness(t)

	plan := h.CreatePlan(PlanOptions{
		Name:            "filtered-archive",
		Source:          h.dataset.Root,
		Bucket:          "integration-test-filtered",
		Region:          "gra",
		IncludePatterns: []string{"*.bin"},
		ExcludePatterns: []string{"subdir/*"},
	})

	dryRun := h.Sync(plan.ID, SyncOptions{DryRun: true})
	require.True(t, dryRun.DryRun)
	require.Equal(t, 2, len(dryRun.PlannedFiles))

	planned := make(map[string]DryRunFile, len(dryRun.PlannedFiles))
	for _, entry := range dryRun.PlannedFiles {
		planned[entry.Source] = entry
	}

	for _, rel := range []string{"large-file-1.bin", "large-file-2.bin"} {
		abs := filepath.Join(h.dataset.Root, rel)
		_, ok := planned[abs]
		require.Truef(t, ok, "expected %s to be included", rel)
	}

	for _, rel := range []string{"small-file.txt", filepath.Join("subdir", "nested-file.txt")} {
		abs := filepath.Join(h.dataset.Root, rel)
		_, ok := planned[abs]
		require.Falsef(t, ok, "did not expect %s to be included", rel)
	}

	result := h.Sync(plan.ID, SyncOptions{})
	require.Equal(t, 2, result.UploadedFiles)
	require.Equal(t, 0, result.FailedFiles)

	manifest := h.ReadManifest(result.ManifestPath)
	require.Len(t, manifest.Entries, 2)

	for _, entry := range manifest.Entries {
		require.Contains(t, []string{
			filepath.Join(h.dataset.Root, "large-file-1.bin"),
			filepath.Join(h.dataset.Root, "large-file-2.bin"),
		}, entry.SourcePath)
	}
}
