package manifest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/danieltannous/curator/internal/metadata"
)

func TestBuildIndexesMetadataSidecarsOnly(t *testing.T) {
	root := t.TempDir()
	curated := filepath.Join(root, "FILE-2026-001.json")
	if err := os.WriteFile(curated, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	record := metadata.DocumentMetadata{DocumentID: "FILE-2026-001", DocumentType: "General", Category: "General", OriginalFilename: "raw.json", CuratedFilename: "FILE-2026-001.json", SourcePath: "source/raw.json", CuratedPath: curated, FileSizeBytes: 2, SHA256: "abc", PipelineVersion: "v2"}
	encoded, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(curated+".metadata.json", encoded, 0o644); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(root, "manifest.csv")
	stats, err := Build(Options{MetadataRoots: []string{root}, OutputPath: output})
	if err != nil {
		t.Fatal(err)
	}
	if stats.RowsWritten != 1 {
		t.Fatalf("%#v", stats)
	}
	file, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[1][5] != "FILE-2026-001.json.metadata.json" {
		t.Fatalf("%#v", rows)
	}
	stats, err = Build(Options{MetadataRoots: []string{root}, OutputPath: output})
	if err != nil {
		t.Fatal(err)
	}
	if !stats.SkippedUnchanged {
		t.Fatalf("%#v", stats)
	}
}
