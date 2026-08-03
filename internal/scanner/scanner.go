package scanner

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

const uncategorized = "Uncategorized"

// RawDocument is a source document discovered in the raw dataset area.
type RawDocument struct {
	Path         string
	Filename     string
	Extension    string
	RelativePath string
	Category     string
	SizeBytes    int64
}

// Options controls recursive document discovery.
type Options struct {
	Root                string
	SupportedExtensions []string
	CategoryAliases     map[string][]string
	FallbackCategory    string
}

// Scan recursively finds supported documents and assigns canonical categories.
func Scan(ctx context.Context, opts Options) ([]RawDocument, error) {
	if strings.TrimSpace(opts.Root) == "" {
		return nil, errors.New("scanner root is required")
	}

	extensions := extensionSet(opts.SupportedExtensions)

	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return nil, fmt.Errorf("resolve scanner root: %w", err)
	}

	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("stat scanner root %q: %w", root, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("scanner root %q is not a directory", root)
	}

	detector := newCategoryDetector(opts.CategoryAliases, opts.FallbackCategory)
	documents := make([]RawDocument, 0)

	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("walk %q: %w", path, walkErr)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if len(extensions) > 0 && !extensions[strings.ToLower(filepath.Ext(entry.Name()))] {
			return nil
		}
		fileInfo, err := entry.Info()
		if err != nil {
			return fmt.Errorf("read file info for %q: %w", path, err)
		}

		relativePath, err := filepath.Rel(root, path)
		if err != nil {
			return fmt.Errorf("make %q relative to %q: %w", path, root, err)
		}

		documents = append(documents, RawDocument{
			Path:         path,
			Filename:     entry.Name(),
			Extension:    strings.ToLower(filepath.Ext(entry.Name())),
			RelativePath: relativePath,
			Category:     detector.detect(relativePath),
			SizeBytes:    fileInfo.Size(),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}

	slices.SortFunc(documents, func(a, b RawDocument) int {
		if a.Category != b.Category {
			return strings.Compare(a.Category, b.Category)
		}
		return strings.Compare(a.Path, b.Path)
	})

	return documents, nil
}

type categoryDetector struct {
	aliases  map[string]string
	fallback string
}

func newCategoryDetector(categoryAliases map[string][]string, fallback string) categoryDetector {
	aliases := make(map[string]string)
	for category, values := range categoryAliases {
		canonical := strings.TrimSpace(category)
		if canonical == "" {
			continue
		}

		aliases[normalizeCategory(canonical)] = canonical
		for _, value := range values {
			if normalized := normalizeCategory(value); normalized != "" {
				aliases[normalized] = canonical
			}
		}
	}

	return categoryDetector{aliases: aliases, fallback: strings.TrimSpace(fallback)}
}

func (detector categoryDetector) detect(relativePath string) string {
	parts := strings.FieldsFunc(relativePath, func(r rune) bool {
		return r == filepath.Separator || r == '/' || r == '\\'
	})

	for _, part := range parts {
		stem := strings.TrimSuffix(part, filepath.Ext(part))
		for _, candidate := range []string{part, stem} {
			if category, ok := detector.aliases[normalizeCategory(candidate)]; ok {
				return category
			}
		}
	}

	if detector.fallback != "" {
		return detector.fallback
	}
	return uncategorized
}

func extensionSet(extensions []string) map[string]bool {
	set := make(map[string]bool, len(extensions))
	for _, extension := range extensions {
		extension = strings.TrimSpace(strings.ToLower(extension))
		if extension == "" {
			continue
		}
		if !strings.HasPrefix(extension, ".") {
			extension = "." + extension
		}
		set[extension] = true
	}
	return set
}

func normalizeCategory(value string) string {
	var builder strings.Builder
	for _, r := range strings.ToLower(value) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}
