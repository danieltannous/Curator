package validator

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"atlas-curator/internal/metadata"
)

const (
	StatusPass   = "PASS"
	StatusFailed = "FAILED"
)

var requiredColumns = []string{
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

// Options controls dataset validation.
type Options struct {
	ManifestPath string
	DatasetRoots []string
	ReportPath   string
}

// Report describes curated dataset validation results.
type Report struct {
	Status                     string   `json:"status"`
	PDFsChecked                int      `json:"pdfs_checked"`
	MetadataChecked            int      `json:"metadata_checked"`
	ManifestRows               int      `json:"manifest_rows"`
	MissingPDFs                []string `json:"missing_pdfs"`
	MissingMetadata            []string `json:"missing_metadata"`
	DuplicateDocumentIDs       []string `json:"duplicate_document_ids"`
	DuplicateCuratedFilenames  []string `json:"duplicate_curated_filenames"`
	DuplicateMetadataFilenames []string `json:"duplicate_metadata_filenames"`
	ChecksumFailures           []string `json:"checksum_failures"`
	FileSizeFailures           []string `json:"filesize_failures"`
	OrphanPDFs                 []string `json:"orphan_pdfs"`
	OrphanMetadata             []string `json:"orphan_metadata"`
	InvalidManifestRows        []string `json:"invalid_manifest_rows"`
	Errors                     []string `json:"errors"`
}

type manifestRow struct {
	rowNumber        int
	documentID       string
	documentType     string
	category         string
	originalFilename string
	curatedFilename  string
	metadataFilename string
	sourcePath       string
	curatedPath      string
	fileSizeBytes    string
	sha256           string
	pipelineVersion  string
}

// Validate checks curated PDFs, metadata JSON files, and manifest consistency.
func Validate(opts Options) (Report, error) {
	report := newReport()

	rows := loadManifest(opts.ManifestPath, &report)
	pdfPaths, metadataPaths := discoverDatasetFiles(opts.DatasetRoots, &report)

	report.ManifestRows = len(rows)
	report.PDFsChecked = len(pdfPaths)
	report.MetadataChecked = len(metadataPaths)

	pdfSet := pathSet(pdfPaths)
	metadataSet := pathSet(metadataPaths)
	rowPDFs := make(map[string]bool)
	rowMetadata := make(map[string]bool)

	validateManifestRows(rows, pdfSet, metadataSet, rowPDFs, rowMetadata, &report)
	validateMetadataFiles(metadataPaths, pdfSet, &report)
	validateOrphans(pdfPaths, metadataPaths, rowPDFs, rowMetadata, &report)
	validateCounts(len(rows), len(pdfPaths), len(metadataPaths), &report)

	report.Status = StatusPass
	if hasFailures(report) {
		report.Status = StatusFailed
	}

	if err := writeReport(opts.ReportPath, report); err != nil {
		return report, err
	}

	return report, nil
}

func newReport() Report {
	return Report{
		Status:                     StatusPass,
		MissingPDFs:                []string{},
		MissingMetadata:            []string{},
		DuplicateDocumentIDs:       []string{},
		DuplicateCuratedFilenames:  []string{},
		DuplicateMetadataFilenames: []string{},
		ChecksumFailures:           []string{},
		FileSizeFailures:           []string{},
		OrphanPDFs:                 []string{},
		OrphanMetadata:             []string{},
		InvalidManifestRows:        []string{},
		Errors:                     []string{},
	}
}

func loadManifest(path string, report *Report) []manifestRow {
	if strings.TrimSpace(path) == "" {
		appendUnique(&report.Errors, "manifest path is required")
		return nil
	}

	file, err := os.Open(path)
	if err != nil {
		appendUnique(&report.Errors, fmt.Sprintf("read manifest %q: %v", path, err))
		return nil
	}
	defer file.Close()

	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		appendUnique(&report.Errors, fmt.Sprintf("parse manifest %q: %v", path, err))
		return nil
	}
	if len(records) == 0 {
		appendUnique(&report.Errors, fmt.Sprintf("manifest %q is empty", path))
		return nil
	}

	headerIndexes := make(map[string]int)
	for i, column := range records[0] {
		headerIndexes[column] = i
	}
	for _, column := range requiredColumns {
		if _, ok := headerIndexes[column]; !ok {
			appendUnique(&report.Errors, fmt.Sprintf("manifest missing required column %q", column))
		}
	}

	rows := make([]manifestRow, 0, len(records)-1)
	for i, record := range records[1:] {
		rowNumber := i + 2
		row := manifestRow{
			rowNumber:        rowNumber,
			documentID:       columnValue(record, headerIndexes, "document_id"),
			documentType:     columnValue(record, headerIndexes, "document_type"),
			category:         columnValue(record, headerIndexes, "category"),
			originalFilename: columnValue(record, headerIndexes, "original_filename"),
			curatedFilename:  columnValue(record, headerIndexes, "curated_filename"),
			metadataFilename: columnValue(record, headerIndexes, "metadata_filename"),
			sourcePath:       columnValue(record, headerIndexes, "source_path"),
			curatedPath:      columnValue(record, headerIndexes, "curated_path"),
			fileSizeBytes:    columnValue(record, headerIndexes, "file_size_bytes"),
			sha256:           columnValue(record, headerIndexes, "sha256"),
			pipelineVersion:  columnValue(record, headerIndexes, "pipeline_version"),
		}
		rows = append(rows, row)
	}

	return rows
}

func columnValue(record []string, headerIndexes map[string]int, column string) string {
	index, ok := headerIndexes[column]
	if !ok || index >= len(record) {
		return ""
	}
	return strings.TrimSpace(record[index])
}

func discoverDatasetFiles(roots []string, report *Report) ([]string, []string) {
	if len(roots) == 0 {
		appendUnique(&report.Errors, "at least one dataset root is required")
		return nil, nil
	}

	pdfs := make([]string, 0)
	metadataFiles := make([]string, 0)
	for _, root := range roots {
		if strings.TrimSpace(root) == "" {
			appendUnique(&report.Errors, "dataset root is required")
			continue
		}

		if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return fmt.Errorf("walk %q: %w", path, walkErr)
			}
			if entry.IsDir() {
				return nil
			}

			switch strings.ToLower(filepath.Ext(entry.Name())) {
			case ".pdf":
				pdfs = append(pdfs, cleanPath(path))
			case ".json":
				metadataFiles = append(metadataFiles, cleanPath(path))
			}
			return nil
		}); err != nil {
			appendUnique(&report.Errors, err.Error())
		}
	}

	slices.Sort(pdfs)
	slices.Sort(metadataFiles)
	return pdfs, metadataFiles
}

func validateManifestRows(rows []manifestRow, pdfSet, metadataSet map[string]bool, rowPDFs, rowMetadata map[string]bool, report *Report) {
	documentIDs := make(map[string]int)
	curatedFilenames := make(map[string]int)
	metadataFilenames := make(map[string]int)

	for _, row := range rows {
		validateRequiredValues(row, report)

		countDuplicate(documentIDs, row.documentID, &report.DuplicateDocumentIDs)
		countDuplicate(curatedFilenames, row.curatedFilename, &report.DuplicateCuratedFilenames)
		countDuplicate(metadataFilenames, row.metadataFilename, &report.DuplicateMetadataFilenames)

		if row.curatedPath != "" {
			curatedPath := cleanPath(row.curatedPath)
			rowPDFs[curatedPath] = true
			if !pdfSet[curatedPath] {
				appendUnique(&report.MissingPDFs, curatedPath)
			}

			if row.metadataFilename != "" {
				metadataPath := cleanPath(filepath.Join(filepath.Dir(curatedPath), row.metadataFilename))
				rowMetadata[metadataPath] = true
				if !metadataSet[metadataPath] {
					appendUnique(&report.MissingMetadata, metadataPath)
				}
			}
		}

		if row.fileSizeBytes != "" {
			if _, err := strconv.ParseInt(row.fileSizeBytes, 10, 64); err != nil {
				appendUnique(&report.InvalidManifestRows, fmt.Sprintf("row %d has invalid file_size_bytes %q", row.rowNumber, row.fileSizeBytes))
			}
		}
	}
}

func validateRequiredValues(row manifestRow, report *Report) {
	missing := make([]string, 0)
	for _, required := range requiredColumns {
		if rowValue(row, required) == "" {
			missing = append(missing, required)
		}
	}
	if len(missing) > 0 {
		appendUnique(&report.InvalidManifestRows, fmt.Sprintf("row %d missing required column value(s): %s", row.rowNumber, strings.Join(missing, ", ")))
	}
}

func rowValue(row manifestRow, column string) string {
	switch column {
	case "document_id":
		return row.documentID
	case "document_type":
		return row.documentType
	case "category":
		return row.category
	case "original_filename":
		return row.originalFilename
	case "curated_filename":
		return row.curatedFilename
	case "metadata_filename":
		return row.metadataFilename
	case "source_path":
		return row.sourcePath
	case "curated_path":
		return row.curatedPath
	case "file_size_bytes":
		return row.fileSizeBytes
	case "sha256":
		return row.sha256
	case "pipeline_version":
		return row.pipelineVersion
	default:
		return ""
	}
}

func countDuplicate(counts map[string]int, value string, duplicates *[]string) {
	if value == "" {
		return
	}
	counts[value]++
	if counts[value] == 2 {
		appendUnique(duplicates, value)
	}
}

func validateMetadataFiles(paths []string, pdfSet map[string]bool, report *Report) {
	metadataByPDF := make(map[string][]string)

	for _, path := range paths {
		record, ok := readMetadata(path, report)
		if !ok {
			continue
		}

		matchingPDF := cleanPath(strings.TrimSuffix(path, filepath.Ext(path)) + ".pdf")
		if !pdfSet[matchingPDF] {
			appendUnique(&report.OrphanMetadata, path)
		}
		if strings.TrimSpace(record.CuratedPath) == "" {
			appendUnique(&report.Errors, fmt.Sprintf("metadata %q missing curated_path", path))
			continue
		}

		curatedPath := cleanPath(record.CuratedPath)
		metadataByPDF[curatedPath] = append(metadataByPDF[curatedPath], path)
		if !pdfSet[curatedPath] {
			appendUnique(&report.MissingPDFs, curatedPath)
			continue
		}

		checkPDFIntegrity(path, curatedPath, record, report)
	}

	for pdfPath, metadataPaths := range metadataByPDF {
		if len(metadataPaths) > 1 {
			slices.Sort(metadataPaths)
			appendUnique(&report.Errors, fmt.Sprintf("PDF %q has multiple metadata JSON files: %s", pdfPath, strings.Join(metadataPaths, ", ")))
		}
	}
}

func readMetadata(path string, report *Report) (metadata.DocumentMetadata, bool) {
	content, err := os.ReadFile(path)
	if err != nil {
		appendUnique(&report.Errors, fmt.Sprintf("read metadata %q: %v", path, err))
		return metadata.DocumentMetadata{}, false
	}

	var record metadata.DocumentMetadata
	if err := json.Unmarshal(content, &record); err != nil {
		appendUnique(&report.Errors, fmt.Sprintf("decode metadata %q: %v", path, err))
		return metadata.DocumentMetadata{}, false
	}
	return record, true
}

func checkPDFIntegrity(metadataPath, pdfPath string, record metadata.DocumentMetadata, report *Report) {
	info, err := os.Stat(pdfPath)
	if err != nil {
		appendUnique(&report.MissingPDFs, pdfPath)
		return
	}
	if info.IsDir() {
		appendUnique(&report.Errors, fmt.Sprintf("curated PDF %q is a directory", pdfPath))
		return
	}

	if info.Size() != record.FileSizeBytes {
		appendUnique(&report.FileSizeFailures, fmt.Sprintf("%s: expected %d, actual %d", metadataPath, record.FileSizeBytes, info.Size()))
	}

	checksum, err := sha256File(pdfPath)
	if err != nil {
		appendUnique(&report.Errors, err.Error())
		return
	}
	if !strings.EqualFold(checksum, record.SHA256) {
		appendUnique(&report.ChecksumFailures, fmt.Sprintf("%s: expected %s, actual %s", metadataPath, record.SHA256, checksum))
	}
}

func validateOrphans(pdfPaths, metadataPaths []string, rowPDFs, rowMetadata map[string]bool, report *Report) {
	metadataByMatchingPDF := make(map[string][]string)
	for _, metadataPath := range metadataPaths {
		matchingPDF := cleanPath(strings.TrimSuffix(metadataPath, filepath.Ext(metadataPath)) + ".pdf")
		metadataByMatchingPDF[matchingPDF] = append(metadataByMatchingPDF[matchingPDF], metadataPath)
		if !rowMetadata[metadataPath] {
			appendUnique(&report.OrphanMetadata, metadataPath)
		}
	}

	for _, pdfPath := range pdfPaths {
		if !rowPDFs[pdfPath] {
			appendUnique(&report.OrphanPDFs, pdfPath)
		}

		metadataMatches := metadataByMatchingPDF[pdfPath]
		switch len(metadataMatches) {
		case 0:
			appendUnique(&report.OrphanPDFs, pdfPath)
		case 1:
		default:
			slices.Sort(metadataMatches)
			appendUnique(&report.Errors, fmt.Sprintf("PDF %q has multiple same-name metadata JSON files: %s", pdfPath, strings.Join(metadataMatches, ", ")))
		}
	}
}

func validateCounts(manifestRows, pdfCount, metadataCount int, report *Report) {
	if manifestRows != pdfCount {
		appendUnique(&report.Errors, fmt.Sprintf("manifest row count %d does not equal PDF count %d", manifestRows, pdfCount))
	}
	if manifestRows != metadataCount {
		appendUnique(&report.Errors, fmt.Sprintf("manifest row count %d does not equal metadata JSON count %d", manifestRows, metadataCount))
	}
}

func pathSet(paths []string) map[string]bool {
	set := make(map[string]bool, len(paths))
	for _, path := range paths {
		set[cleanPath(path)] = true
	}
	return set
}

func sha256File(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open PDF %q: %w", path, err)
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("hash PDF %q: %w", path, err)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func writeReport(path string, report Report) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("validation report path is required")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create validation report directory: %w", err)
	}

	content, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("encode validation report: %w", err)
	}
	content = append(content, '\n')

	if err := os.WriteFile(path, content, 0o644); err != nil {
		return fmt.Errorf("write validation report %q: %w", path, err)
	}
	return nil
}

func hasFailures(report Report) bool {
	return len(report.MissingPDFs) > 0 ||
		len(report.MissingMetadata) > 0 ||
		len(report.DuplicateDocumentIDs) > 0 ||
		len(report.DuplicateCuratedFilenames) > 0 ||
		len(report.DuplicateMetadataFilenames) > 0 ||
		len(report.ChecksumFailures) > 0 ||
		len(report.FileSizeFailures) > 0 ||
		len(report.OrphanPDFs) > 0 ||
		len(report.OrphanMetadata) > 0 ||
		len(report.InvalidManifestRows) > 0 ||
		len(report.Errors) > 0
}

func appendUnique(values *[]string, value string) {
	if value == "" {
		return
	}
	for _, existing := range *values {
		if existing == value {
			return
		}
	}
	*values = append(*values, value)
	slices.Sort(*values)
}

func cleanPath(path string) string {
	return filepath.Clean(path)
}
