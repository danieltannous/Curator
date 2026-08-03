package copier

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"atlas-curator/internal/scanner"
)

func TestCopyDocumentsCreatesDestinationDirectories(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	sourcePath := writeSource(t, root, "raw/invoice.pdf", "invoice")

	copied, stats, err := CopyDocuments([]scanner.RawDocument{
		document("Invoices", sourcePath, "invoice.pdf"),
	}, Options{RepositoryRoot: root})
	if err != nil {
		t.Fatalf("CopyDocuments returned error: %v", err)
	}

	destinationPath := filepath.Join(root, "Finance", "Invoices", "invoice.pdf")
	if !fileExists(destinationPath) {
		t.Fatalf("destination file %q was not created", destinationPath)
	}
	if len(copied) != 1 || copied[0].DestinationPath != destinationPath {
		t.Fatalf("copied = %#v, want destination %q", copied, destinationPath)
	}
	assertStatistics(t, stats, []CopyStatistics{
		{Category: "Invoices", Selected: 1, Copied: 1},
	})
}

func TestCopyDocumentsOverwriteFalseSkipsExistingFile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	sourcePath := writeSource(t, root, "raw/invoice.pdf", "new")
	destinationPath := filepath.Join(root, "Finance", "Invoices", "invoice.pdf")
	writeFile(t, destinationPath, "old")

	copied, stats, err := CopyDocuments([]scanner.RawDocument{
		document("Invoices", sourcePath, "invoice.pdf"),
	}, Options{RepositoryRoot: root, Overwrite: false})
	if err != nil {
		t.Fatalf("CopyDocuments returned error: %v", err)
	}
	if len(copied) != 0 {
		t.Fatalf("copied = %d, want 0", len(copied))
	}
	if got := readFile(t, destinationPath); got != "old" {
		t.Fatalf("destination content = %q, want old", got)
	}
	assertStatistics(t, stats, []CopyStatistics{
		{Category: "Invoices", Selected: 1, SkippedExisting: 1},
	})
}

func TestCopyDocumentsOverwriteTrueReplacesExistingFile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	sourcePath := writeSource(t, root, "raw/order.pdf", "new")
	destinationPath := filepath.Join(root, "Finance", "Purchase Orders", "order.pdf")
	writeFile(t, destinationPath, "old")

	copied, stats, err := CopyDocuments([]scanner.RawDocument{
		document("PurchaseOrders", sourcePath, "order.pdf"),
	}, Options{RepositoryRoot: root, Overwrite: true})
	if err != nil {
		t.Fatalf("CopyDocuments returned error: %v", err)
	}
	if len(copied) != 1 || !copied[0].Overwritten {
		t.Fatalf("copied = %#v, want one overwritten document", copied)
	}
	if got := readFile(t, destinationPath); got != "new" {
		t.Fatalf("destination content = %q, want new", got)
	}
	assertStatistics(t, stats, []CopyStatistics{
		{Category: "PurchaseOrders", Selected: 1, Copied: 1, Overwritten: 1},
	})
}

func TestCopyDocumentsReportsMissingSourceFile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	_, _, err := CopyDocuments([]scanner.RawDocument{
		document("ShippingOrders", filepath.Join(root, "missing.pdf"), "missing.pdf"),
	}, Options{RepositoryRoot: root})
	if err == nil {
		t.Fatal("CopyDocuments succeeded with a missing source file")
	}
	if !strings.Contains(err.Error(), "open source") {
		t.Fatalf("error = %v, want open source context", err)
	}
}

func TestCopyDocumentsCopiesSuccessfully(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	sourcePath := writeSource(t, root, "raw/stock.pdf", "inventory")

	copied, stats, err := CopyDocuments([]scanner.RawDocument{
		document("InventoryReports", sourcePath, "stock.pdf"),
	}, Options{RepositoryRoot: root})
	if err != nil {
		t.Fatalf("CopyDocuments returned error: %v", err)
	}

	destinationPath := filepath.Join(root, "Operations", "Inventory", "stock.pdf")
	if got := readFile(t, destinationPath); got != "inventory" {
		t.Fatalf("destination content = %q, want inventory", got)
	}
	if got := readFile(t, sourcePath); got != "inventory" {
		t.Fatalf("source content = %q, want inventory", got)
	}
	if len(copied) != 1 {
		t.Fatalf("copied = %d, want 1", len(copied))
	}
	assertStatistics(t, stats, []CopyStatistics{
		{Category: "InventoryReports", Selected: 1, Copied: 1},
	})
}

func document(category, sourcePath, filename string) scanner.RawDocument {
	return scanner.RawDocument{
		Path:         sourcePath,
		Filename:     filename,
		RelativePath: filename,
		Category:     category,
		Extension:    ".pdf",
	}
}

func writeSource(t *testing.T, root, relativePath, content string) string {
	t.Helper()

	path := filepath.Join(root, relativePath)
	writeFile(t, path, content)
	return path
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(content)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func assertStatistics(t *testing.T, got, want []CopyStatistics) {
	t.Helper()

	if !slices.Equal(got, want) {
		t.Fatalf("statistics = %#v, want %#v", got, want)
	}
}
