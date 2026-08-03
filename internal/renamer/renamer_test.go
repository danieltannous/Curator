package renamer

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"atlas-curator/internal/scanner"
)

func TestRenameDocumentsRenamesCopiedFilesDeterministically(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "Finance", "Invoices", "invoice_b.pdf"), "b")
	writeFile(t, filepath.Join(root, "Finance", "Invoices", "invoice_a.pdf"), "a")

	renamed, stats, err := RenameDocuments([]scanner.RawDocument{
		document("Invoices", "raw/invoice_b.pdf", "invoice_b.pdf"),
		document("Invoices", "raw/invoice_a.pdf", "invoice_a.pdf"),
	}, Options{RepositoryRoot: root, Year: 2026})
	if err != nil {
		t.Fatalf("RenameDocuments returned error: %v", err)
	}

	assertRenamedFilenames(t, renamed, []string{"INV-2026-001.pdf", "INV-2026-002.pdf"})
	assertExists(t, filepath.Join(root, "Finance", "Invoices", "INV-2026-001.pdf"))
	assertExists(t, filepath.Join(root, "Finance", "Invoices", "INV-2026-002.pdf"))
	assertMissing(t, filepath.Join(root, "Finance", "Invoices", "invoice_a.pdf"))
	assertMissing(t, filepath.Join(root, "Finance", "Invoices", "invoice_b.pdf"))
	assertStatistics(t, stats, []RenameStatistics{
		{Category: "Invoices", Planned: 2, Renamed: 2},
	})
}

func TestRenameDocumentsPreservesOriginalExtension(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "Operations", "Shipping", "order_1.PDF"), "order")

	renamed, stats, err := RenameDocuments([]scanner.RawDocument{
		document("ShippingOrders", "raw/order_1.PDF", "order_1.PDF"),
	}, Options{RepositoryRoot: root, Year: 2026})
	if err != nil {
		t.Fatalf("RenameDocuments returned error: %v", err)
	}

	assertRenamedFilenames(t, renamed, []string{"SHIP-2026-001.PDF"})
	assertExists(t, filepath.Join(root, "Operations", "Shipping", "SHIP-2026-001.PDF"))
	assertStatistics(t, stats, []RenameStatistics{
		{Category: "ShippingOrders", Planned: 1, Renamed: 1},
	})
}

func TestRenameDocumentsDoesNotModifyOriginalSourcePDF(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	sourcePath := filepath.Join(root, "raw", "purchase_order.pdf")
	writeFile(t, sourcePath, "source")
	writeFile(t, filepath.Join(root, "Finance", "Purchase Orders", "purchase_order.pdf"), "copied")

	_, _, err := RenameDocuments([]scanner.RawDocument{
		document("PurchaseOrders", "raw/purchase_order.pdf", "purchase_order.pdf"),
	}, Options{RepositoryRoot: root, Year: 2026})
	if err != nil {
		t.Fatalf("RenameDocuments returned error: %v", err)
	}

	if got := readFile(t, sourcePath); got != "source" {
		t.Fatalf("source content = %q, want source", got)
	}
	assertExists(t, filepath.Join(root, "Finance", "Purchase Orders", "PO-2026-001.pdf"))
}

func TestRenameDocumentsIsIdempotent(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "Operations", "Inventory", "stock.pdf"), "stock")
	documents := []scanner.RawDocument{
		document("InventoryReports", "raw/stock.pdf", "stock.pdf"),
	}

	_, firstStats, err := RenameDocuments(documents, Options{RepositoryRoot: root, Year: 2026})
	if err != nil {
		t.Fatalf("first RenameDocuments returned error: %v", err)
	}
	renamed, secondStats, err := RenameDocuments(documents, Options{RepositoryRoot: root, Year: 2026})
	if err != nil {
		t.Fatalf("second RenameDocuments returned error: %v", err)
	}

	if len(renamed) != 0 {
		t.Fatalf("second renamed = %d, want 0", len(renamed))
	}
	assertStatistics(t, firstStats, []RenameStatistics{
		{Category: "InventoryReports", Planned: 1, Renamed: 1},
	})
	assertStatistics(t, secondStats, []RenameStatistics{
		{Category: "InventoryReports", Planned: 1, SkippedAlreadyNamed: 1},
	})
	assertExists(t, filepath.Join(root, "Operations", "Inventory", "INVREP-2026-001.pdf"))
}

func TestRenameDocumentsSkipsExistingTargetWithoutCreatingDuplicate(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "Finance", "Invoices", "invoice.pdf"), "copied")
	writeFile(t, filepath.Join(root, "Finance", "Invoices", "INV-2026-001.pdf"), "already renamed")

	renamed, stats, err := RenameDocuments([]scanner.RawDocument{
		document("Invoices", "raw/invoice.pdf", "invoice.pdf"),
	}, Options{RepositoryRoot: root, Year: 2026})
	if err != nil {
		t.Fatalf("RenameDocuments returned error: %v", err)
	}

	if len(renamed) != 0 {
		t.Fatalf("renamed = %d, want 0", len(renamed))
	}
	if got := readFile(t, filepath.Join(root, "Finance", "Invoices", "INV-2026-001.pdf")); got != "already renamed" {
		t.Fatalf("existing target content = %q, want already renamed", got)
	}
	assertStatistics(t, stats, []RenameStatistics{
		{Category: "Invoices", Planned: 1, SkippedExistingTarget: 1},
	})
}

func TestRenameDocumentsReportsMissingCopiedFile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	_, _, err := RenameDocuments([]scanner.RawDocument{
		document("Invoices", "raw/invoice.pdf", "invoice.pdf"),
	}, Options{RepositoryRoot: root, Year: 2026})
	if err == nil {
		t.Fatal("RenameDocuments succeeded with a missing copied file")
	}
}

func TestDocumentsNeedingCopySkipsAlreadyRenamedTargets(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "Finance", "Invoices", "INV-2026-001.pdf"), "renamed")

	pending, err := DocumentsNeedingCopy([]scanner.RawDocument{
		document("Invoices", "raw/invoice.pdf", "invoice.pdf"),
	}, Options{RepositoryRoot: root, Year: 2026})
	if err != nil {
		t.Fatalf("DocumentsNeedingCopy returned error: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("pending = %d, want 0", len(pending))
	}
}

func document(category, relativePath, filename string) scanner.RawDocument {
	return scanner.RawDocument{
		Path:         filepath.Join("/source", relativePath),
		Filename:     filename,
		RelativePath: relativePath,
		Category:     category,
		Extension:    filepath.Ext(filename),
	}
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

func assertExists(t *testing.T, path string) {
	t.Helper()

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected %s to exist: %v", path, err)
	}
}

func assertMissing(t *testing.T, path string) {
	t.Helper()

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be missing, stat err = %v", path, err)
	}
}

func assertRenamedFilenames(t *testing.T, renamed []RenamedDocument, want []string) {
	t.Helper()

	got := make([]string, 0, len(renamed))
	for _, document := range renamed {
		got = append(got, document.NewFilename)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("renamed filenames = %#v, want %#v", got, want)
	}
}

func assertStatistics(t *testing.T, got, want []RenameStatistics) {
	t.Helper()

	if !slices.Equal(got, want) {
		t.Fatalf("statistics = %#v, want %#v", got, want)
	}
}
