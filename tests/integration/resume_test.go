package integration

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResumeUploadAfterInterruption(t *testing.T) {
	h := newHarness(t)

	plan := h.CreatePlan(PlanOptions{
		Name:   "resumable-plan",
		Source: h.dataset.Root,
		Bucket: "integration-test-bucket",
		Region: "gra",
	})

	interrupted := h.Sync(plan.ID, SyncOptions{
		Profile: "interrupt-after-60",
	})
	require.True(t, interrupted.ResumeRequired)
	require.NotEmpty(t, interrupted.SessionID)
	require.Greater(t, interrupted.UploadedFiles, 0)
	require.Less(t, interrupted.UploadedFiles, h.dataset.TotalFiles())
	require.Greater(t, interrupted.UploadedBytes, int64(0))
	require.Less(t, interrupted.UploadedBytes, h.dataset.TotalBytes())

	state := h.ReadSession(interrupted.SessionID)
	require.Equal(t, "paused", state.Status)
	require.Greater(t, state.UploadedBytes, int64(0))
	require.Less(t, state.UploadedBytes, h.dataset.TotalBytes())

	resumed := h.Resume(interrupted.SessionID, SyncOptions{})
	require.Equal(t, interrupted.SessionID, resumed.SessionID)
	require.False(t, resumed.ResumeRequired)
	require.Equal(t, h.dataset.TotalFiles(), resumed.UploadedFiles)
	require.Equal(t, h.dataset.TotalBytes(), resumed.UploadedBytes)
	require.Zero(t, resumed.FailedFiles)

	manifest := h.ReadManifest(resumed.ManifestPath)
	require.Len(t, manifest.Entries, h.dataset.TotalFiles())
}
