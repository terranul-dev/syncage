# Data Model: OVH Cloud Object Storage Archive CLI

**Date**: 2025-10-02  
**Feature**: 001-force-build-a

## Entity Definitions

### 1. ArchivePlan
Represents a user-defined configuration for archiving directory selections to OVH Object Storage.

**Fields**:
- `id` (string, UUID): Unique identifier for the plan
- `name` (string): User-friendly plan name
- `created_at` (timestamp): Plan creation time (RFC3339)
- `updated_at` (timestamp): Last modification time (RFC3339)
- `source_dirs` ([]SourceDirectory): List of directories to archive
- `destination` (OVHDestination): Target OVH bucket configuration
- `options` (ArchiveOptions): Encryption, chunking, concurrency settings
- `status` (string, enum): "active", "paused", "archived"

**Validation Rules**:
- `name` must be non-empty, max 255 chars
- `source_dirs` must contain at least one valid directory
- `id` generated on creation, immutable
- `updated_at` refreshed on any field modification

**State Transitions**:
```
[new] -> active -> paused -> active (can toggle)
                -> archived (terminal state, read-only)
```

**Storage**: JSON file at `$XDG_CONFIG_HOME/syncage/plans/<id>.json`

---

### 2. SourceDirectory
Represents a directory selected for archival within an ArchivePlan.

**Fields**:
- `path` (string): Absolute filesystem path
- `include_patterns` ([]string): Glob patterns for inclusion (default: `["*"]`)
- `exclude_patterns` ([]string): Glob patterns for exclusion (default: `[]`)
- `follow_symlinks` (bool): Whether to follow symbolic links (default: false)
- `recursive` (bool): Whether to recurse subdirectories (default: true)

**Validation Rules**:
- `path` must exist and be accessible at plan execution time
- Patterns follow glob syntax (validated at parse time)
- `path` must be absolute (relative paths rejected)

**Relationships**:
- Belongs to one `ArchivePlan`
- Maps to multiple `FileEntry` records during scan

---

### 3. OVHDestination
Configuration for OVH Object Storage target.

**Fields**:
- `region` (string): OVH region (e.g., "GRA", "BHS", "DE")
- `container_name` (string): Bucket/container name
- `endpoint` (string): OVH S3 endpoint URL
- `auth_method` (string, enum): "env_vars", "config_file"
- `prefix` (string): Object key prefix (default: "")
- `storage_class` (string, enum): "STANDARD", "COLD_ARCHIVE"

**Validation Rules**:
- `container_name` must match OVH naming rules (3-63 chars, lowercase, no spaces)
- `region` must be valid OVH region code
- `endpoint` must be HTTPS URL
- `auth_method` determines credential lookup strategy

**Relationships**:
- Belongs to one `ArchivePlan`
- Referenced by `UploadSession` for actual transfers

---

### 4. ArchiveOptions
User-configurable options for archive behavior.

**Fields**:
- `encryption_enabled` (bool): Whether to encrypt files (default: true)
- `kms_provider` (string): Key management service identifier (e.g., "vault", "aws-kms")
- `kms_endpoint` (string): KMS service URL
- `chunk_threshold_bytes` (int64): File size threshold for chunking (default: 104857600 = 100MB)
- `chunk_size_bytes` (int64): Chunk size for multipart uploads (default: 104857600 = 100MB, min: 5242880 = 5MB)
- `max_concurrent_uploads` (int): Parallel upload limit (default: 4)
- `max_retries` (int): Retry attempts per chunk (default: 3)
- `verify_etags` (bool): Enable ETag verification (default: true)
- `preserve_timestamps` (bool): Store mtime/ctime as metadata (default: true)
- `dry_run` (bool): Preview mode without actual upload (default: false)

**Validation Rules**:
- `chunk_size_bytes` >= 5242880 (S3 multipart minimum)
- `chunk_threshold_bytes` >= `chunk_size_bytes`
- `max_concurrent_uploads` > 0 and <= 20 (reasonable limit)
- `max_retries` >= 0 and <= 10
- If `encryption_enabled`, `kms_provider` and `kms_endpoint` must be set

**Relationships**:
- Belongs to one `ArchivePlan`
- Applied to all `UploadSession` operations for that plan

---

### 5. UploadSession
Tracks a single execution of an ArchivePlan sync operation.

**Fields**:
- `id` (string, UUID): Unique session identifier
- `plan_id` (string): Reference to parent ArchivePlan
- `started_at` (timestamp): Session start time
- `completed_at` (timestamp, nullable): Session end time (null if in-progress)
- `status` (string, enum): "scanning", "uploading", "paused", "completed", "failed"
- `total_files` (int64): Total files discovered during scan
- `total_bytes` (int64): Total bytes to upload
- `uploaded_files` (int64): Files successfully uploaded
- `uploaded_bytes` (int64): Bytes successfully uploaded
- `failed_files` (int64): Files that failed after max retries
- `skipped_files` (int64): Files skipped due to filters or errors
- `file_entries` ([]FileEntry): List of files being processed
- `error_log` ([]SessionError): Errors encountered during session

**Validation Rules**:
- `plan_id` must reference existing ArchivePlan
- `id` generated on session creation
- Counters (`uploaded_files`, etc.) must be non-negative
- `completed_at` set only when `status` transitions to "completed" or "failed"

**State Transitions**:
```
[new] -> scanning -> uploading -> completed
                              -> paused -> uploading (resumption)
                              -> failed (terminal)
```

**Storage**: JSON file at `$XDG_STATE_HOME/syncage/sessions/<session_id>.json`

**Relationships**:
- Belongs to one `ArchivePlan`
- Contains many `FileEntry` records
- Generates one `UploadManifest` on completion

---

### 6. FileEntry
Represents a single file being archived within an UploadSession.

**Fields**:
- `source_path` (string): Absolute local filesystem path
- `destination_key` (string): Object storage key (with prefix)
- `size_bytes` (int64): File size
- `mtime` (timestamp): File modification time
- `ctime` (timestamp): File creation/change time
- `checksum_md5` (string): Local file MD5 (for ETag comparison)
- `upload_status` (string, enum): "pending", "uploading", "completed", "failed", "skipped"
- `chunk_count` (int): Number of chunks (1 if below threshold)
- `completed_chunks` ([]int): List of successfully uploaded chunk indices
- `upload_id` (string, nullable): S3 multipart upload ID (null if single-part)
- `etag` (string, nullable): Final object ETag after upload
- `error_message` (string, nullable): Last error if failed

**Validation Rules**:
- `source_path` must be readable file at session start
- `size_bytes` must match actual file size (detected modification aborts with warning)
- `chunk_count` = ceil(size_bytes / chunk_size_bytes) if size >= threshold, else 1
- `completed_chunks` length <= `chunk_count`
- `upload_status` = "completed" requires `etag` to be set

**State Transitions**:
```
pending -> uploading -> completed
                     -> failed (retries exhausted)
                     -> skipped (user-initiated or validation error)
```

**Relationships**:
- Belongs to one `UploadSession`
- Maps to one or more `UploadChunk` records if chunked

---

### 7. UploadChunk
Represents a segment of a large FileEntry being uploaded via multipart.

**Fields**:
- `file_entry_id` (string): Reference to parent FileEntry (source_path as ID)
- `chunk_index` (int): Zero-based chunk number
- `byte_range_start` (int64): Start byte offset in file
- `byte_range_end` (int64): End byte offset (inclusive)
- `size_bytes` (int64): Chunk size (end - start + 1)
- `status` (string, enum): "pending", "uploading", "completed", "failed"
- `etag` (string, nullable): S3 part ETag after successful upload
- `retry_count` (int): Number of upload attempts
- `last_error` (string, nullable): Most recent error message

**Validation Rules**:
- `chunk_index` must be within [0, file_entry.chunk_count)
- `byte_range_end` <= file size
- `retry_count` <= `ArchiveOptions.max_retries`
- `status` = "completed" requires `etag` to be set

**State Transitions**:
```
pending -> uploading -> completed
                     -> failed (if retry_count > max_retries)
                     -> pending (retry after transient error)
```

**Relationships**:
- Belongs to one `FileEntry`
- Ephemeral during session (persisted in `FileEntry.completed_chunks`)

---

### 8. UploadManifest
Generated upon UploadSession completion, maps local paths to object storage locations.

**Fields**:
- `session_id` (string): Reference to completed UploadSession
- `plan_id` (string): Reference to ArchivePlan
- `generated_at` (timestamp): Manifest creation time
- `entries` ([]ManifestEntry): List of uploaded file mappings

**ManifestEntry Fields**:
- `source_path` (string): Original local path
- `destination_key` (string): Object storage key
- `size_bytes` (int64): File size
- `etag` (string): Final object ETag
- `uploaded_at` (timestamp): Upload completion time

**Storage**: JSON file at `$XDG_STATE_HOME/syncage/manifests/<session_id>.json`

**Relationships**:
- References one `UploadSession`
- Read-only after creation

---

### 9. SessionError
Captures errors encountered during an UploadSession.

**Fields**:
- `timestamp` (timestamp): When error occurred
- `file_path` (string, nullable): Affected file (null for session-level errors)
- `error_code` (string): Machine-readable error identifier (e.g., "NETWORK_TIMEOUT", "PERMISSION_DENIED")
- `error_message` (string): Human-readable description
- `retry_attempted` (bool): Whether automatic retry was triggered

**Relationships**:
- Belongs to one `UploadSession`
- Stored in `UploadSession.error_log` array

---

### 10. ColdTierMigration
Tracks a cold tier migration operation for a bucket.

**Fields**:
- `id` (string, UUID): Migration operation ID
- `plan_id` (string): Associated ArchivePlan (bucket tied to plan)
- `container_name` (string): Target bucket/container
- `operation` (string, enum): "copy", "move"
- `started_at` (timestamp): Migration start time
- `completed_at` (timestamp, nullable): Migration end time
- `status` (string, enum): "in_progress", "completed", "partial_failure", "failed"
- `total_objects` (int64): Total objects to migrate
- `migrated_objects` (int64): Successfully migrated objects
- `failed_objects` ([]string): List of object keys that failed

**Validation Rules**:
- `operation` = "copy" duplicates objects to COLD_ARCHIVE, "move" deletes originals after copy
- `plan_id` must reference existing ArchivePlan with matching container
- `migrated_objects` + `failed_objects.length` <= `total_objects`

**State Transitions**:
```
[new] -> in_progress -> completed
                     -> partial_failure (some objects failed)
                     -> failed (unable to proceed)
```

**Storage**: JSON file at `$XDG_STATE_HOME/syncage/migrations/<migration_id>.json`

---

## Relationships Diagram

```
ArchivePlan (1) --< SourceDirectory (N)
    |
    +-- OVHDestination (1)
    |
    +-- ArchiveOptions (1)
    |
    +--< UploadSession (N)
            |
            +--< FileEntry (N)
            |       |
            |       +--< UploadChunk (N, ephemeral)
            |
            +--< SessionError (N)
            |
            +-- UploadManifest (1, generated on completion)

ArchivePlan (1) --< ColdTierMigration (N)
```

## File Format Versioning

All JSON files include a `schema_version` field (default: "1.0") to support future migrations:

```json
{
  "schema_version": "1.0",
  ...
}
```

Migration strategy: Load v1.0 → transform to current schema if mismatched → save with current version.

## Indexing Strategy

For large directories (100k+ files):
- `UploadSession.file_entries` stored as separate NDJSON file (`<session_id>_entries.ndjson`)
- Main session file references entry file location
- Streaming read/write avoids loading entire array into memory
- Indexed by `source_path` hash for O(1) lookup during resumption
