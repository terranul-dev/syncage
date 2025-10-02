package integration

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestColdTierMigrationScenarios(t *testing.T) {
	h := newHarness(t)

	plan := h.CreatePlan(PlanOptions{
		Name:   "cold-tier-plan",
		Source: h.dataset.Root,
		Bucket: "integration-test-bucket",
		Region: "gra",
	})

	syncResult := h.Sync(plan.ID, SyncOptions{})
	require.False(t, syncResult.DryRun)
	require.Equal(t, h.dataset.TotalFiles(), syncResult.UploadedFiles)
	require.Equal(t, h.dataset.TotalBytes(), syncResult.UploadedBytes)

	copyResult := h.ColdTier(plan.ID, ColdTierOptions{Operation: "copy"})
	require.Equal(t, "copy", copyResult.Operation)
	require.Equal(t, h.dataset.TotalFiles(), copyResult.MigratedObjects)
	require.Len(t, copyResult.FailedObjects, 0)

	moveResult := h.ColdTier(plan.ID, ColdTierOptions{Operation: "move"})
	require.Equal(t, "move", moveResult.Operation)
	require.Equal(t, h.dataset.TotalFiles(), moveResult.MigratedObjects)
	require.Len(t, moveResult.FailedObjects, 0)
}
