package scanner

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestScanFindsSupportedDocumentsAndDetectsCategories(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	files := []string{
		filepath.Join("archive", "CompanyDocuments", "invoices", "invoice_1001.pdf"),
		filepath.Join("archive", "CompanyDocuments", "PurchaseOrders", "purchase_orders_1001.PDF"),
		filepath.Join("archive", "CompanyDocuments", "Shipping orders", "order_1001.pdf"),
		filepath.Join("archive", "CompanyDocuments", "Inventory Report", "monthly", "StockReport_2026-01.pdf"),
		filepath.Join("archive", "CompanyDocuments", "notes", "README.txt"),
	}

	for _, name := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("create dir for %s: %v", name, err)
		}
		if err := os.WriteFile(path, []byte("fixture"), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	documents, err := Scan(context.Background(), Options{
		Root:                root,
		SupportedExtensions: []string{".pdf"},
		CategoryAliases: map[string][]string{
			"Invoices":         {"invoice", "invoices"},
			"PurchaseOrders":   {"purchase orders", "purchaseorders"},
			"ShippingOrders":   {"shipping orders"},
			"InventoryReports": {"inventory report", "stockreport"},
		},
	})
	if err != nil {
		t.Fatalf("Scan returned error: %v", err)
	}

	if len(documents) != 4 {
		t.Fatalf("documents = %d, want 4", len(documents))
	}

	for _, document := range documents {
		if document.Filename == "" {
			t.Fatal("document filename is empty")
		}
		if document.Extension != ".pdf" {
			t.Fatalf("document extension = %q, want .pdf", document.Extension)
		}
		if document.RelativePath == "" {
			t.Fatal("document relative path is empty")
		}
		if document.SizeBytes != int64(len("fixture")) {
			t.Fatalf("document size = %d, want %d", document.SizeBytes, len("fixture"))
		}
	}

	stats := NewStatistics(documents)
	if stats.TotalDocuments != 4 {
		t.Fatalf("total documents = %d, want 4", stats.TotalDocuments)
	}

	for category, want := range map[string]int{
		"Invoices":         1,
		"PurchaseOrders":   1,
		"ShippingOrders":   1,
		"InventoryReports": 1,
	} {
		if got := stats.Count(category); got != want {
			t.Fatalf("stats.Count(%s) = %d, want %d", category, got, want)
		}
	}
}

func TestScanRejectsMissingRoot(t *testing.T) {
	t.Parallel()

	_, err := Scan(context.Background(), Options{
		Root:                filepath.Join(t.TempDir(), "missing"),
		SupportedExtensions: []string{".pdf"},
	})
	if err == nil {
		t.Fatal("Scan succeeded with a missing root")
	}
}
