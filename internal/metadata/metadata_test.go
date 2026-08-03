package metadata

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"atlas-curator/internal/renamer"
)

func TestGenerateCreatesMetadata(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	pdfPath := writePDF(t, root, "Finance/Invoices/INV-2026-001.pdf", "invoice data")
	planned := plannedDocument(root, "Invoices", "invoice.pdf", "INV-2026-001.pdf", pdfPath)

	results, stats, err := Generate([]renamer.PlannedDocument{planned})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	metadataPath := filepath.Join(root, "Finance", "Invoices", "INV-2026-001.json")
	if len(results) != 1 || results[0].MetadataPath != metadataPath || !results[0].Generated {
		t.Fatalf("results = %#v, want generated %q", results, metadataPath)
	}
	assertStatistics(t, stats, Statistics{Planned: 1, Generated: 1})

	record := readMetadata(t, metadataPath)
	if record.DocumentID != "INV-2026-001" ||
		record.DocumentType != "Invoices" ||
		record.Category != "Invoices" ||
		record.OriginalFilename != "invoice.pdf" ||
		record.CuratedFilename != "INV-2026-001.pdf" ||
		record.SourcePath != planned.OriginalPath ||
		record.CuratedPath != planned.CuratedPath ||
		record.FileSizeBytes != int64(len("invoice data")) ||
		record.PipelineVersion != "v1" {
		t.Fatalf("unexpected metadata record: %#v", record)
	}
}

func TestGenerateComputesChecksum(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	content := "purchase order data"
	pdfPath := writePDF(t, root, "Finance/Purchase Orders/PO-2026-001.pdf", content)
	planned := plannedDocument(root, "PurchaseOrders", "purchase_order.pdf", "PO-2026-001.pdf", pdfPath)

	if _, _, err := Generate([]renamer.PlannedDocument{planned}); err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	record := readMetadata(t, filepath.Join(root, "Finance", "Purchase Orders", "PO-2026-001.json"))
	sum := sha256.Sum256([]byte(content))
	want := hex.EncodeToString(sum[:])
	if record.SHA256 != want {
		t.Fatalf("sha256 = %q, want %q", record.SHA256, want)
	}
}

func TestGenerateIsDeterministic(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	pdfPath := writePDF(t, root, "Operations/Shipping/SHIP-2026-001.pdf", "shipping data")
	planned := plannedDocument(root, "ShippingOrders", "order.pdf", "SHIP-2026-001.pdf", pdfPath)

	if _, _, err := Generate([]renamer.PlannedDocument{planned}); err != nil {
		t.Fatalf("first Generate returned error: %v", err)
	}
	metadataPath := filepath.Join(root, "Operations", "Shipping", "SHIP-2026-001.json")
	first := readFile(t, metadataPath)

	if _, _, err := Generate([]renamer.PlannedDocument{planned}); err != nil {
		t.Fatalf("second Generate returned error: %v", err)
	}
	second := readFile(t, metadataPath)

	if !slices.Equal(first, second) {
		t.Fatal("metadata changed between identical generation runs")
	}
}

func TestGenerateWritesValidJSON(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	pdfPath := writePDF(t, root, "Operations/Inventory/INVREP-2026-001.pdf", "inventory data")
	planned := plannedDocument(root, "InventoryReports", "stock.pdf", "INVREP-2026-001.pdf", pdfPath)

	if _, _, err := Generate([]renamer.PlannedDocument{planned}); err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	metadataPath := filepath.Join(root, "Operations", "Inventory", "INVREP-2026-001.json")
	var record DocumentMetadata
	if err := json.Unmarshal(readFile(t, metadataPath), &record); err != nil {
		t.Fatalf("metadata is invalid JSON: %v", err)
	}
}

func TestGenerateSkipsExistingMatchingMetadata(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	pdfPath := writePDF(t, root, "Finance/Invoices/INV-2026-001.pdf", "invoice data")
	planned := plannedDocument(root, "Invoices", "invoice.pdf", "INV-2026-001.pdf", pdfPath)

	if _, _, err := Generate([]renamer.PlannedDocument{planned}); err != nil {
		t.Fatalf("first Generate returned error: %v", err)
	}
	metadataPath := filepath.Join(root, "Finance", "Invoices", "INV-2026-001.json")
	first := readFile(t, metadataPath)

	results, stats, err := Generate([]renamer.PlannedDocument{planned})
	if err != nil {
		t.Fatalf("second Generate returned error: %v", err)
	}
	second := readFile(t, metadataPath)

	if len(results) != 1 || results[0].Generated {
		t.Fatalf("results = %#v, want skipped existing", results)
	}
	assertStatistics(t, stats, Statistics{Planned: 1, SkippedExisting: 1})
	if !slices.Equal(first, second) {
		t.Fatal("metadata changed during skip")
	}
}

func TestGenerateRegeneratesWhenPDFChanges(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	pdfPath := writePDF(t, root, "Finance/Invoices/INV-2026-001.pdf", "old")
	planned := plannedDocument(root, "Invoices", "invoice.pdf", "INV-2026-001.pdf", pdfPath)

	if _, _, err := Generate([]renamer.PlannedDocument{planned}); err != nil {
		t.Fatalf("first Generate returned error: %v", err)
	}

	writePDF(t, root, "Finance/Invoices/INV-2026-001.pdf", "new content")
	_, stats, err := Generate([]renamer.PlannedDocument{planned})
	if err != nil {
		t.Fatalf("second Generate returned error: %v", err)
	}

	assertStatistics(t, stats, Statistics{Planned: 1, Generated: 1})
	record := readMetadata(t, filepath.Join(root, "Finance", "Invoices", "INV-2026-001.json"))
	if record.FileSizeBytes != int64(len("new content")) {
		t.Fatalf("file size = %d, want %d", record.FileSizeBytes, len("new content"))
	}
}

func plannedDocument(root, category, originalFilename, curatedFilename, curatedPath string) renamer.PlannedDocument {
	return renamer.PlannedDocument{
		Category:         category,
		OriginalPath:     filepath.Join(root, "raw", originalFilename),
		OriginalFilename: originalFilename,
		CuratedPath:      curatedPath,
		CuratedFilename:  curatedFilename,
	}
}

func writePDF(t *testing.T, root, relativePath, content string) string {
	t.Helper()

	path := filepath.Join(root, filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}

	modTime := time.Date(2026, 7, 10, 1, 0, 0, 0, time.UTC)
	if err := os.Chtimes(path, modTime, modTime); err != nil {
		t.Fatalf("set times for %s: %v", path, err)
	}

	return path
}

func readMetadata(t *testing.T, path string) DocumentMetadata {
	t.Helper()

	var record DocumentMetadata
	if err := json.Unmarshal(readFile(t, path), &record); err != nil {
		t.Fatalf("decode metadata %s: %v", path, err)
	}
	return record
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return content
}

func assertStatistics(t *testing.T, got, want Statistics) {
	t.Helper()

	if got != want {
		t.Fatalf("statistics = %#v, want %#v", got, want)
	}
}
