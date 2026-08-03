package manifest

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"atlas-curator/internal/metadata"
)

var header = []string{
	"document_id",
	"document_type",
	"category",
	"original_filename",
	"curated_filename",
	"metadata_filename",
	"source_path",
	"curated_path",
	"file_size_bytes",
	"sha256",
	"pipeline_version",
}

// Options controls manifest generation.
type Options struct {
	MetadataRoots []string
	MetadataPaths []string
	OutputPath    string
}

// Statistics describes manifest generation results.
type Statistics struct {
	RowsWritten      int
	SkippedUnchanged bool
}

type manifestRecord struct {
	metadata.DocumentMetadata
	MetadataFilename string
}

// Build creates a deterministic CSV manifest from existing metadata JSON files.
func Build(opts Options) (Statistics, error) {
	if strings.TrimSpace(opts.OutputPath) == "" {
		return Statistics{}, errors.New("manifest output path is required")
	}

	metadataPaths, err := metadataPaths(opts)
	if err != nil {
		return Statistics{}, err
	}

	records, err := loadRecords(metadataPaths)
	if err != nil {
		return Statistics{}, err
	}
	sortRecords(records)

	content, err := encode(records)
	if err != nil {
		return Statistics{}, err
	}

	existing, err := os.ReadFile(opts.OutputPath)
	if err == nil && bytes.Equal(existing, content) {
		return Statistics{SkippedUnchanged: true}, nil
	}
	if err != nil && !os.IsNotExist(err) {
		return Statistics{}, fmt.Errorf("read manifest %q: %w", opts.OutputPath, err)
	}

	if err := os.MkdirAll(filepath.Dir(opts.OutputPath), 0o755); err != nil {
		return Statistics{}, fmt.Errorf("create manifest directory: %w", err)
	}
	if err := os.WriteFile(opts.OutputPath, content, 0o644); err != nil {
		return Statistics{}, fmt.Errorf("write manifest %q: %w", opts.OutputPath, err)
	}

	return Statistics{RowsWritten: len(records)}, nil
}

// AtlasMetadataRoots returns the curated Atlas folders that contain metadata JSON files.
func AtlasMetadataRoots(repositoryRoot string) []string {
	return []string{
		filepath.Join(repositoryRoot, "Finance", "Invoices"),
		filepath.Join(repositoryRoot, "Finance", "Purchase Orders"),
		filepath.Join(repositoryRoot, "Operations", "Shipping"),
		filepath.Join(repositoryRoot, "Operations", "Inventory"),
	}
}

func metadataPaths(opts Options) ([]string, error) {
	if len(opts.MetadataPaths) > 0 {
		paths := slices.Clone(opts.MetadataPaths)
		slices.Sort(paths)
		return paths, nil
	}
	if len(opts.MetadataRoots) == 0 {
		return nil, errors.New("at least one metadata root or metadata path is required")
	}

	paths := make([]string, 0)
	for _, root := range opts.MetadataRoots {
		if strings.TrimSpace(root) == "" {
			return nil, errors.New("metadata root is required")
		}
		if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return fmt.Errorf("walk %q: %w", path, walkErr)
			}
			if entry.IsDir() {
				return nil
			}
			if strings.EqualFold(filepath.Ext(entry.Name()), ".json") {
				paths = append(paths, path)
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}
	slices.Sort(paths)
	return paths, nil
}

func loadRecords(paths []string) ([]manifestRecord, error) {
	records := make([]manifestRecord, 0, len(paths))
	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read metadata %q: %w", path, err)
		}

		var record metadata.DocumentMetadata
		if err := json.Unmarshal(content, &record); err != nil {
			return nil, fmt.Errorf("decode metadata %q: %w", path, err)
		}
		if err := validateMetadata(path, record); err != nil {
			return nil, err
		}

		records = append(records, manifestRecord{
			DocumentMetadata: record,
			MetadataFilename: filepath.Base(path),
		})
	}
	return records, nil
}

func validateMetadata(path string, record metadata.DocumentMetadata) error {
	missing := make([]string, 0)
	for field, value := range map[string]string{
		"document_id":       record.DocumentID,
		"document_type":     record.DocumentType,
		"category":          record.Category,
		"original_filename": record.OriginalFilename,
		"curated_filename":  record.CuratedFilename,
		"source_path":       record.SourcePath,
		"curated_path":      record.CuratedPath,
		"sha256":            record.SHA256,
		"pipeline_version":  record.PipelineVersion,
	} {
		if strings.TrimSpace(value) == "" {
			missing = append(missing, field)
		}
	}
	if record.FileSizeBytes < 0 {
		missing = append(missing, "file_size_bytes")
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return fmt.Errorf("metadata %q missing required field(s): %s", path, strings.Join(missing, ", "))
	}
	return nil
}

func sortRecords(records []manifestRecord) {
	slices.SortFunc(records, func(a, b manifestRecord) int {
		if a.DocumentID != b.DocumentID {
			return strings.Compare(a.DocumentID, b.DocumentID)
		}
		if a.CuratedPath != b.CuratedPath {
			return strings.Compare(a.CuratedPath, b.CuratedPath)
		}
		return strings.Compare(a.MetadataFilename, b.MetadataFilename)
	})
}

func encode(records []manifestRecord) ([]byte, error) {
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)

	if err := writer.Write(header); err != nil {
		return nil, fmt.Errorf("write manifest header: %w", err)
	}
	for _, record := range records {
		if err := writer.Write([]string{
			record.DocumentID,
			record.DocumentType,
			record.Category,
			record.OriginalFilename,
			record.CuratedFilename,
			record.MetadataFilename,
			record.SourcePath,
			record.CuratedPath,
			strconv.FormatInt(record.FileSizeBytes, 10),
			record.SHA256,
			record.PipelineVersion,
		}); err != nil {
			return nil, fmt.Errorf("write manifest row for %q: %w", record.DocumentID, err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("flush manifest CSV: %w", err)
	}

	return buffer.Bytes(), nil
}
