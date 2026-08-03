package scanner

import (
	"slices"
	"strings"
)

// CategoryStatistics describes aggregate scan output for a document category.
type CategoryStatistics struct {
	Category  string
	Count     int
	SizeBytes int64
}

// Statistics describes aggregate scan output for all discovered documents.
type Statistics struct {
	TotalDocuments int
	TotalSizeBytes int64
	Categories     []CategoryStatistics
}

// NewStatistics computes deterministic scanner statistics.
func NewStatistics(documents []RawDocument) Statistics {
	byCategory := make(map[string]CategoryStatistics)
	stats := Statistics{TotalDocuments: len(documents)}

	for _, document := range documents {
		stats.TotalSizeBytes += document.SizeBytes

		categoryStats := byCategory[document.Category]
		categoryStats.Category = document.Category
		categoryStats.Count++
		categoryStats.SizeBytes += document.SizeBytes
		byCategory[document.Category] = categoryStats
	}

	stats.Categories = make([]CategoryStatistics, 0, len(byCategory))
	for _, categoryStats := range byCategory {
		stats.Categories = append(stats.Categories, categoryStats)
	}

	slices.SortFunc(stats.Categories, func(a, b CategoryStatistics) int {
		return strings.Compare(a.Category, b.Category)
	})

	return stats
}

// Count returns the document count for a category.
func (stats Statistics) Count(category string) int {
	for _, categoryStats := range stats.Categories {
		if categoryStats.Category == category {
			return categoryStats.Count
		}
	}
	return 0
}
