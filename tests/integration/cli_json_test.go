package integration

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCLINonInteractiveJSONMode(t *testing.T) {
	h := newHarness(t)

	plan := h.CreatePlan(PlanOptions{
		Name:   "scripted-plan",
		Source: h.dataset.Root,
		Bucket: "integration-test-automation",
		Region: "gra",
	})

	listOut := h.run("plan", "list", "--format", "json")
	require.NoError(t, listOut.Err, "plan list failed: %s", listOut.Stderr)
	require.NotEmpty(t, listOut.Stdout)
	require.Empty(t, listOut.Stderr)

	var plans []PlanSummary
	require.NoError(t, json.Unmarshal([]byte(listOut.Stdout), &plans))
	require.NotEmpty(t, plans)

	syncOut := h.run("sync", plan.ID, "--format", "json")
	require.NoError(t, syncOut.Err, "sync failed: %s", syncOut.Stderr)
	require.NotEmpty(t, syncOut.Stdout)
	require.Empty(t, syncOut.Stderr)

	var syncResult SyncResult
	require.NoError(t, json.Unmarshal([]byte(syncOut.Stdout), &syncResult))
	require.NotEmpty(t, syncResult.SessionID)
	require.NotEmpty(t, syncResult.ManifestPath)
	require.Equal(t, h.dataset.TotalFiles(), syncResult.UploadedFiles)
	require.Equal(t, h.dataset.TotalBytes(), syncResult.UploadedBytes)

	waitForFile(t, syncResult.ManifestPath, 2*time.Second)
	manifest := h.ReadManifest(syncResult.ManifestPath)
	require.Equal(t, syncResult.SessionID, manifest.SessionID)
}
