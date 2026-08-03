package copier

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/danieltannous/curator/internal/scanner"
)

func TestCopyDocumentsSupportsArbitraryExtensions(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source", "report.xlsx")
	if err := os.MkdirAll(filepath.Dir(source), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("sheet"), 0o644); err != nil {
		t.Fatal(err)
	}
	docs := []scanner.RawDocument{{Path: source, Filename: "report.xlsx", Category: "General"}}
	copied, stats, err := CopyDocuments(docs, Options{OutputRoot: filepath.Join(root, "output"), DestinationDirectories: map[string]string{"General": "files"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(copied) != 1 || len(stats) != 1 || copied[0].Filename != "report.xlsx" {
		t.Fatalf("unexpected copy result: %#v %#v", copied, stats)
	}
	if _, err := os.Stat(filepath.Join(root, "output", "files", "report.xlsx")); err != nil {
		t.Fatal(err)
	}
}

func TestCopyDocumentsRespectsOverwrite(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source", "image.png")
	if err := os.MkdirAll(filepath.Dir(source), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc := scanner.RawDocument{Path: source, Filename: "image.png", Category: "General"}
	output := filepath.Join(root, "output")
	destination := filepath.Join(output, "files", "image.png")
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destination, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, stats, err := CopyDocuments([]scanner.RawDocument{doc}, Options{OutputRoot: output, DestinationDirectories: map[string]string{"General": "files"}})
	if err != nil {
		t.Fatal(err)
	}
	if stats[0].SkippedExisting != 1 {
		t.Fatalf("stats=%#v", stats)
	}
	_, _, err = CopyDocuments([]scanner.RawDocument{doc}, Options{OutputRoot: output, DestinationDirectories: map[string]string{"General": "files"}, Overwrite: true})
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "new" {
		t.Fatalf("content=%q", content)
	}
}
