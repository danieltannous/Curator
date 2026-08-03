# Pipeline

Atlas Curator runs a deterministic document curation pipeline. Each stage has a narrow responsibility and returns an error on unrecoverable failure. The pipeline stops immediately when a stage fails.

```text
CSV Loader
    |
Scanner
    |
Selection
    |
Copy
    |
Rename
    |
Metadata Generation
    |
Manifest Builder
    |
Dataset Validation
    |
Summary
```

## Stages

### CSV Loader

Loads Atlas core data CSV files from the configured core-data directory. The current pipeline validates that the core data is present before curating documents.

### Scanner

Recursively scans the raw dataset directory for supported document extensions and assigns configured document categories.

### Selection

Chooses the deterministic subset of documents to curate. Selection is alphabetical by relative path and uses configured per-category limits.

### Copy

Copies selected documents into the Atlas folder structure. Source files are not modified.

### Rename

Renames copied files in the destination folders using deterministic enterprise filenames such as `INV-2026-001.pdf`.

### Metadata Generation

Writes one JSON metadata file beside each curated PDF. The metadata is deterministic and uses only pipeline-known file information.

### Manifest Builder

Builds `output/manifest.csv` from existing metadata JSON files. It does not infer data from raw PDFs.

### Dataset Validation

Validates consistency across curated PDFs, metadata JSON files, and the manifest. The report is written to `output/validation-report.json`.

## Failure Behavior

If a stage fails, later stages are not executed. Validation failure returns a non-zero command exit and points operators to the validation report.
