# Curator

Curator is a deterministic Go command-line application for turning an arbitrary
source directory into a validated, consistently named file dataset. It accepts
any regular file type: documents, images, spreadsheets, archives, JSON, media,
and extensionless files.

It never changes source files. Instead, it copies selected files to a separate
output tree, preserves their extensions, writes checksum metadata sidecars,
builds a manifest, and validates the completed dataset.

## Pipeline

```text
Scan -> Select -> Copy -> Rename -> Metadata -> Manifest -> Validate -> Summary
```

Every stage is deterministic and stops the pipeline on an unrecoverable error.

## Requirements

- Go 1.25 or newer
- A source directory containing files to curate

## Install

```sh
git clone https://github.com/danieltannous/Curator.git
cd Curator
cp configs/curator.example.json configs/curator.json
```

Edit `configs/curator.json` for your machine. It is ignored by Git, so local
paths and operating settings are never published.

## Configure

```json
{
  "paths": { "source": "../input", "output": "../output" },
  "supported_extensions": [],
  "fallback_collection": "General",
  "collections": {
    "General": {
      "destination": "files",
      "prefix": "FILE",
      "limit": 0
    }
  }
}
```

An empty `supported_extensions` list accepts every regular file. Add extensions
such as `[".pdf", ".png", ".xlsx"]` to restrict the scan. A collection can
match source-path aliases, choose a destination directory, define a deterministic
filename prefix, and set a limit. `limit: 0` means no cap.

## Run

```sh
go run ./cmd/curator -config configs/curator.json
go run ./cmd/curator --help
```

## Output

```text
output/
  files/
    FILE-2026-001.json
    FILE-2026-001.json.metadata.json
    FILE-2026-002.zip
    FILE-2026-002.zip.metadata.json
  manifest.csv
  validation-report.json
```

Metadata sidecars append `.metadata.json` rather than replacing the source
extension. This deliberately prevents a curated JSON file from colliding with
its metadata.

## Data-Bank Import

The separate importer uploads files from a manifest only after validation has
passed. It creates one Data-Bank folder per configured collection, named
`Curator - <collection>`, and uses the actual MIME type when known.

```sh
export DATABANK_TOKEN="..."
go run ./cmd/databank-importer
```

For a locally signed-in Clerk/Data-Bank browser session, use:

```sh
go run ./cmd/databank-importer -browser-auth
```

The importer prints a one-time browser-console request and continues after the
signed-in browser provides its short-lived session token. Do not commit tokens.

## Test

```sh
gofmt -w cmd internal
go test ./...
go vet ./...
```

## Project Layout

- `cmd/curator`: command-line entrypoint.
- `cmd/databank-importer`: optional, explicit Data-Bank importer.
- `configs`: safe configuration templates.
- `internal/scanner`: arbitrary-file discovery and collection assignment.
- `internal/selector`: deterministic collection limits.
- `internal/copier`: source-preserving copy stage.
- `internal/renamer`: deterministic extension-preserving names.
- `internal/metadata`: SHA-256 metadata sidecars.
- `internal/manifest`: metadata-derived CSV index.
- `internal/validator`: manifest, checksum, size, and orphan validation.

## License

MIT. See [LICENSE](LICENSE).
