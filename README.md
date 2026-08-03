# Atlas Curator

Atlas Curator is a deterministic Go command-line application for transforming raw company-document datasets into a curated Atlas Manufacturing Group document library.

It scans raw PDFs, selects a controlled sample, copies files into the Atlas folder structure, assigns enterprise filenames, writes deterministic metadata, builds a manifest, validates the dataset, and prints a release-ready pipeline summary.

## Project Overview

Atlas Curator exists to make repeatable document-library generation boring in the best possible way: deterministic inputs, deterministic outputs, explicit validation, and a small package for each responsibility.

The current release targets PDF source documents in four business categories:

- Invoices
- Purchase Orders
- Shipping Orders
- Inventory Reports

## Purpose

The project prepares a realistic document corpus for Atlas Manufacturing Group without modifying original source files. It is intended for repeatable local curation, dataset verification, and future publication as a small open-source Go utility.

## Architecture

```text
cmd/curator
    |
    v
internal/pipeline
    |
    +--> config
    +--> csvloader
    +--> scanner
    +--> selector
    +--> copier
    +--> renamer
    +--> metadata
    +--> manifest
    +--> validator
```

Each package owns one stage. The pipeline orchestrates stage order and stops immediately on unrecoverable failure.

## Pipeline Overview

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

## Folder Structure

```text
atlas-curator/
  cmd/
    curator/
      main.go
    databank-importer/
      main.go
  configs/
    curator.example.json
  docs/
    DATASET_STRUCTURE.md
    PIPELINE.md
  internal/
    config/
    copier/
    csvloader/
    manifest/
    metadata/
    pipeline/
    renamer/
    scanner/
    selector/
    validator/
    version/
  output/
  config.example.yaml
  go.mod
  LICENSE
  README.md
```

## Requirements

- Go 1.25 or newer
- A local Atlas Manufacturing Group workspace with:
  - `Core Data/`
  - `Assets/Raw Datasets/`
  - destination folders such as `Finance/` and `Operations/`

## Installation

Clone the repository and enter its root:

```sh
git clone https://github.com/danieltannous/Curator.git atlas-curator
cd atlas-curator
```

No third-party Go modules are required.

Create your local configuration from the tracked template, then update the
paths for your Atlas workspace. `configs/curator.json` is intentionally
ignored by Git so it cannot publish local machine paths or operational data.

```sh
cp configs/curator.example.json configs/curator.json
# Edit configs/curator.json and set paths.repository_root, paths.core_data,
# paths.raw_datasets, and paths.output for your machine.
```

## Building

```sh
go build ./cmd/curator
```

This creates a local `curator` binary in the current directory.

## Running

From the repository root:

```sh
go run ./cmd/curator
```

Show help:

```sh
go run ./cmd/curator --help
```

## Expected Output

Curated PDFs and metadata JSON files are written into the Atlas business folders:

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

Pipeline reports are written to:

```text
output/
  manifest.csv
  validation-report.json
```

## Example Console Output

```text
========================================
Atlas Curator Pipeline v1.0.0
========================================

CSV Loaded
Selection Complete
Copy Complete
Rename Complete
Metadata Complete
Manifest Complete
Validation PASS

----------------------------------------
Dataset Summary

Inventory Reports : 20
Invoices : 30
Purchase Orders : 25
Shipping Orders : 25

----------------------------------------

Total PDFs : 100
Metadata Files : 100
Manifest Rows : 100
Validation : PASS

========================================
Pipeline Finished Successfully
========================================
```

## Testing

```sh
go test ./...
go vet ./...
```

## Data-Bank Import

The importer uploads only PDFs referenced by a validated manifest. It requires
`output/validation-report.json` to have a `PASS` status and creates category
folders as needed. Each new PDF upload includes this read-only Curator
provenance from its manifest row:

- Document ID
- Category
- Original filename
- SHA-256 checksum
- Pipeline version

If a file with the same curated filename already exists in the mapped
Data-Bank folder, the importer does not upload the PDF again. Instead, it
patches the five provenance fields, so rerunning the importer also backfills
metadata for PDFs uploaded before provenance support. The command reports such
operations as `Metadata Updated`.

Set a valid Data-Bank Bearer token, then run:

```sh
export DATABANK_TOKEN="..."
go run ./cmd/databank-importer
```

When Data-Bank uses Clerk browser authentication, you can avoid manually
handling the short-lived token:

```sh
go run ./cmd/databank-importer -browser-auth
```

The command prints a one-time browser-console request. Run that exact request
in the console of an already signed-in Data-Bank browser tab; the importer then
continues automatically. Do not paste a token into a terminal or commit one to
configuration.

The default API URL is `http://localhost:8080` and the default privacy is
`everyone`. Override them with `DATABANK_URL` and `DATABANK_PRIVACY` (`everyone`
or `private`). The import command is deliberately separate from the Curator
pipeline, so curation never uploads documents automatically.

Data-Bank exposes the stored provenance in the read-only **Curator metadata**
section of a file's details drawer, including copy controls for Document ID and
SHA-256. Curator local source paths are intentionally never sent to, stored in,
or displayed by Data-Bank.

## Project Layout

- `cmd/curator`: lightweight CLI entrypoint.
- `cmd/databank-importer`: explicit Data-Bank PDF importer.
- `configs`: active JSON configuration.
- `docs`: focused operational documentation.
- `internal/config`: configuration loading and path resolution.
- `internal/csvloader`: typed CSV loading for Atlas core data.
- `internal/databankimporter`: validated, idempotent Data-Bank upload client.
- `internal/scanner`: raw document discovery and category detection.
- `internal/selector`: deterministic selection engine.
- `internal/copier`: copy selected documents into destination folders.
- `internal/renamer`: deterministic enterprise filename generation.
- `internal/metadata`: deterministic sidecar JSON metadata.
- `internal/manifest`: manifest CSV builder.
- `internal/validator`: dataset integrity validation.
- `internal/pipeline`: production CLI orchestration.
- `internal/version`: release version constant.
- `output`: generated manifest and validation report.

## Future Roadmap

- Dry-run mode for operators.
- Machine-readable summary output.
- Additional source document formats.
- Pluggable category mappings.
- Optional downstream upload integrations.

## License

MIT License. See [LICENSE](LICENSE).

## Author

Author placeholder: Atlas Manufacturing Group / project maintainers.
