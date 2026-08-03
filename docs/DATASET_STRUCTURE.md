# Dataset Structure

The configured output root contains curated files, metadata sidecars, and two
top-level reports.

```text
output/
  images/
    IMAGE-2026-001.png
    IMAGE-2026-001.png.metadata.json
  files/
    FILE-2026-001.json
    FILE-2026-001.json.metadata.json
  manifest.csv
  validation-report.json
```

## Metadata

Each `*.metadata.json` sidecar corresponds to exactly one curated file. The
sidecar naming is safe for all extensions, including `.json` files.

```json
{
  "document_id": "FILE-2026-001",
  "document_type": "General",
  "category": "General",
  "original_filename": "record.json",
  "curated_filename": "FILE-2026-001.json",
  "file_size_bytes": 2052,
  "sha256": "...",
  "pipeline_version": "v2"
}
```

## Manifest

`manifest.csv` has one row per curated file. It includes identifiers, original
and curated filenames, sidecar filename, paths, size, checksum, and version.

## Validation Report

`validation-report.json` reports `files_checked`, `metadata_checked`, and
`manifest_rows`, along with missing files, duplicates, checksum failures,
filesize failures, orphan files, and invalid rows. `PASS` means the three
dataset representations are consistent.
