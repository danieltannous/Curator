# Pipeline

Curator processes a source directory without modifying it.

```text
Scanner -> Selection -> Copy -> Rename -> Metadata -> Manifest -> Validation
```

## Scanner

Discovers all regular files by default. `supported_extensions` can restrict the
scan. Collection aliases are matched against source-path components; unmatched
files use `fallback_collection`.

## Selection

Files are sorted by relative path. Each configured collection selects the first
`limit` files deterministically. A limit of zero selects all files in that
collection.

## Copy and Rename

Files are copied into the configured output directory and renamed as
`<prefix>-<year>-<sequence><original-extension>`. Extensions are always
preserved, including an empty extension.

## Metadata and Manifest

Each curated file receives a deterministic `filename.ext.metadata.json` sidecar
containing its source/curated paths, size, SHA-256, and pipeline version. The
manifest is generated from those sidecars, never inferred from source files.

## Validation

Validation verifies every manifest row, curated file, and metadata sidecar. It
also checks SHA-256 values, sizes, uniqueness, orphan files, and row counts.
The report is written to `output/validation-report.json`.
