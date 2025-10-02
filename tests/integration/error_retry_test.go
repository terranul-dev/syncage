package integration

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestErrorHandlingWithRetryBackoff(t *testing.T) {
	h := newHarness(t)

	plan := h.CreatePlan(PlanOptions{
		Name:   "retry-plan",
		Source: h.dataset.Root,
		Bucket: "integration-test-retry",
		Region: "gra",
	})

	result := h.Sync(plan.ID, SyncOptions{Profile: "inject-network-errors"})
	require.Equal(t, h.dataset.TotalFiles(), result.UploadedFiles)
	require.Equal(t, h.dataset.TotalBytes(), result.UploadedBytes)
	require.Zero(t, result.FailedFiles)
	require.Greater(t, result.RetryStats.TotalRetries, 0)
	require.GreaterOrEqual(t, result.RetryStats.TransientErrors, 1)
	require.Equal(t, 0, result.RetryStats.PermanentErrors)
}
