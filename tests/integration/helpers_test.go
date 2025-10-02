package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type commandOutput struct {
	Stdout string
	Stderr string
	Err    error
}

type sampleFile struct {
	RelPath string
	Size    int64
}

type sampleDataset struct {
	Root  string
	Files []sampleFile
}

func (d sampleDataset) TotalFiles() int {
	return len(d.Files)
}

func (d sampleDataset) TotalBytes() int64 {
	var total int64
	for _, f := range d.Files {
		total += f.Size
	}
	return total
}

func (d sampleDataset) File(rel string) sampleFile {
	for _, f := range d.Files {
		if f.RelPath == rel {
			return f
		}
	}
	return sampleFile{}
}

type SyncageHarness struct {
	t          *testing.T
	bin        string
	buildLog   string
	envSlice   []string
	envMap     map[string]string
	configHome string
	stateHome  string
	cacheHome  string
	dataset    sampleDataset
}

func newHarness(t *testing.T) *SyncageHarness {
	t.Helper()

	bin, buildLog, err := buildSyncageBinary(t)
	require.NoError(t, err, "go build ./cmd/syncage failed:\n%s", buildLog)

	root := t.TempDir()
	configHome := filepath.Join(root, "config")
	stateHome := filepath.Join(root, "state")
	cacheHome := filepath.Join(root, "cache")
	datasetRoot := filepath.Join(root, "data")

	for _, dir := range []string{configHome, stateHome, cacheHome, datasetRoot} {
		require.NoError(t, os.MkdirAll(dir, 0o755))
	}

	envOverrides := map[string]string{
		"XDG_CONFIG_HOME":           configHome,
		"XDG_STATE_HOME":            stateHome,
		"XDG_CACHE_HOME":            cacheHome,
		"SYNCAGE_LOG_FORMAT":        "json",
		"SYNCAGE_NO_COLOR":          "1",
		"SYNCAGE_TEST_MODE":         "1",
		"SYNCAGE_TEST_ENDPOINT":     "http://127.0.0.1:0",
		"SYNCAGE_TEST_KMS_ENDPOINT": "http://127.0.0.1:0",
	}
	envSlice := mergeEnv(os.Environ(), envOverrides)
	dataset := createSampleDataset(t, datasetRoot)

	return &SyncageHarness{
		t:          t,
		bin:        bin,
		buildLog:   buildLog,
		envSlice:   envSlice,
		envMap:     envOverrides,
		configHome: configHome,
		stateHome:  stateHome,
		cacheHome:  cacheHome,
		dataset:    dataset,
	}
}

func (h *SyncageHarness) run(args ...string) commandOutput {
	h.t.Helper()

	cmd := exec.Command(h.bin, args...)
	cmd.Env = h.envSlice
	cmd.Dir = h.dataset.Root

	stdout, err := cmd.StdoutPipe()
	require.NoError(h.t, err)
	stderr, err := cmd.StderrPipe()
	require.NoError(h.t, err)

	require.NoError(h.t, cmd.Start())
	outBytes, _ := io.ReadAll(stdout)
	errBytes, _ := io.ReadAll(stderr)
	execErr := cmd.Wait()

	return commandOutput{
		Stdout: string(outBytes),
		Stderr: string(errBytes),
		Err:    execErr,
	}
}

func (h *SyncageHarness) mergeEnv(extra map[string]string) []string {
	h.t.Helper()

	merged := make(map[string]string, len(h.envMap))
	for k, v := range h.envMap {
		merged[k] = v
	}
	for k, v := range extra {
		merged[k] = v
	}

	return mergeEnv(os.Environ(), merged)
}

type PlanOptions struct {
	Name                string
	Source              string
	Bucket              string
	Region              string
	Encryption          bool
	KMSProvider         string
	KMSEndpoint         string
	IncludePatterns     []string
	ExcludePatterns     []string
	ChunkThresholdBytes int64
	ChunkSizeBytes      int64
	MaxConcurrent       int
}

type PlanSummary struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Status      string   `json:"status"`
	SourceDirs  []string `json:"source_dirs"`
	Destination struct {
		Bucket string `json:"bucket"`
		Region string `json:"region"`
	} `json:"destination"`
}

func (h *SyncageHarness) CreatePlan(opts PlanOptions) PlanSummary {
	h.t.Helper()

	args := []string{"plan", "create",
		"--name", opts.Name,
		"--source", opts.Source,
		"--destination-bucket", opts.Bucket,
		"--destination-region", opts.Region,
		"--format", "json",
		"--non-interactive",
	}

	if opts.Encryption {
		args = append(args, "--encryption-enabled")
	}
	if opts.KMSProvider != "" {
		args = append(args, "--kms-provider", opts.KMSProvider)
	}
	if opts.KMSEndpoint != "" {
		args = append(args, "--kms-endpoint", opts.KMSEndpoint)
	}
	for _, pattern := range opts.IncludePatterns {
		args = append(args, "--include", pattern)
	}
	for _, pattern := range opts.ExcludePatterns {
		args = append(args, "--exclude", pattern)
	}
	if opts.ChunkThresholdBytes > 0 {
		args = append(args, fmt.Sprintf("--chunk-threshold=%d", opts.ChunkThresholdBytes))
	}
	if opts.ChunkSizeBytes > 0 {
		args = append(args, fmt.Sprintf("--chunk-size=%d", opts.ChunkSizeBytes))
	}
	if opts.MaxConcurrent > 0 {
		args = append(args, fmt.Sprintf("--max-concurrent=%d", opts.MaxConcurrent))
	}

	out := h.run(args...)
	require.NoError(h.t, out.Err, "plan create failed:\nstdout: %s\nstderr: %s\nbuild: %s", out.Stdout, out.Stderr, h.buildLog)

	var summary PlanSummary
	require.NoError(h.t, json.Unmarshal([]byte(out.Stdout), &summary))
	require.NotEmpty(h.t, summary.ID)

	return summary
}

type DryRunFile struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	SizeBytes   int64  `json:"size_bytes"`
	ChunkCount  int    `json:"chunk_count"`
}

type RetryStats struct {
	TotalRetries    int `json:"total_retries"`
	TransientErrors int `json:"transient_errors"`
	PermanentErrors int `json:"permanent_errors"`
}

type SyncResult struct {
	SessionID      string       `json:"session_id"`
	UploadedFiles  int          `json:"uploaded_files"`
	UploadedBytes  int64        `json:"uploaded_bytes"`
	FailedFiles    int          `json:"failed_files"`
	SkippedFiles   int          `json:"skipped_files"`
	DryRun         bool         `json:"dry_run"`
	ResumeRequired bool         `json:"resume_required"`
	ManifestPath   string       `json:"manifest_path"`
	PlannedFiles   []DryRunFile `json:"planned_files"`
	RetryStats     RetryStats   `json:"retry_stats"`
}

type SyncOptions struct {
	DryRun    bool
	Profile   string
	Resume    bool
	SessionID string
	ExtraEnv  map[string]string
}

func (h *SyncageHarness) Sync(planID string, opts SyncOptions) SyncResult {
	h.t.Helper()

	args := []string{"sync", planID, "--format", "json"}
	if opts.DryRun {
		args = append(args, "--dry-run")
	}
	if opts.Profile != "" {
		args = append(args, "--test-profile", opts.Profile)
	}

	env := h.envSlice
	if opts.ExtraEnv != nil {
		env = mergeEnv(os.Environ(), mergeMaps(h.envMap, opts.ExtraEnv))
	}

	out := h.runWithEnv(env, args...)
	require.NoError(h.t, out.Err, "sync failed:\nstdout: %s\nstderr: %s\nbuild: %s", out.Stdout, out.Stderr, h.buildLog)

	var result SyncResult
	require.NoError(h.t, json.Unmarshal([]byte(out.Stdout), &result))
	require.NotEmpty(h.t, result.SessionID)

	return result
}

func (h *SyncageHarness) Resume(sessionID string, opts SyncOptions) SyncResult {
	h.t.Helper()

	args := []string{"resume", sessionID, "--format", "json"}
	if opts.Profile != "" {
		args = append(args, "--test-profile", opts.Profile)
	}

	env := h.envSlice
	if opts.ExtraEnv != nil {
		env = mergeEnv(os.Environ(), mergeMaps(h.envMap, opts.ExtraEnv))
	}

	out := h.runWithEnv(env, args...)
	require.NoError(h.t, out.Err, "resume failed:\nstdout: %s\nstderr: %s\nbuild: %s", out.Stdout, out.Stderr, h.buildLog)

	var result SyncResult
	require.NoError(h.t, json.Unmarshal([]byte(out.Stdout), &result))
	require.Equal(h.t, sessionID, result.SessionID)

	return result
}

type MigrationResult struct {
	MigrationID     string   `json:"migration_id"`
	Operation       string   `json:"operation"`
	MigratedObjects int      `json:"migrated_objects"`
	FailedObjects   []string `json:"failed_objects"`
}

type ColdTierOptions struct {
	Operation string
	Profile   string
}

func (h *SyncageHarness) ColdTier(planID string, opts ColdTierOptions) MigrationResult {
	h.t.Helper()

	args := []string{"coldtier", opts.Operation, planID, "--format", "json"}
	if opts.Profile != "" {
		args = append(args, "--test-profile", opts.Profile)
	}

	out := h.run(args...)
	require.NoError(h.t, out.Err, "coldtier %s failed:\nstdout: %s\nstderr: %s\nbuild: %s", opts.Operation, out.Stdout, out.Stderr, h.buildLog)

	var result MigrationResult
	require.NoError(h.t, json.Unmarshal([]byte(out.Stdout), &result))
	require.Equal(h.t, opts.Operation, result.Operation)

	return result
}

func (h *SyncageHarness) runWithEnv(env []string, args ...string) commandOutput {
	h.t.Helper()

	cmd := exec.Command(h.bin, args...)
	cmd.Env = env
	cmd.Dir = h.dataset.Root

	stdout, err := cmd.StdoutPipe()
	require.NoError(h.t, err)
	stderr, err := cmd.StderrPipe()
	require.NoError(h.t, err)

	require.NoError(h.t, cmd.Start())
	outBytes, _ := io.ReadAll(stdout)
	errBytes, _ := io.ReadAll(stderr)
	execErr := cmd.Wait()

	return commandOutput{
		Stdout: string(outBytes),
		Stderr: string(errBytes),
		Err:    execErr,
	}
}

type Manifest struct {
	SessionID string          `json:"session_id"`
	Entries   []ManifestEntry `json:"entries"`
}

type EncryptionMetadata struct {
	Algorithm string `json:"algorithm"`
	KeyID     string `json:"key_id"`
}

type ManifestEntry struct {
	SourcePath     string              `json:"source_path"`
	DestinationKey string              `json:"destination_key"`
	SizeBytes      int64               `json:"size_bytes"`
	ETag           string              `json:"etag"`
	Encryption     *EncryptionMetadata `json:"encryption,omitempty"`
}

func (h *SyncageHarness) ReadManifest(path string) Manifest {
	h.t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(h.t, err, "manifest not found at %s", path)

	var manifest Manifest
	require.NoError(h.t, json.Unmarshal(data, &manifest))
	return manifest
}

type SessionState struct {
	SessionID     string `json:"id"`
	Status        string `json:"status"`
	UploadedFiles int    `json:"uploaded_files"`
	UploadedBytes int64  `json:"uploaded_bytes"`
}

func (h *SyncageHarness) ReadSession(sessionID string) SessionState {
	h.t.Helper()

	path := filepath.Join(h.stateHome, "syncage", "sessions", fmt.Sprintf("%s.json", sessionID))
	data, err := os.ReadFile(path)
	require.NoError(h.t, err, "session state missing at %s", path)

	var state SessionState
	require.NoError(h.t, json.Unmarshal(data, &state))
	return state
}

func buildSyncageBinary(t *testing.T) (string, string, error) {
	t.Helper()

	tempDir := t.TempDir()
	binPath := filepath.Join(tempDir, "syncage")

	cmd := exec.Command("go", "build", "-o", binPath, "./cmd/syncage")
	cmd.Dir = findProjectRoot(t)
	cmd.Env = os.Environ()
	cmd.Stderr = &bytes.Buffer{}
	cmd.Stdout = &bytes.Buffer{}

	err := cmd.Run()

	var stdout string
	if buf, ok := cmd.Stdout.(*bytes.Buffer); ok {
		stdout = buf.String()
	}
	var stderr string
	if buf, ok := cmd.Stderr.(*bytes.Buffer); ok {
		stderr = buf.String()
	}

	return binPath, strings.TrimSpace(stdout + "\n" + stderr), err
}

func findProjectRoot(t *testing.T) string {
	t.Helper()

	wd, err := os.Getwd()
	require.NoError(t, err)

	for {
		if _, statErr := os.Stat(filepath.Join(wd, "go.mod")); statErr == nil {
			return wd
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			t.Fatalf("could not locate repository root from %s", wd)
		}
		wd = parent
	}
}

func mergeEnv(base []string, overrides map[string]string) []string {
	envMap := make(map[string]string, len(base)+len(overrides))
	for _, kv := range base {
		parts := strings.SplitN(kv, "=", 2)
		key := parts[0]
		value := ""
		if len(parts) == 2 {
			value = parts[1]
		}
		envMap[key] = value
	}
	for k, v := range overrides {
		envMap[k] = v
	}

	keys := make([]string, 0, len(envMap))
	for k := range envMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	result := make([]string, 0, len(keys))
	for _, k := range keys {
		result = append(result, fmt.Sprintf("%s=%s", k, envMap[k]))
	}

	return result
}

func mergeMaps(base, extras map[string]string) map[string]string {
	merged := make(map[string]string, len(base)+len(extras))
	for k, v := range base {
		merged[k] = v
	}
	for k, v := range extras {
		merged[k] = v
	}
	return merged
}

func createSampleDataset(t *testing.T, root string) sampleDataset {
	t.Helper()

	require.NoError(t, os.MkdirAll(filepath.Join(root, "subdir"), 0o755))

	files := []sampleFile{
		writeFileOfSize(t, root, "large-file-1.bin", 1_500_000),
		writeFileOfSize(t, root, "large-file-2.bin", 2_000_000),
		writeFileOfSize(t, root, "small-file.txt", 14),
		writeFileOfSize(t, root, filepath.Join("subdir", "nested-file.txt"), 32),
	}

	return sampleDataset{Root: root, Files: files}
}

func writeFileOfSize(t *testing.T, root, rel string, size int64) sampleFile {
	t.Helper()

	path := filepath.Join(root, rel)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))

	f, err := os.Create(path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = f.Close() })

	chunk := bytes.Repeat([]byte("syncage"), 512)
	var written int64
	for written < size {
		remaining := size - written
		if int64(len(chunk)) > remaining {
			chunk = chunk[:remaining]
		}
		n, err := f.Write(chunk)
		require.NoError(t, err)
		written += int64(n)
	}

	require.NoError(t, f.Sync())
	require.NoError(t, f.Close())

	return sampleFile{RelPath: rel, Size: size}
}

func waitForFile(t *testing.T, path string, timeout time.Duration) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("file %s not created within %s", path, timeout)
}
