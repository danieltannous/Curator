package renamer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/danieltannous/curator/internal/scanner"
)

func TestRenameDocumentsPreservesAnyExtensionAndIsIdempotent(t *testing.T) {
	root := t.TempDir()
	output := filepath.Join(root, "output")
	destination := filepath.Join(output, "assets")
	if err := os.MkdirAll(destination, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(destination, "photo.jpeg"), []byte("image"), 0o644); err != nil {
		t.Fatal(err)
	}
	docs := []scanner.RawDocument{{Path: filepath.Join(root, "source", "photo.jpeg"), Filename: "photo.jpeg", RelativePath: "photos/photo.jpeg", Category: "Assets"}}
	opts := Options{OutputRoot: output, Year: 2026, Rules: map[string]Rule{"Assets": {Destination: "assets", Prefix: "ASSET"}}}
	renamed, stats, err := RenameDocuments(docs, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(renamed) != 1 || renamed[0].NewFilename != "ASSET-2026-001.jpeg" || stats[0].Renamed != 1 {
		t.Fatalf("%#v %#v", renamed, stats)
	}
	if _, err := os.Stat(filepath.Join(destination, "ASSET-2026-001.jpeg")); err != nil {
		t.Fatal(err)
	}
	_, stats, err = RenameDocuments(docs, opts)
	if err != nil {
		t.Fatal(err)
	}
	if stats[0].SkippedAlreadyNamed != 1 {
		t.Fatalf("%#v", stats)
	}
}

func TestPlanDocumentsKeepsExtensionlessFiles(t *testing.T) {
	plans, err := PlanDocuments([]scanner.RawDocument{{Path: "source/NOTICE", Filename: "NOTICE", RelativePath: "NOTICE", Category: "General"}}, Options{OutputRoot: t.TempDir(), Year: 2026, Rules: map[string]Rule{"General": {Destination: "files", Prefix: "FILE"}}})
	if err != nil {
		t.Fatal(err)
	}
	if plans[0].CuratedFilename != "FILE-2026-001" {
		t.Fatalf("%#v", plans[0])
	}
}
