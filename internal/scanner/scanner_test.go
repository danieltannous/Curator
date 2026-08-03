package scanner

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestScanAcceptsMixedFileTypesWithoutExtensionFilter(t *testing.T) {
	root := t.TempDir()
	for name := range map[string]bool{"media/photo.png": true, "records/data.json": true, "archives/backup.zip": true, "NOTICE": true} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	documents, err := Scan(context.Background(), Options{Root: root, CategoryAliases: map[string][]string{"Media": {"media"}}, FallbackCategory: "General"})
	if err != nil {
		t.Fatal(err)
	}
	if len(documents) != 4 {
		t.Fatalf("documents=%#v", documents)
	}
	if documents[0].Category == "" {
		t.Fatal("missing category")
	}
}

func TestScanRespectsConfiguredExtensions(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "keep.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "skip.png"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	documents, err := Scan(context.Background(), Options{Root: root, SupportedExtensions: []string{"txt"}, FallbackCategory: "General"})
	if err != nil {
		t.Fatal(err)
	}
	if len(documents) != 1 || documents[0].Filename != "keep.txt" {
		t.Fatalf("%#v", documents)
	}
}
