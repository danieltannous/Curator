package renamer

import (
	"errors"
	"fmt"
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

type categoryNaming struct {
	destinationDir string
	prefix         string
}

var namingByCategory = map[string]categoryNaming{
	"Invoices": {
		destinationDir: invoicesDestination,
		prefix:         "INV",
	},
	"PurchaseOrders": {
		destinationDir: purchaseOrdersDestination,
		prefix:         "PO",
	},
	"ShippingOrders": {
		destinationDir: shippingOrdersDestination,
		prefix:         "SHIP",
	},
	"InventoryReports": {
		destinationDir: inventoryReportsDestination,
		prefix:         "INVREP",
	},
}

// Options controls deterministic destination filename generation.
type Options struct {
	RepositoryRoot string
	Year           int
}

// RenamedDocument describes one copied document renamed in place.
type RenamedDocument struct {
	Category    string
	OldPath     string
	NewPath     string
	OldFilename string
	NewFilename string
}

// RenameStatistics describes rename results for a category.
type RenameStatistics struct {
	Category              string
	Planned               int
	Renamed               int
	SkippedAlreadyNamed   int
	SkippedExistingTarget int
}

// PlannedDocument describes the deterministic final location for a selected document.
type PlannedDocument struct {
	Category         string
	OriginalPath     string
	OriginalFilename string
	CuratedPath      string
	CuratedFilename  string
}

// PlanDocuments returns the deterministic renamed destination for selected documents.
func PlanDocuments(documents []scanner.RawDocument, opts Options) ([]PlannedDocument, error) {
	repositoryRoot, err := validateRepositoryRoot(opts.RepositoryRoot)
	if err != nil {
		return nil, err
	}
	if opts.Year < 1900 || opts.Year > 9999 {
		return nil, fmt.Errorf("year must be a four-digit year, got %d", opts.Year)
	}

	grouped, categories := groupDocuments(documents)
	planned := make([]PlannedDocument, 0, len(documents))

	for _, category := range categories {
		naming, ok := namingByCategory[category]
		if !ok {
			return nil, fmt.Errorf("no renaming rule for category %q", category)
		}

		categoryDocuments := grouped[category]
		sortDocuments(categoryDocuments)

		for i, document := range categoryDocuments {
			oldFilename, err := copiedFilename(document)
			if err != nil {
				return nil, err
			}
			newFilename := targetFilename(naming, opts.Year, i+1, oldFilename)
			planned = append(planned, PlannedDocument{
				Category:         document.Category,
				OriginalPath:     document.Path,
				OriginalFilename: oldFilename,
				CuratedPath:      filepath.Join(repositoryRoot, filepath.FromSlash(naming.destinationDir), newFilename),
				CuratedFilename:  newFilename,
			})
		}
	}

	return planned, nil
}

// DocumentsNeedingCopy returns documents whose deterministic renamed target is not present yet.
func DocumentsNeedingCopy(documents []scanner.RawDocument, opts Options) ([]scanner.RawDocument, error) {
	repositoryRoot, err := validateRepositoryRoot(opts.RepositoryRoot)
	if err != nil {
		return nil, err
	}
	if opts.Year < 1900 || opts.Year > 9999 {
		return nil, fmt.Errorf("year must be a four-digit year, got %d", opts.Year)
	}

	grouped, categories := groupDocuments(documents)
	pending := make([]scanner.RawDocument, 0, len(documents))

	for _, category := range categories {
		naming, ok := namingByCategory[category]
		if !ok {
			return nil, fmt.Errorf("no renaming rule for category %q", category)
		}

		categoryDocuments := grouped[category]
		sortDocuments(categoryDocuments)

		for i, document := range categoryDocuments {
			oldFilename, err := copiedFilename(document)
			if err != nil {
				return nil, err
			}

			targetPath := filepath.Join(
				repositoryRoot,
				filepath.FromSlash(naming.destinationDir),
				targetFilename(naming, opts.Year, i+1, oldFilename),
			)
			if _, err := os.Stat(targetPath); err == nil {
				continue
			} else if !errors.Is(err, os.ErrNotExist) {
				return nil, fmt.Errorf("stat target file %q: %w", targetPath, err)
			}

			pending = append(pending, document)
		}
	}

	return pending, nil
}

// RenameDocuments renames copied documents in the Atlas destination folders.
func RenameDocuments(documents []scanner.RawDocument, opts Options) ([]RenamedDocument, []RenameStatistics, error) {
	repositoryRoot, err := validateRepositoryRoot(opts.RepositoryRoot)
	if err != nil {
		return nil, nil, err
	}
	if opts.Year < 1900 || opts.Year > 9999 {
		return nil, nil, fmt.Errorf("year must be a four-digit year, got %d", opts.Year)
	}

	grouped, categories := groupDocuments(documents)
	renamed := make([]RenamedDocument, 0, len(documents))
	statistics := make([]RenameStatistics, 0, len(categories))

	for _, category := range categories {
		naming, ok := namingByCategory[category]
		if !ok {
			return nil, nil, fmt.Errorf("no renaming rule for category %q", category)
		}

		categoryDocuments := grouped[category]
		sortDocuments(categoryDocuments)

		stats := RenameStatistics{
			Category: category,
			Planned:  len(categoryDocuments),
		}

		for i, document := range categoryDocuments {
			result, status, err := renameDocument(repositoryRoot, opts.Year, naming, i+1, document)
			if err != nil {
				return nil, nil, fmt.Errorf("rename %s document %q: %w", category, document.Filename, err)
			}

			switch status {
			case renameStatusRenamed:
				stats.Renamed++
				renamed = append(renamed, result)
			case renameStatusAlreadyNamed:
				stats.SkippedAlreadyNamed++
			case renameStatusExistingTarget:
				stats.SkippedExistingTarget++
			}
		}

		statistics = append(statistics, stats)
	}

	return renamed, statistics, nil
}

type renameStatus int

const (
	renameStatusRenamed renameStatus = iota
	renameStatusAlreadyNamed
	renameStatusExistingTarget
)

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

func groupDocuments(documents []scanner.RawDocument) (map[string][]scanner.RawDocument, []string) {
	grouped := make(map[string][]scanner.RawDocument)
	for _, document := range documents {
		grouped[document.Category] = append(grouped[document.Category], document)
	}

	categories := make([]string, 0, len(grouped))
	for category := range grouped {
		categories = append(categories, category)
	}
	slices.Sort(categories)

	return grouped, categories
}

func sortDocuments(documents []scanner.RawDocument) {
	slices.SortFunc(documents, func(a, b scanner.RawDocument) int {
		if a.RelativePath != b.RelativePath {
			return strings.Compare(a.RelativePath, b.RelativePath)
		}
		return strings.Compare(a.Path, b.Path)
	})
}

func renameDocument(repositoryRoot string, year int, naming categoryNaming, sequence int, document scanner.RawDocument) (RenamedDocument, renameStatus, error) {
	oldFilename, err := copiedFilename(document)
	if err != nil {
		return RenamedDocument{}, 0, err
	}

	newFilename := targetFilename(naming, year, sequence, oldFilename)
	destinationDir := filepath.Join(repositoryRoot, filepath.FromSlash(naming.destinationDir))
	oldPath := filepath.Join(destinationDir, oldFilename)
	newPath := filepath.Join(destinationDir, newFilename)

	result := RenamedDocument{
		Category:    document.Category,
		OldPath:     oldPath,
		NewPath:     newPath,
		OldFilename: oldFilename,
		NewFilename: newFilename,
	}

	if oldPath == newPath {
		if _, err := os.Stat(oldPath); err != nil {
			return RenamedDocument{}, 0, fmt.Errorf("stat copied file %q: %w", oldPath, err)
		}
		return result, renameStatusAlreadyNamed, nil
	}

	if _, err := os.Stat(newPath); err == nil {
		_, oldErr := os.Stat(oldPath)
		if errors.Is(oldErr, os.ErrNotExist) {
			return result, renameStatusAlreadyNamed, nil
		}
		if oldErr != nil {
			return RenamedDocument{}, 0, fmt.Errorf("stat copied file %q: %w", oldPath, oldErr)
		}
		return result, renameStatusExistingTarget, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return RenamedDocument{}, 0, fmt.Errorf("stat target file %q: %w", newPath, err)
	}

	if _, err := os.Stat(oldPath); err != nil {
		return RenamedDocument{}, 0, fmt.Errorf("stat copied file %q: %w", oldPath, err)
	}

	if err := os.Rename(oldPath, newPath); err != nil {
		return RenamedDocument{}, 0, fmt.Errorf("rename %q to %q: %w", oldPath, newPath, err)
	}

	return result, renameStatusRenamed, nil
}

func targetFilename(naming categoryNaming, year, sequence int, oldFilename string) string {
	return fmt.Sprintf("%s-%d-%03d%s", naming.prefix, year, sequence, filepath.Ext(oldFilename))
}

func copiedFilename(document scanner.RawDocument) (string, error) {
	filename := strings.TrimSpace(document.Filename)
	if filename == "" {
		return "", fmt.Errorf("document %q has an empty filename", document.Path)
	}
	if filepath.Base(filename) != filename || strings.ContainsAny(filename, `/\`) {
		return "", fmt.Errorf("document filename %q must not contain path separators", filename)
	}
	return filename, nil
}
