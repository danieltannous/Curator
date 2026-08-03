package metadata

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"atlas-curator/internal/renamer"
)

const pipelineVersion = "v1"

// DocumentMetadata is the deterministic JSON metadata written for a curated PDF.
type DocumentMetadata struct {
	DocumentID       string `json:"document_id"`
	DocumentType     string `json:"document_type"`
	Category         string `json:"category"`
	OriginalFilename string `json:"original_filename"`
	CuratedFilename  string `json:"curated_filename"`
	SourcePath       string `json:"source_path"`
	CuratedPath      string `json:"curated_path"`
	FileSizeBytes    int64  `json:"file_size_bytes"`
	SHA256           string `json:"sha256"`
	GeneratedAt      string `json:"generated_at"`
	PipelineVersion  string `json:"pipeline_version"`
}

// GeneratedFile describes one metadata file handled by the generator.
type GeneratedFile struct {
	MetadataPath string
	CuratedPath  string
	Generated    bool
}

// Statistics describes metadata generation results.
type Statistics struct {
	Planned         int
	Generated       int
	SkippedExisting int
}

// Generate writes deterministic JSON metadata files beside curated PDFs.
func Generate(documents []renamer.PlannedDocument) ([]GeneratedFile, Statistics, error) {
	results := make([]GeneratedFile, 0, len(documents))
	stats := Statistics{Planned: len(documents)}

	for _, document := range documents {
		metadataBytes, metadataPath, err := expectedMetadata(document)
		if err != nil {
			return nil, Statistics{}, err
		}

		existing, err := os.ReadFile(metadataPath)
		switch {
		case err == nil && bytes.Equal(existing, metadataBytes):
			stats.SkippedExisting++
			results = append(results, GeneratedFile{
				MetadataPath: metadataPath,
				CuratedPath:  document.CuratedPath,
				Generated:    false,
			})
			continue
		case err != nil && !os.IsNotExist(err):
			return nil, Statistics{}, fmt.Errorf("read metadata %q: %w", metadataPath, err)
		}

		if err := os.WriteFile(metadataPath, metadataBytes, 0o644); err != nil {
			return nil, Statistics{}, fmt.Errorf("write metadata %q: %w", metadataPath, err)
		}

		stats.Generated++
		results = append(results, GeneratedFile{
			MetadataPath: metadataPath,
			CuratedPath:  document.CuratedPath,
			Generated:    true,
		})
	}

	return results, stats, nil
}

func expectedMetadata(document renamer.PlannedDocument) ([]byte, string, error) {
	info, err := os.Stat(document.CuratedPath)
	if err != nil {
		return nil, "", fmt.Errorf("stat curated PDF %q: %w", document.CuratedPath, err)
	}
	if info.IsDir() {
		return nil, "", fmt.Errorf("curated PDF %q is a directory", document.CuratedPath)
	}

	checksum, err := sha256File(document.CuratedPath)
	if err != nil {
		return nil, "", err
	}

	metadataPath := metadataPath(document.CuratedPath)
	record := DocumentMetadata{
		DocumentID:       strings.TrimSuffix(document.CuratedFilename, filepath.Ext(document.CuratedFilename)),
		DocumentType:     document.Category,
		Category:         document.Category,
		OriginalFilename: document.OriginalFilename,
		CuratedFilename:  document.CuratedFilename,
		SourcePath:       document.OriginalPath,
		CuratedPath:      document.CuratedPath,
		FileSizeBytes:    info.Size(),
		SHA256:           checksum,
		GeneratedAt:      info.ModTime().UTC().Format(time.RFC3339Nano),
		PipelineVersion:  pipelineVersion,
	}

	metadataBytes, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return nil, "", fmt.Errorf("encode metadata for %q: %w", document.CuratedPath, err)
	}
	metadataBytes = append(metadataBytes, '\n')

	return metadataBytes, metadataPath, nil
}

func sha256File(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open curated PDF %q: %w", path, err)
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("hash curated PDF %q: %w", path, err)
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

func metadataPath(curatedPath string) string {
	extension := filepath.Ext(curatedPath)
	return strings.TrimSuffix(curatedPath, extension) + ".json"
}
