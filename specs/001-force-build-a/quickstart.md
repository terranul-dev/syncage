# Quickstart: OVH Cloud Object Storage Archive CLI

**Feature**: 001-force-build-a  
**Date**: 2025-10-02  
**Purpose**: Integration test scenarios validating user stories from spec

## Prerequisites

### Test Environment Setup
```bash
# 1. Install syncage CLI (after implementation)
go install ./cmd/syncage

# 2. Set up test OVH credentials
export OVH_S3_ACCESS_KEY="test-access-key"
export OVH_S3_SECRET_KEY="test-secret-key"
export OVH_REGION="gra"

# 3. Set up test KMS (Vault example)
export VAULT_ADDR="http://localhost:8200"
export VAULT_TOKEN="test-token"

# 4. Create test data directory
mkdir -p ~/test-archive
dd if=/dev/urandom of=~/test-archive/large-file-1.bin bs=1M count=150  # 150MB file
dd if=/dev/urandom of=~/test-archive/large-file-2.bin bs=1M count=200  # 200MB file
echo "small content" > ~/test-archive/small-file.txt
mkdir -p ~/test-archive/subdir
echo "nested content" > ~/test-archive/subdir/nested-file.txt
```

## Test Scenario 1: Create and Execute Archive Plan

**User Story**: System administrator creates archive plan for large directory

**Steps**:
```bash
# 1. Create new archive plan (interactive TUI)
syncage plan create --interactive
# User enters:
#   Name: "test-archive-plan"
#   Source dir: ~/test-archive
#   OVH region: gra
#   Container: test-syncage-bucket
#   Encryption: enabled
#   KMS provider: vault

# 2. Verify plan created
syncage plan list --format=json
# Expected output:
# [
#   {
#     "id": "<uuid>",
#     "name": "test-archive-plan",
#     "status": "active",
#     "source_dirs": ["~/test-archive"],
#     "destination": {"container_name": "test-syncage-bucket"}
#   }
# ]

# 3. Preview archive (dry-run)
syncage sync <plan-id> --dry-run
# Expected output:
# Scanning directories...
# Found 4 files (350.01 MB total)
# Files to upload:
#   ~/test-archive/large-file-1.bin (150 MB) → 2 chunks
#   ~/test-archive/large-file-2.bin (200 MB) → 2 chunks
#   ~/test-archive/small-file.txt (14 B) → 1 chunk
#   ~/test-archive/subdir/nested-file.txt (15 B) → 1 chunk
# Total: 4 files, 350.01 MB
# --dry-run mode: no upload performed

# 4. Execute actual sync
syncage sync <plan-id>
# Expected behavior:
# - TUI shows progress bars for each file
# - Large files split into 100MB chunks
# - 4 parallel uploads (configurable)
# - Real-time progress updates
# - Completion message with manifest location

# 5. Verify upload via manifest
cat ~/.local/state/syncage/manifests/<session-id>.json
# Expected: JSON with 4 entries, ETags present

# 6. Verify objects in OVH (using OVH CLI or AWS CLI)
aws --endpoint-url https://s3.gra.cloud.ovh.net s3 ls s3://test-syncage-bucket/
# Expected: 4 objects listed with correct sizes
```

**Success Criteria**:
- ✅ Plan created and persisted to `~/.config/syncage/plans/<id>.json`
- ✅ Dry-run shows accurate file counts and sizes without uploading
- ✅ Large files (>100MB) are chunked
- ✅ All files uploaded successfully with ETags verified
- ✅ Manifest generated with correct mappings
- ✅ File timestamps preserved in object metadata

---

## Test Scenario 2: Resumable Upload After Interruption

**User Story**: Upload interrupted at 60% completion, user restarts and resumes

**Steps**:
```bash
# 1. Start large upload
syncage sync <plan-id> &
SYNC_PID=$!

# 2. Monitor progress until ~60% complete
syncage status <session-id>
# Wait until progress shows ~60%

# 3. Simulate interruption (kill process)
kill $SYNC_PID

# 4. Verify session state persisted
cat ~/.local/state/syncage/sessions/<session-id>.json
# Expected: status="paused", uploaded_bytes > 0, completed_chunks list populated

# 5. Resume upload
syncage resume <session-id>
# Expected behavior:
# - Detects already-uploaded chunks
# - Skips completed files
# - Continues from last successful chunk
# - No re-upload of completed data

# 6. Verify completion
syncage status <session-id>
# Expected: status="completed", uploaded_files=4, failed_files=0
```

**Success Criteria**:
- ✅ Session state saved on interruption
- ✅ Resume skips completed chunks (verifiable by comparing transfer time)
- ✅ No data duplication (check manifest ETags match original)
- ✅ All files eventually uploaded successfully

---

## Test Scenario 3: Cold Tier Migration

**User Story**: Files uploaded to standard tier, user moves to Cold Archive

**Steps**:
```bash
# 1. Verify objects in standard tier
syncage plan show <plan-id> --objects
# Expected: Lists objects with storage_class="STANDARD"

# 2. Initiate cold tier migration (copy mode)
syncage coldtier copy <plan-id>
# Expected:
# Migrating 4 objects to COLD_ARCHIVE...
# Progress: [################] 100%
# Migration complete: 4 objects copied, 0 failed

# 3. Verify migration status
syncage coldtier status <migration-id> --format=json
# Expected: {"status": "completed", "migrated_objects": 4, "failed_objects": []}

# 4. Move mode (deletes originals after copy)
syncage coldtier move <plan-id>
# Expected: Objects moved to COLD_ARCHIVE, standard tier objects deleted

# 5. Verify via OVH CLI
aws --endpoint-url https://s3.gra.cloud.ovh.net s3api head-object \
  --bucket test-syncage-bucket --key large-file-1.bin \
  --query 'StorageClass' --output text
# Expected: COLD_ARCHIVE
```

**Success Criteria**:
- ✅ Copy mode duplicates objects to cold tier without deleting originals
- ✅ Move mode deletes standard tier after successful cold copy
- ✅ Migration failures reported with affected object keys
- ✅ Partial failures allow retry of failed objects only

---

## Test Scenario 4: Encryption with External KMS

**User Story**: User archives sensitive data with encryption enabled

**Steps**:
```bash
# 1. Create plan with encryption
syncage plan create \
  --name "encrypted-archive" \
  --source ~/test-archive \
  --destination gra/test-syncage-encrypted \
  --encryption \
  --kms-provider vault \
  --kms-endpoint http://localhost:8200

# 2. Sync with encryption
syncage sync <plan-id> --trace
# Expected trace logs (JSON):
# {"level":"debug","msg":"Fetching encryption key from KMS","kms_provider":"vault"}
# {"level":"debug","msg":"Encrypting file","source":"large-file-1.bin","algorithm":"AES-256-GCM"}
# {"level":"debug","msg":"Uploading encrypted chunk","chunk_index":0}

# 3. Verify encrypted upload
aws --endpoint-url https://s3.gra.cloud.ovh.net s3api head-object \
  --bucket test-syncage-encrypted --key large-file-1.bin \
  --query 'Metadata' --output json
# Expected: metadata includes encryption algorithm and IV, NOT plaintext key

# 4. Download and decrypt (future feature, not in this spec)
# syncage restore <plan-id> --output ~/restored-archive
# diff -r ~/test-archive ~/restored-archive
# Expected: files identical after decryption
```

**Success Criteria**:
- ✅ Encryption keys fetched from KMS on-demand (never logged)
- ✅ Files encrypted before upload (streaming, no temp files)
- ✅ Metadata includes algorithm, IV, key ID (not actual key)
- ✅ Trace logs show encryption steps without exposing keys

---

## Test Scenario 5: Selective Archival with Filters

**User Story**: User archives only specific file patterns

**Steps**:
```bash
# 1. Create filtered plan
syncage plan create \
  --name "filtered-archive" \
  --source ~/test-archive \
  --include "*.bin" \
  --exclude "subdir/*" \
  --destination gra/test-syncage-filtered

# 2. Preview filtered selection
syncage sync <plan-id> --dry-run
# Expected output:
# Found 2 files (350 MB total)
# Files to upload:
#   ~/test-archive/large-file-1.bin (150 MB)
#   ~/test-archive/large-file-2.bin (200 MB)
# Excluded:
#   ~/test-archive/small-file.txt (pattern mismatch)
#   ~/test-archive/subdir/nested-file.txt (excluded by pattern)

# 3. Execute filtered sync
syncage sync <plan-id>

# 4. Verify only .bin files uploaded
syncage plan show <plan-id> --objects
# Expected: Only large-file-1.bin and large-file-2.bin listed
```

**Success Criteria**:
- ✅ Include patterns select matching files
- ✅ Exclude patterns override includes
- ✅ Dry-run shows filtered file list accurately
- ✅ Only matching files uploaded to object storage

---

## Test Scenario 6: Graceful Cancellation

**User Story**: User cancels mid-upload with state preservation

**Steps**:
```bash
# 1. Start upload
syncage sync <plan-id> &
SYNC_PID=$!

# 2. Graceful cancel (SIGINT)
kill -INT $SYNC_PID

# 3. Verify clean shutdown
syncage status <session-id>
# Expected: status="paused", no corruption in session file

# 4. Verify resumable
syncage resume <session-id>
# Expected: Resumes from last checkpoint

# 5. Test hard kill (SIGKILL)
syncage sync <plan-id> &
SYNC_PID=$!
kill -KILL $SYNC_PID

# 6. Verify state recovery
syncage resume <session-id>
# Expected: Recovers from last persisted state (may lose ~1 chunk of progress)
```

**Success Criteria**:
- ✅ SIGINT triggers graceful shutdown with state save
- ✅ SIGKILL recovers from last checkpoint (eventual consistency acceptable)
- ✅ No orphaned multipart uploads (cleaned up on resume)
- ✅ Session status reflects paused state accurately

---

## Test Scenario 7: Error Handling & Retry

**User Story**: Network errors handled with automatic retry and backoff

**Steps**:
```bash
# 1. Simulate network failure (disconnect mid-upload or use traffic shaping)
tc qdisc add dev eth0 root netem loss 50%  # 50% packet loss

# 2. Start upload
syncage sync <plan-id> --verbose

# Expected verbose logs:
# {"level":"warn","msg":"Upload chunk failed","error":"NETWORK_TIMEOUT","retry_count":1}
# {"level":"info","msg":"Retrying chunk upload","backoff_ms":1000}
# {"level":"warn","msg":"Upload chunk failed","error":"NETWORK_TIMEOUT","retry_count":2}
# {"level":"info","msg":"Retrying chunk upload","backoff_ms":2000}
# {"level":"info","msg":"Upload chunk succeeded","retry_count":3}

# 3. Restore network
tc qdisc del dev eth0 root

# 4. Verify eventual success
syncage status <session-id>
# Expected: status="completed", error_log contains retry entries
```

**Success Criteria**:
- ✅ Transient errors trigger automatic retry (up to 3 attempts)
- ✅ Exponential backoff applied (1s, 2s, 4s intervals)
- ✅ Permanent failures logged with error codes
- ✅ Upload eventually succeeds after network recovery

---

## Test Scenario 8: CLI Non-Interactive Mode

**User Story**: Automation scripts use JSON output and exit codes

**Steps**:
```bash
# 1. Create plan non-interactively
syncage plan create \
  --name "scripted-plan" \
  --source ~/test-archive \
  --destination gra/test-bucket \
  --format json > plan.json

PLAN_ID=$(jq -r '.id' plan.json)

# 2. Sync and capture status
syncage sync "$PLAN_ID" --format json > sync-result.json
EXIT_CODE=$?

# 3. Verify exit code
if [ $EXIT_CODE -eq 0 ]; then
  echo "Sync succeeded"
elif [ $EXIT_CODE -eq 65 ]; then
  echo "Data error (partial failure)"
  jq '.failed_files' sync-result.json
else
  echo "Unexpected error"
  exit 1
fi

# 4. Parse JSON output programmatically
jq '.uploaded_files, .uploaded_bytes, .duration_seconds' sync-result.json
```

**Success Criteria**:
- ✅ All commands support --format=json flag
- ✅ JSON output is valid and machine-parseable
- ✅ Exit codes match specification (0=success, 64=usage, 65=data, 70=internal)
- ✅ No interactive prompts when --interactive flag absent

---

## Integration Test Execution Summary

Run all scenarios in sequence:
```bash
./tests/integration/quickstart.sh
```

Expected: All 8 scenarios PASS with green checkmarks.

## Performance Validation

After quickstart passes, validate performance against budgets:

```bash
# 1. File enumeration (100k files)
time syncage sync <large-plan-id> --dry-run
# Expected: <5 seconds for 100k files

# 2. Upload throughput (network-limited)
# Use iperf to measure network: ~100 Mbps typical
# Expected: 4 parallel 100MB chunks saturate bandwidth

# 3. Memory usage
syncage sync <plan-id> &
SYNC_PID=$!
ps -o rss= -p $SYNC_PID
# Expected: <500 MB RSS (100 MB baseline + 4×100 MB chunks)

# 4. Resumption overhead
time syncage resume <session-id>
# Expected: <5s to parse session state for 100k files
```

All tests GREEN = Ready for Phase 3 (task generation).
