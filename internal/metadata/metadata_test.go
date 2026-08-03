package metadata

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/danieltannous/curator/internal/renamer"
)

func TestGenerateCreatesCollisionSafeSidecarForJSONFile(t *testing.T) {
	root := t.TempDir()
	curated := filepath.Join(root, "FILE-2026-001.json")
	if err := os.WriteFile(curated, []byte(`{"record":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	doc := renamer.PlannedDocument{Category: "General", OriginalPath: "source/record.json", OriginalFilename: "record.json", CuratedPath: curated, CuratedFilename: "FILE-2026-001.json"}
	files, stats, err := Generate([]renamer.PlannedDocument{doc})
	if err != nil {
		t.Fatal(err)
	}
	if stats.Generated != 1 || files[0].MetadataPath != curated+".metadata.json" {
		t.Fatalf("%#v %#v", files, stats)
	}
	var record DocumentMetadata
	content, err := os.ReadFile(files[0].MetadataPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, &record); err != nil {
		t.Fatal(err)
	}
	if record.CuratedFilename != "FILE-2026-001.json" || record.SHA256 == "" {
		t.Fatalf("%#v", record)
	}
	_, stats, err = Generate([]renamer.PlannedDocument{doc})
	if err != nil {
		t.Fatal(err)
	}
	if stats.SkippedExisting != 1 {
		t.Fatalf("%#v", stats)
	}
}
