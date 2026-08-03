package selector

import (
	"path"
	"slices"
	"testing"

	"github.com/danieltannous/curator/internal/scanner"
)

func TestSelectByCategoryEmptyInput(t *testing.T) {
	t.Parallel()

	selected, stats, err := SelectByCategory(nil, map[string]int{
		"Invoices": 3,
	}, AlphabeticalStrategy{})
	if err != nil {
		t.Fatalf("SelectByCategory returned error: %v", err)
	}
	if len(selected) != 0 {
		t.Fatalf("selected = %d, want 0", len(selected))
	}
	assertStatistics(t, stats, []SelectionStatistics{
		{Category: "Invoices", Available: 0, Selected: 0, Ignored: 0},
	})
}

func TestSelectByCategoryExactLimit(t *testing.T) {
	t.Parallel()

	documents := []scanner.RawDocument{
		document("Invoices", "invoices/B.pdf"),
		document("Invoices", "invoices/A.pdf"),
	}

	selected, stats, err := SelectByCategory(documents, map[string]int{
		"Invoices": 2,
	}, AlphabeticalStrategy{})
	if err != nil {
		t.Fatalf("SelectByCategory returned error: %v", err)
	}
	assertRelativePaths(t, selected, []string{"invoices/A.pdf", "invoices/B.pdf"})
	assertStatistics(t, stats, []SelectionStatistics{
		{Category: "Invoices", Available: 2, Selected: 2, Ignored: 0},
	})
}

func TestSelectByCategoryLimitLargerThanAvailable(t *testing.T) {
	t.Parallel()

	documents := []scanner.RawDocument{
		document("ShippingOrders", "shipping/order-002.pdf"),
		document("ShippingOrders", "shipping/order-001.pdf"),
	}

	selected, stats, err := SelectByCategory(documents, map[string]int{
		"ShippingOrders": 5,
	}, AlphabeticalStrategy{})
	if err != nil {
		t.Fatalf("SelectByCategory returned error: %v", err)
	}
	assertRelativePaths(t, selected, []string{"shipping/order-001.pdf", "shipping/order-002.pdf"})
	assertStatistics(t, stats, []SelectionStatistics{
		{Category: "ShippingOrders", Available: 2, Selected: 2, Ignored: 0},
	})
}

func TestAlphabeticalStrategyDeterministicOutput(t *testing.T) {
	t.Parallel()

	documents := []scanner.RawDocument{
		document("InventoryReports", "reports/C.pdf"),
		document("InventoryReports", "reports/A.pdf"),
		document("InventoryReports", "reports/B.pdf"),
	}

	first, err := (AlphabeticalStrategy{}).Select(documents, 2)
	if err != nil {
		t.Fatalf("Select returned error: %v", err)
	}
	second, err := (AlphabeticalStrategy{}).Select(documents, 2)
	if err != nil {
		t.Fatalf("Select returned error: %v", err)
	}

	assertRelativePaths(t, first, []string{"reports/A.pdf", "reports/B.pdf"})
	assertRelativePaths(t, second, []string{"reports/A.pdf", "reports/B.pdf"})
}

func TestSelectByCategoryDuplicateFilenames(t *testing.T) {
	t.Parallel()

	documents := []scanner.RawDocument{
		document("PurchaseOrders", "north/order.pdf"),
		document("PurchaseOrders", "south/order.pdf"),
		document("PurchaseOrders", "west/order.pdf"),
	}

	selected, stats, err := SelectByCategory(documents, map[string]int{
		"PurchaseOrders": 2,
	}, AlphabeticalStrategy{})
	if err != nil {
		t.Fatalf("SelectByCategory returned error: %v", err)
	}
	assertRelativePaths(t, selected, []string{"north/order.pdf", "south/order.pdf"})
	assertStatistics(t, stats, []SelectionStatistics{
		{Category: "PurchaseOrders", Available: 3, Selected: 2, Ignored: 1},
	})
}

func TestAlphabeticalStrategyDoesNotModifyInput(t *testing.T) {
	t.Parallel()

	documents := []scanner.RawDocument{
		document("Invoices", "z.pdf"),
		document("Invoices", "a.pdf"),
	}

	_, err := (AlphabeticalStrategy{}).Select(documents, 1)
	if err != nil {
		t.Fatalf("Select returned error: %v", err)
	}
	assertRelativePaths(t, documents, []string{"z.pdf", "a.pdf"})
}

func TestSelectByCategoryReturnsStatisticsForAllCategories(t *testing.T) {
	t.Parallel()

	documents := []scanner.RawDocument{
		document("Invoices", "invoices/A.pdf"),
		document("Uncategorized", "unknown/A.pdf"),
	}

	selected, stats, err := SelectByCategory(documents, map[string]int{
		"Invoices":       1,
		"ShippingOrders": 4,
	}, AlphabeticalStrategy{})
	if err != nil {
		t.Fatalf("SelectByCategory returned error: %v", err)
	}
	assertRelativePaths(t, selected, []string{"invoices/A.pdf"})
	assertStatistics(t, stats, []SelectionStatistics{
		{Category: "Invoices", Available: 1, Selected: 1, Ignored: 0},
		{Category: "ShippingOrders", Available: 0, Selected: 0, Ignored: 0},
		{Category: "Uncategorized", Available: 1, Selected: 0, Ignored: 1},
	})
}

func document(category, relativePath string) scanner.RawDocument {
	return scanner.RawDocument{
		Path:         "/fixtures/" + relativePath,
		Filename:     path.Base(relativePath),
		RelativePath: relativePath,
		Category:     category,
		Extension:    ".pdf",
	}
}

func assertRelativePaths(t *testing.T, documents []scanner.RawDocument, want []string) {
	t.Helper()

	got := make([]string, 0, len(documents))
	for _, document := range documents {
		got = append(got, document.RelativePath)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("relative paths = %#v, want %#v", got, want)
	}
}

func assertStatistics(t *testing.T, got, want []SelectionStatistics) {
	t.Helper()

	if !slices.Equal(got, want) {
		t.Fatalf("statistics = %#v, want %#v", got, want)
	}
}
