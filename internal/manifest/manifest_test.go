package manifest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"atlas-curator/internal/metadata"
)

func TestBuildGeneratesManifest(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	metadataPath := writeMetadata(t, root, "Finance/Invoices/INV-2026-001.json", metadata.DocumentMetadata{
		DocumentID:       "INV-2026-001",
		DocumentType:     "Invoices",
		Category:         "Invoices",
		OriginalFilename: "invoice.pdf",
		CuratedFilename:  "INV-2026-001.pdf",
		SourcePath:       "/raw/invoice.pdf",
		CuratedPath:      "/curated/INV-2026-001.pdf",
		FileSizeBytes:    42,
		SHA256:           "abc123",
		PipelineVersion:  "v1",
	})
	outputPath := filepath.Join(root, "output", "manifest.csv")

	stats, err := Build(Options{
		MetadataPaths: []string{metadataPath},
		OutputPath:    outputPath,
	})
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}

	if stats.RowsWritten != 1 || stats.SkippedUnchanged {
		t.Fatalf("stats = %#v, want one written row", stats)
	}
	rows := readManifest(t, outputPath)
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
	if rows[1][0] != "INV-2026-001" || rows[1][5] != "INV-2026-001.json" {
		t.Fatalf("unexpected manifest row: %#v", rows[1])
	}
}

func TestBuildWritesCSVHeaders(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	outputPath := filepath.Join(root, "manifest.csv")
	emptyRoot := filepath.Join(root, "empty")
	if err := os.MkdirAll(emptyRoot, 0o755); err != nil {
		t.Fatalf("create empty metadata root: %v", err)
	}
	if _, err := Build(Options{
		MetadataPaths: []string{},
		MetadataRoots: []string{emptyRoot},
		OutputPath:    outputPath,
	}); err != nil {
		t.Fatalf("Build returned error: %v", err)
	}

	rows := readManifest(t, outputPath)
	if !slices.Equal(rows[0], header) {
		t.Fatalf("header = %#v, want %#v", rows[0], header)
	}
}

func TestBuildWritesOneRowPerMetadataFile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	paths := []string{
		writeMetadataRecord(t, root, "Finance/Invoices/INV-2026-001.json", "INV-2026-001"),
		writeMetadataRecord(t, root, "Finance/Invoices/INV-2026-002.json", "INV-2026-002"),
	}
	outputPath := filepath.Join(root, "manifest.csv")

	stats, err := Build(Options{MetadataPaths: paths, OutputPath: outputPath})
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}

	rows := readManifest(t, outputPath)
	if stats.RowsWritten != 2 {
		t.Fatalf("rows written = %d, want 2", stats.RowsWritten)
	}
	if len(rows)-1 != len(paths) {
		t.Fatalf("data rows = %d, want %d", len(rows)-1, len(paths))
	}
}

func TestBuildOrdersRowsDeterministically(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	paths := []string{
		writeMetadataRecord(t, root, "Operations/Shipping/SHIP-2026-002.json", "SHIP-2026-002"),
		writeMetadataRecord(t, root, "Operations/Shipping/SHIP-2026-001.json", "SHIP-2026-001"),
	}
	outputPath := filepath.Join(root, "manifest.csv")

	if _, err := Build(Options{MetadataPaths: paths, OutputPath: outputPath}); err != nil {
		t.Fatalf("Build returned error: %v", err)
	}

	rows := readManifest(t, outputPath)
	gotIDs := []string{rows[1][0], rows[2][0]}
	wantIDs := []string{"SHIP-2026-001", "SHIP-2026-002"}
	if !slices.Equal(gotIDs, wantIDs) {
		t.Fatalf("document IDs = %#v, want %#v", gotIDs, wantIDs)
	}
}

func TestBuildIsIdempotent(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	path := writeMetadataRecord(t, root, "Operations/Inventory/INVREP-2026-001.json", "INVREP-2026-001")
	outputPath := filepath.Join(root, "manifest.csv")

	first, err := Build(Options{MetadataPaths: []string{path}, OutputPath: outputPath})
	if err != nil {
		t.Fatalf("first Build returned error: %v", err)
	}
	firstContent := readFile(t, outputPath)

	second, err := Build(Options{MetadataPaths: []string{path}, OutputPath: outputPath})
	if err != nil {
		t.Fatalf("second Build returned error: %v", err)
	}
	secondContent := readFile(t, outputPath)

	if first.RowsWritten != 1 || first.SkippedUnchanged {
		t.Fatalf("first stats = %#v, want write", first)
	}
	if second.RowsWritten != 0 || !second.SkippedUnchanged {
		t.Fatalf("second stats = %#v, want unchanged skip", second)
	}
	if !slices.Equal(firstContent, secondContent) {
		t.Fatal("manifest changed between idempotent runs")
	}
}

func TestBuildReportsInvalidMetadata(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	path := filepath.Join(root, "bad.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatalf("write invalid metadata: %v", err)
	}

	_, err := Build(Options{
		MetadataPaths: []string{path},
		OutputPath:    filepath.Join(root, "manifest.csv"),
	})
	if err == nil {
		t.Fatal("Build succeeded with invalid metadata")
	}
	if !strings.Contains(err.Error(), "decode metadata") {
		t.Fatalf("error = %v, want decode metadata context", err)
	}
}

func TestBuildReportsMissingMetadata(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	_, err := Build(Options{
		MetadataPaths: []string{filepath.Join(root, "missing.json")},
		OutputPath:    filepath.Join(root, "manifest.csv"),
	})
	if err == nil {
		t.Fatal("Build succeeded with missing metadata")
	}
	if !strings.Contains(err.Error(), "read metadata") {
		t.Fatalf("error = %v, want read metadata context", err)
	}
}

func writeMetadataRecord(t *testing.T, root, relativePath, documentID string) string {
	t.Helper()

	return writeMetadata(t, root, relativePath, metadata.DocumentMetadata{
		DocumentID:       documentID,
		DocumentType:     "TestType",
		Category:         "TestCategory",
		OriginalFilename: documentID + "-original.pdf",
		CuratedFilename:  documentID + ".pdf",
		SourcePath:       "/raw/" + documentID + ".pdf",
		CuratedPath:      "/curated/" + documentID + ".pdf",
		FileSizeBytes:    123,
		SHA256:           "abc123",
		PipelineVersion:  "v1",
	})
}

func writeMetadata(t *testing.T, root, relativePath string, record metadata.DocumentMetadata) string {
	t.Helper()

	path := filepath.Join(root, filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create metadata directory: %v", err)
	}
	content, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		t.Fatalf("encode metadata: %v", err)
	}
	if err := os.WriteFile(path, append(content, '\n'), 0o644); err != nil {
		t.Fatalf("write metadata: %v", err)
	}
	return path
}

func readManifest(t *testing.T, path string) [][]string {
	t.Helper()

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open manifest %s: %v", path, err)
	}
	defer file.Close()

	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatalf("read manifest %s: %v", path, err)
	}
	return rows
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return content
}
