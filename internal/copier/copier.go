package copier

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"atlas-curator/internal/scanner"
)

const (
	invoicesDestination         = "Finance/Invoices"
	purchaseOrdersDestination   = "Finance/Purchase Orders"
	shippingOrdersDestination   = "Operations/Shipping"
	inventoryReportsDestination = "Operations/Inventory"
)

var destinationDirectories = map[string]string{
	"Invoices":         invoicesDestination,
	"PurchaseOrders":   purchaseOrdersDestination,
	"ShippingOrders":   shippingOrdersDestination,
	"InventoryReports": inventoryReportsDestination,
}

// Options controls document copy behavior.
type Options struct {
	RepositoryRoot string
	Overwrite      bool
}

// CopiedDocument describes one selected document copied into the Atlas tree.
type CopiedDocument struct {
	Category        string
	Filename        string
	SourcePath      string
	DestinationPath string
	Overwritten     bool
}

// CopyStatistics describes copy results for a category.
type CopyStatistics struct {
	Category        string
	Selected        int
	Copied          int
	SkippedExisting int
	Overwritten     int
}

// CopyDocuments copies selected documents into the Atlas folder structure.
func CopyDocuments(documents []scanner.RawDocument, opts Options) ([]CopiedDocument, []CopyStatistics, error) {
	repositoryRoot, err := validateRepositoryRoot(opts.RepositoryRoot)
	if err != nil {
		return nil, nil, err
	}

	statsByCategory := make(map[string]CopyStatistics)
	copied := make([]CopiedDocument, 0, len(documents))

	for _, document := range documents {
		stats := statsByCategory[document.Category]
		stats.Category = document.Category
		stats.Selected++

		destinationPath, err := destinationPath(repositoryRoot, document)
		if err != nil {
			return nil, nil, err
		}

		didCopy, overwritten, err := copyDocument(document.Path, destinationPath, opts.Overwrite)
		if err != nil {
			return nil, nil, fmt.Errorf("copy %q to %q: %w", document.Path, destinationPath, err)
		}
		if !didCopy {
			stats.SkippedExisting++
			statsByCategory[document.Category] = stats
			continue
		}

		stats.Copied++
		if overwritten {
			stats.Overwritten++
		}
		statsByCategory[document.Category] = stats

		copied = append(copied, CopiedDocument{
			Category:        document.Category,
			Filename:        document.Filename,
			SourcePath:      document.Path,
			DestinationPath: destinationPath,
			Overwritten:     overwritten,
		})
	}

	return copied, copyStatistics(statsByCategory), nil
}

func validateRepositoryRoot(repositoryRoot string) (string, error) {
	if strings.TrimSpace(repositoryRoot) == "" {
		return "", errors.New("repository root is required")
	}

	resolved, err := filepath.Abs(repositoryRoot)
	if err != nil {
		return "", fmt.Errorf("resolve repository root: %w", err)
	}

	info, err := os.Stat(resolved)
	if err != nil {
		return "", fmt.Errorf("stat repository root %q: %w", resolved, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("repository root %q is not a directory", resolved)
	}

	return resolved, nil
}

func destinationPath(repositoryRoot string, document scanner.RawDocument) (string, error) {
	destinationDir, ok := destinationDirectories[document.Category]
	if !ok {
		return "", fmt.Errorf("no destination mapping for category %q", document.Category)
	}
	if strings.TrimSpace(document.Filename) == "" {
		return "", fmt.Errorf("document %q has an empty filename", document.Path)
	}
	if filepath.Base(document.Filename) != document.Filename {
		return "", fmt.Errorf("document filename %q must not contain path separators", document.Filename)
	}

	return filepath.Join(repositoryRoot, filepath.FromSlash(destinationDir), document.Filename), nil
}

func copyDocument(sourcePath, destinationPath string, overwrite bool) (bool, bool, error) {
	source, err := os.Open(sourcePath)
	if err != nil {
		return false, false, fmt.Errorf("open source: %w", err)
	}
	defer source.Close()

	if err := os.MkdirAll(filepath.Dir(destinationPath), 0o755); err != nil {
		return false, false, fmt.Errorf("create destination directory: %w", err)
	}

	overwritten := false
	if _, err := os.Stat(destinationPath); err == nil {
		if !overwrite {
			return false, false, nil
		}
		overwritten = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, false, fmt.Errorf("stat destination: %w", err)
	}

	destination, err := os.Create(destinationPath)
	if err != nil {
		return false, false, fmt.Errorf("create destination: %w", err)
	}
	defer destination.Close()

	if _, err := io.Copy(destination, source); err != nil {
		return false, false, fmt.Errorf("write destination: %w", err)
	}

	return true, overwritten, nil
}

func copyStatistics(statsByCategory map[string]CopyStatistics) []CopyStatistics {
	categories := make([]string, 0, len(statsByCategory))
	for category := range statsByCategory {
		categories = append(categories, category)
	}
	slices.Sort(categories)

	stats := make([]CopyStatistics, 0, len(categories))
	for _, category := range categories {
		stats = append(stats, statsByCategory[category])
	}

	return stats
}
