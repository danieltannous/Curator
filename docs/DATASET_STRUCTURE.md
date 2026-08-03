# Dataset Structure

Atlas Curator writes curated PDFs into the configured Atlas Manufacturing Group
business folder tree and writes pipeline reports into the configured `output`
directory in this repository.

## Curated Folders

```text
Finance/
  Invoices/
    INV-2026-001.pdf
    INV-2026-001.json
  Purchase Orders/
    PO-2026-001.pdf
    PO-2026-001.json

Operations/
  Shipping/
    SHIP-2026-001.pdf
    SHIP-2026-001.json
  Inventory/
    INVREP-2026-001.pdf
    INVREP-2026-001.json
```

## Output Folder

```text
output/
  manifest.csv
  validation-report.json
```

## Metadata Format

Each metadata JSON file is paired with exactly one PDF and uses the same basename:

```json
{
  "document_id": "INV-2026-001",
  "document_type": "Invoices",
  "category": "Invoices",
  "original_filename": "invoice_10248.pdf",
  "curated_filename": "INV-2026-001.pdf",
  "source_path": ".../Assets/Raw Datasets/.../invoice_10248.pdf",
  "curated_path": ".../Finance/Invoices/INV-2026-001.pdf",
  "file_size_bytes": 2052,
  "sha256": "...",
  "generated_at": "2026-07-09T22:51:23.065213532Z",
  "pipeline_version": "v1"
}
```

## Manifest Format

The manifest is a CSV index of curated PDFs and metadata files:

```text
document_id,document_type,category,original_filename,curated_filename,metadata_filename,source_path,curated_path,file_size_bytes,sha256,pipeline_version
```

There is one data row per curated PDF.

## Data-Bank Provenance Import

`cmd/databank-importer` maps the following manifest columns to read-only
Data-Bank Curator fields: `document_id`, `category`, `original_filename`,
`sha256`, and `pipeline_version`. It sends them with every new PDF upload.
When the mapped Data-Bank folder already contains a file with the same curated
filename, it skips the PDF upload and patches these fields instead. This
backfills provenance on previously uploaded PDFs without duplicating blobs.

`source_path` and `curated_path` are operational manifest fields only. In
particular, the local `source_path` is never sent to or displayed by Data-Bank.
The Data-Bank file-details drawer shows the stored provenance read-only and
allows copying the Document ID and SHA-256 checksum.

## Validation Report

The validation report summarizes dataset integrity:

```json
{
  "status": "PASS",
  "pdfs_checked": 100,
  "metadata_checked": 100,
  "manifest_rows": 100,
  "missing_pdfs": [],
  "missing_metadata": [],
  "duplicate_document_ids": [],
  "duplicate_curated_filenames": [],
  "duplicate_metadata_filenames": [],
  "checksum_failures": [],
  "filesize_failures": [],
  "orphan_pdfs": [],
  "orphan_metadata": [],
  "invalid_manifest_rows": [],
  "errors": []
}
```
