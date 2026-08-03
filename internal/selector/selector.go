package selector

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/danieltannous/curator/internal/scanner"
)

// Strategy chooses the documents that should be processed from a candidate set.
type Strategy interface {
	Select([]scanner.RawDocument, int) ([]scanner.RawDocument, error)
}

// AlphabeticalStrategy selects documents in relative path order.
type AlphabeticalStrategy struct{}

// Select returns the first limit documents after sorting by relative path.
func (AlphabeticalStrategy) Select(documents []scanner.RawDocument, limit int) ([]scanner.RawDocument, error) {
	if limit < 0 {
		return nil, fmt.Errorf("selection limit must be non-negative, got %d", limit)
	}
	if len(documents) == 0 {
		return []scanner.RawDocument{}, nil
	}

	selected := slices.Clone(documents)
	slices.SortFunc(selected, func(a, b scanner.RawDocument) int {
		if a.RelativePath != b.RelativePath {
			return strings.Compare(a.RelativePath, b.RelativePath)
		}
		return strings.Compare(a.Path, b.Path)
	})

	// A zero limit means no cap, which makes the generic default curate every file.
	if limit > 0 && limit < len(selected) {
		selected = selected[:limit]
	}

	return slices.Clone(selected), nil
}

// SelectionStatistics describes selection counts for a document category.
type SelectionStatistics struct {
	Category  string
	Available int
	Selected  int
	Ignored   int
}

// SelectByCategory applies configured category limits using the provided strategy.
func SelectByCategory(documents []scanner.RawDocument, limits map[string]int, strategy Strategy) ([]scanner.RawDocument, []SelectionStatistics, error) {
	if strategy == nil {
		return nil, nil, errors.New("selection strategy is required")
	}

	byCategory := make(map[string][]scanner.RawDocument)
	categories := make(map[string]bool)
	for category := range limits {
		categories[category] = true
	}
	for _, document := range documents {
		byCategory[document.Category] = append(byCategory[document.Category], document)
		categories[document.Category] = true
	}

	orderedCategories := make([]string, 0, len(categories))
	for category := range categories {
		orderedCategories = append(orderedCategories, category)
	}
	slices.Sort(orderedCategories)

	selectedDocuments := make([]scanner.RawDocument, 0)
	statistics := make([]SelectionStatistics, 0, len(orderedCategories))
	for _, category := range orderedCategories {
		available := byCategory[category]
		limit, configured := limits[category]
		if !configured {
			limit = 0
		}

		selected := []scanner.RawDocument{}
		var err error
		if configured {
			selected, err = strategy.Select(available, limit)
		}
		if err != nil {
			return nil, nil, fmt.Errorf("select %s documents: %w", category, err)
		}

		selectedDocuments = append(selectedDocuments, selected...)
		statistics = append(statistics, SelectionStatistics{
			Category:  category,
			Available: len(available),
			Selected:  len(selected),
			Ignored:   len(available) - len(selected),
		})
	}

	return selectedDocuments, statistics, nil
}
