package copier

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/danieltannous/curator/internal/scanner"
)

// Options controls file copy behavior.
type Options struct {
	OutputRoot             string
	DestinationDirectories map[string]string
	Overwrite              bool
}

// CopiedDocument describes one selected file copied into the configured output tree.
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

// CopyDocuments copies selected files into configured collection destinations.
func CopyDocuments(documents []scanner.RawDocument, opts Options) ([]CopiedDocument, []CopyStatistics, error) {
	outputRoot, err := validateOutputRoot(opts.OutputRoot)
	if err != nil {
		return nil, nil, err
	}

	statsByCategory := make(map[string]CopyStatistics)
	copied := make([]CopiedDocument, 0, len(documents))

	for _, document := range documents {
		stats := statsByCategory[document.Category]
		stats.Category = document.Category
		stats.Selected++

		destinationPath, err := destinationPath(outputRoot, opts.DestinationDirectories, document)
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

func validateOutputRoot(outputRoot string) (string, error) {
	if strings.TrimSpace(outputRoot) == "" {
		return "", errors.New("output root is required")
	}

	resolved, err := filepath.Abs(outputRoot)
	if err != nil {
		return "", fmt.Errorf("resolve repository root: %w", err)
	}

	if err := os.MkdirAll(resolved, 0o755); err != nil {
		return "", fmt.Errorf("create output root %q: %w", resolved, err)
	}

	return resolved, nil
}

func destinationPath(outputRoot string, directories map[string]string, document scanner.RawDocument) (string, error) {
	destinationDir, ok := directories[document.Category]
	if !ok {
		return "", fmt.Errorf("no destination mapping for category %q", document.Category)
	}
	if filepath.IsAbs(destinationDir) || escapesRoot(destinationDir) {
		return "", fmt.Errorf("destination mapping for category %q escapes the output root", document.Category)
	}
	if strings.TrimSpace(document.Filename) == "" {
		return "", fmt.Errorf("document %q has an empty filename", document.Path)
	}
	if filepath.Base(document.Filename) != document.Filename {
		return "", fmt.Errorf("document filename %q must not contain path separators", document.Filename)
	}

	return filepath.Join(outputRoot, filepath.FromSlash(destinationDir), document.Filename), nil
}

func escapesRoot(path string) bool {
	clean := filepath.Clean(path)
	return clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator))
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
