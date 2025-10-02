package integration

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGracefulCancellationAndResume(t *testing.T) {
	h := newHarness(t)

	plan := h.CreatePlan(PlanOptions{
		Name:   "cancellable-plan",
		Source: h.dataset.Root,
		Bucket: "integration-test-cancel",
		Region: "gra",
	})

	cancelled := h.Sync(plan.ID, SyncOptions{Profile: "cancel-with-sigint"})
	require.True(t, cancelled.ResumeRequired)
	require.Greater(t, cancelled.UploadedBytes, int64(0))
	require.Less(t, cancelled.UploadedBytes, h.dataset.TotalBytes())
	require.NotEmpty(t, cancelled.SessionID)

	state := h.ReadSession(cancelled.SessionID)
	require.Equal(t, "paused", state.Status)
	require.Greater(t, state.UploadedBytes, int64(0))

	resumed := h.Resume(cancelled.SessionID, SyncOptions{})
	require.Equal(t, cancelled.SessionID, resumed.SessionID)
	require.False(t, resumed.ResumeRequired)
	require.Equal(t, h.dataset.TotalFiles(), resumed.UploadedFiles)
	require.Equal(t, h.dataset.TotalBytes(), resumed.UploadedBytes)
	require.Zero(t, resumed.FailedFiles)
}
