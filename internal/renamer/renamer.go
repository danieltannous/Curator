// Package renamer gives copied files deterministic, collection-specific names.
package renamer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/danieltannous/curator/internal/scanner"
)

// Rule defines a curated collection's output directory and filename prefix.
type Rule struct {
	Destination string
	Prefix      string
}

// Options controls deterministic destination filename generation.
type Options struct {
	OutputRoot string
	Year       int
	Rules      map[string]Rule
}

type RenamedDocument struct {
	Category    string
	OldPath     string
	NewPath     string
	OldFilename string
	NewFilename string
}

type RenameStatistics struct {
	Category              string
	Planned               int
	Renamed               int
	SkippedAlreadyNamed   int
	SkippedExistingTarget int
}

// PlannedDocument describes the final location of one selected source file.
type PlannedDocument struct {
	Category         string
	OriginalPath     string
	OriginalFilename string
	CuratedPath      string
	CuratedFilename  string
}

func PlanDocuments(documents []scanner.RawDocument, opts Options) ([]PlannedDocument, error) {
	root, err := validateOptions(opts)
	if err != nil {
		return nil, err
	}
	groups, categories := groupDocuments(documents)
	planned := make([]PlannedDocument, 0, len(documents))
	for _, category := range categories {
		rule := opts.Rules[category]
		sortDocuments(groups[category])
		for index, document := range groups[category] {
			filename, err := copiedFilename(document)
			if err != nil {
				return nil, err
			}
			curated := targetFilename(rule.Prefix, opts.Year, index+1, filename)
			planned = append(planned, PlannedDocument{Category: category, OriginalPath: document.Path, OriginalFilename: filename, CuratedFilename: curated, CuratedPath: filepath.Join(root, filepath.FromSlash(rule.Destination), curated)})
		}
	}
	return planned, nil
}

// DocumentsNeedingCopy returns sources whose deterministic curated target does not exist.
func DocumentsNeedingCopy(documents []scanner.RawDocument, opts Options) ([]scanner.RawDocument, error) {
	planned, err := PlanDocuments(documents, opts)
	if err != nil {
		return nil, err
	}
	pending := make([]scanner.RawDocument, 0, len(documents))
	bySource := make(map[string]scanner.RawDocument, len(documents))
	for _, document := range documents {
		bySource[document.Path] = document
	}
	for _, document := range planned {
		if _, err := os.Stat(document.CuratedPath); err == nil {
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("stat target file %q: %w", document.CuratedPath, err)
		}
		pending = append(pending, bySource[document.OriginalPath])
	}
	return pending, nil
}

// RenameDocuments renames copied files in place without touching source files.
func RenameDocuments(documents []scanner.RawDocument, opts Options) ([]RenamedDocument, []RenameStatistics, error) {
	planned, err := PlanDocuments(documents, opts)
	if err != nil {
		return nil, nil, err
	}
	root, _ := filepath.Abs(opts.OutputRoot)
	stats := make(map[string]RenameStatistics)
	renamed := make([]RenamedDocument, 0, len(planned))
	for _, document := range planned {
		stat := stats[document.Category]
		stat.Category = document.Category
		stat.Planned++
		oldPath := filepath.Join(root, filepath.FromSlash(opts.Rules[document.Category].Destination), document.OriginalFilename)
		result := RenamedDocument{Category: document.Category, OldPath: oldPath, NewPath: document.CuratedPath, OldFilename: document.OriginalFilename, NewFilename: document.CuratedFilename}
		if oldPath == document.CuratedPath {
			if _, err := os.Stat(oldPath); err != nil {
				return nil, nil, fmt.Errorf("stat curated file %q: %w", oldPath, err)
			}
			stat.SkippedAlreadyNamed++
			stats[document.Category] = stat
			continue
		}
		if _, err := os.Stat(document.CuratedPath); err == nil {
			if _, oldErr := os.Stat(oldPath); errors.Is(oldErr, os.ErrNotExist) {
				stat.SkippedAlreadyNamed++
			} else if oldErr != nil {
				return nil, nil, fmt.Errorf("stat copied file %q: %w", oldPath, oldErr)
			} else {
				stat.SkippedExistingTarget++
			}
			stats[document.Category] = stat
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, nil, fmt.Errorf("stat target file %q: %w", document.CuratedPath, err)
		}
		if err := os.Rename(oldPath, document.CuratedPath); err != nil {
			return nil, nil, fmt.Errorf("rename %q to %q: %w", oldPath, document.CuratedPath, err)
		}
		stat.Renamed++
		stats[document.Category] = stat
		renamed = append(renamed, result)
	}
	return renamed, sortedStatistics(stats), nil
}

func validateOptions(opts Options) (string, error) {
	if strings.TrimSpace(opts.OutputRoot) == "" {
		return "", errors.New("output root is required")
	}
	if opts.Year < 1900 || opts.Year > 9999 {
		return "", fmt.Errorf("year must be a four-digit year, got %d", opts.Year)
	}
	if len(opts.Rules) == 0 {
		return "", errors.New("at least one naming rule is required")
	}
	root, err := filepath.Abs(opts.OutputRoot)
	if err != nil {
		return "", fmt.Errorf("resolve output root: %w", err)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", fmt.Errorf("create output root: %w", err)
	}
	for category, rule := range opts.Rules {
		if strings.TrimSpace(rule.Prefix) == "" || strings.TrimSpace(rule.Destination) == "" {
			return "", fmt.Errorf("naming rule for category %q requires destination and prefix", category)
		}
		if filepath.IsAbs(rule.Destination) || escapesRoot(rule.Destination) {
			return "", fmt.Errorf("naming rule for category %q escapes the output root", category)
		}
	}
	return root, nil
}

func groupDocuments(documents []scanner.RawDocument) (map[string][]scanner.RawDocument, []string) {
	groups := make(map[string][]scanner.RawDocument)
	for _, document := range documents {
		groups[document.Category] = append(groups[document.Category], document)
	}
	categories := make([]string, 0, len(groups))
	for category := range groups {
		categories = append(categories, category)
	}
	slices.Sort(categories)
	return groups, categories
}

func sortDocuments(documents []scanner.RawDocument) {
	slices.SortFunc(documents, func(a, b scanner.RawDocument) int {
		if a.RelativePath != b.RelativePath {
			return strings.Compare(a.RelativePath, b.RelativePath)
		}
		return strings.Compare(a.Path, b.Path)
	})
}

func targetFilename(prefix string, year, sequence int, oldFilename string) string {
	return fmt.Sprintf("%s-%d-%03d%s", prefix, year, sequence, filepath.Ext(oldFilename))
}

func copiedFilename(document scanner.RawDocument) (string, error) {
	filename := strings.TrimSpace(document.Filename)
	if filename == "" || filepath.Base(filename) != filename || strings.ContainsAny(filename, `/\\`) {
		return "", fmt.Errorf("document filename %q must be a non-empty base filename", document.Filename)
	}
	return filename, nil
}

func sortedStatistics(byCategory map[string]RenameStatistics) []RenameStatistics {
	categories := make([]string, 0, len(byCategory))
	for category := range byCategory {
		categories = append(categories, category)
	}
	slices.Sort(categories)
	statistics := make([]RenameStatistics, 0, len(categories))
	for _, category := range categories {
		statistics = append(statistics, byCategory[category])
	}
	return statistics
}

func escapesRoot(path string) bool {
	clean := filepath.Clean(path)
	return clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator))
}
