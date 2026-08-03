package validator

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"atlas-curator/internal/metadata"
)

func TestValidateValidDataset(t *testing.T) {
	t.Parallel()

	fixture := newFixture(t)
	fixture.addDocument("DOC-001", "Invoices", "invoice.pdf", "DOC-001.pdf", "hello")
	fixture.writeManifest()

	report := fixture.validate(t)
	if report.Status != StatusPass {
		t.Fatalf("status = %s, want PASS: %#v", report.Status, report)
	}
	if report.PDFsChecked != 1 || report.MetadataChecked != 1 || report.ManifestRows != 1 {
		t.Fatalf("unexpected counts: %#v", report)
	}
	if _, err := os.Stat(fixture.reportPath); err != nil {
		t.Fatalf("validation report was not written: %v", err)
	}
}

func TestValidateReportsMissingPDF(t *testing.T) {
	t.Parallel()

	fixture := newFixture(t)
	doc := fixture.addDocument("DOC-001", "Invoices", "invoice.pdf", "DOC-001.pdf", "hello")
	if err := os.Remove(doc.pdfPath); err != nil {
		t.Fatalf("remove PDF: %v", err)
	}
	fixture.writeManifest()

	report := fixture.validate(t)
	if report.Status != StatusFailed {
		t.Fatalf("status = %s, want FAILED", report.Status)
	}
	if len(report.MissingPDFs) == 0 {
		t.Fatalf("missing PDFs empty: %#v", report)
	}
}

func TestValidateReportsMissingMetadata(t *testing.T) {
	t.Parallel()

	fixture := newFixture(t)
	doc := fixture.addDocument("DOC-001", "Invoices", "invoice.pdf", "DOC-001.pdf", "hello")
	if err := os.Remove(doc.metadataPath); err != nil {
		t.Fatalf("remove metadata: %v", err)
	}
	fixture.writeManifest()

	report := fixture.validate(t)
	if report.Status != StatusFailed {
		t.Fatalf("status = %s, want FAILED", report.Status)
	}
	if len(report.MissingMetadata) == 0 {
		t.Fatalf("missing metadata empty: %#v", report)
	}
}

func TestValidateReportsChecksumMismatch(t *testing.T) {
	t.Parallel()

	fixture := newFixture(t)
	fixture.addDocument("DOC-001", "Invoices", "invoice.pdf", "DOC-001.pdf", "hello")
	fixture.rewriteMetadata("DOC-001", func(record *metadata.DocumentMetadata) {
		record.SHA256 = "bad"
	})
	fixture.writeManifest()

	report := fixture.validate(t)
	if report.Status != StatusFailed {
		t.Fatalf("status = %s, want FAILED", report.Status)
	}
	if len(report.ChecksumFailures) == 0 {
		t.Fatalf("checksum failures empty: %#v", report)
	}
}

func TestValidateReportsFileSizeMismatch(t *testing.T) {
	t.Parallel()

	fixture := newFixture(t)
	fixture.addDocument("DOC-001", "Invoices", "invoice.pdf", "DOC-001.pdf", "hello")
	fixture.rewriteMetadata("DOC-001", func(record *metadata.DocumentMetadata) {
		record.FileSizeBytes = 99
	})
	fixture.writeManifest()

	report := fixture.validate(t)
	if report.Status != StatusFailed {
		t.Fatalf("status = %s, want FAILED", report.Status)
	}
	if len(report.FileSizeFailures) == 0 {
		t.Fatalf("file size failures empty: %#v", report)
	}
}

func TestValidateReportsDuplicateDocumentIDs(t *testing.T) {
	t.Parallel()

	fixture := newFixture(t)
	fixture.addDocument("DOC-001", "Invoices", "invoice-a.pdf", "DOC-001-A.pdf", "a")
	fixture.addDocument("DOC-001", "Invoices", "invoice-b.pdf", "DOC-001-B.pdf", "b")
	fixture.writeManifest()

	report := fixture.validate(t)
	if report.Status != StatusFailed {
		t.Fatalf("status = %s, want FAILED", report.Status)
	}
	if len(report.DuplicateDocumentIDs) == 0 {
		t.Fatalf("duplicate document IDs empty: %#v", report)
	}
}

func TestValidateReportsDuplicateCuratedFilenames(t *testing.T) {
	t.Parallel()

	fixture := newFixture(t)
	fixture.addDocument("DOC-001", "Invoices", "invoice-a.pdf", "DUP.pdf", "a")
	fixture.addDocument("DOC-002", "Invoices", "invoice-b.pdf", "DUP.pdf", "b")
	fixture.writeManifest()

	report := fixture.validate(t)
	if report.Status != StatusFailed {
		t.Fatalf("status = %s, want FAILED", report.Status)
	}
	if len(report.DuplicateCuratedFilenames) == 0 {
		t.Fatalf("duplicate curated filenames empty: %#v", report)
	}
}

func TestValidateReportsOrphanMetadata(t *testing.T) {
	t.Parallel()

	fixture := newFixture(t)
	fixture.addDocument("DOC-001", "Invoices", "invoice.pdf", "DOC-001.pdf", "hello")
	fixture.addDocument("DOC-ORPHAN", "Invoices", "orphan.pdf", "DOC-ORPHAN.pdf", "orphan")
	fixture.rows = fixture.rows[:1]
	fixture.writeManifest()

	report := fixture.validate(t)
	if report.Status != StatusFailed {
		t.Fatalf("status = %s, want FAILED", report.Status)
	}
	if len(report.OrphanMetadata) == 0 {
		t.Fatalf("orphan metadata empty: %#v", report)
	}
}

func TestValidateReportsOrphanPDF(t *testing.T) {
	t.Parallel()

	fixture := newFixture(t)
	fixture.addDocument("DOC-001", "Invoices", "invoice.pdf", "DOC-001.pdf", "hello")
	fixture.writePDFOnly("ORPHAN.pdf", "orphan")
	fixture.writeManifest()

	report := fixture.validate(t)
	if report.Status != StatusFailed {
		t.Fatalf("status = %s, want FAILED", report.Status)
	}
	if len(report.OrphanPDFs) == 0 {
		t.Fatalf("orphan PDFs empty: %#v", report)
	}
}

func TestValidateReportsInvalidManifestRows(t *testing.T) {
	t.Parallel()

	fixture := newFixture(t)
	fixture.addDocument("DOC-001", "Invoices", "invoice.pdf", "DOC-001.pdf", "hello")
	fixture.rows[0][0] = ""
	fixture.writeManifest()

	report := fixture.validate(t)
	if report.Status != StatusFailed {
		t.Fatalf("status = %s, want FAILED", report.Status)
	}
	if len(report.InvalidManifestRows) == 0 {
		t.Fatalf("invalid manifest rows empty: %#v", report)
	}
}

type fixture struct {
	t            *testing.T
	root         string
	datasetRoot  string
	manifestPath string
	reportPath   string
	rows         [][]string
	records      map[string]metadata.DocumentMetadata
}

type documentPaths struct {
	pdfPath      string
	metadataPath string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	root := t.TempDir()
	datasetRoot := filepath.Join(root, "Finance", "Invoices")
	if err := os.MkdirAll(datasetRoot, 0o755); err != nil {
		t.Fatalf("create dataset root: %v", err)
	}

	return &fixture{
		t:            t,
		root:         root,
		datasetRoot:  datasetRoot,
		manifestPath: filepath.Join(root, "output", "manifest.csv"),
		reportPath:   filepath.Join(root, "output", "validation-report.json"),
		records:      make(map[string]metadata.DocumentMetadata),
	}
}

func (fixture *fixture) addDocument(documentID, category, originalFilename, curatedFilename, content string) documentPaths {
	pdfPath := filepath.Join(fixture.datasetRoot, curatedFilename)
	writeFile(fixture.t, pdfPath, []byte(content))
	sum := sha256.Sum256([]byte(content))

	record := metadata.DocumentMetadata{
		DocumentID:       documentID,
		DocumentType:     category,
		Category:         category,
		OriginalFilename: originalFilename,
		CuratedFilename:  curatedFilename,
		SourcePath:       filepath.Join(fixture.root, "raw", originalFilename),
		CuratedPath:      pdfPath,
		FileSizeBytes:    int64(len(content)),
		SHA256:           hex.EncodeToString(sum[:]),
		GeneratedAt:      "2026-07-10T00:00:00Z",
		PipelineVersion:  "v1",
	}

	metadataPath := strings.TrimSuffix(pdfPath, filepath.Ext(pdfPath)) + ".json"
	writeJSON(fixture.t, metadataPath, record)
	fixture.records[documentID] = record
	fixture.rows = append(fixture.rows, manifestCSVRow(record, filepath.Base(metadataPath)))

	return documentPaths{pdfPath: pdfPath, metadataPath: metadataPath}
}

func (fixture *fixture) rewriteMetadata(documentID string, mutate func(*metadata.DocumentMetadata)) {
	record := fixture.records[documentID]
	mutate(&record)
	fixture.records[documentID] = record
	metadataPath := strings.TrimSuffix(record.CuratedPath, filepath.Ext(record.CuratedPath)) + ".json"
	writeJSON(fixture.t, metadataPath, record)
	for i, row := range fixture.rows {
		if row[0] == documentID {
			fixture.rows[i] = manifestCSVRow(record, filepath.Base(metadataPath))
		}
	}
}

func (fixture *fixture) writePDFOnly(filename, content string) {
	writeFile(fixture.t, filepath.Join(fixture.datasetRoot, filename), []byte(content))
}

func (fixture *fixture) writeManifest() {
	t := fixture.t
	if err := os.MkdirAll(filepath.Dir(fixture.manifestPath), 0o755); err != nil {
		t.Fatalf("create manifest directory: %v", err)
	}

	file, err := os.Create(fixture.manifestPath)
	if err != nil {
		t.Fatalf("create manifest: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	if err := writer.Write(requiredColumns); err != nil {
		t.Fatalf("write manifest header: %v", err)
	}
	for _, row := range fixture.rows {
		if err := writer.Write(row); err != nil {
			t.Fatalf("write manifest row: %v", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		t.Fatalf("flush manifest: %v", err)
	}
}

func (fixture *fixture) validate(t *testing.T) Report {
	t.Helper()

	report, err := Validate(Options{
		ManifestPath: fixture.manifestPath,
		DatasetRoots: []string{fixture.datasetRoot},
		ReportPath:   fixture.reportPath,
	})
	if err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
	return report
}

func manifestCSVRow(record metadata.DocumentMetadata, metadataFilename string) []string {
	return []string{
		record.DocumentID,
		record.DocumentType,
		record.Category,
		record.OriginalFilename,
		record.CuratedFilename,
		metadataFilename,
		record.SourcePath,
		record.CuratedPath,
		strconv.FormatInt(record.FileSizeBytes, 10),
		record.SHA256,
		record.PipelineVersion,
	}
}

func writeFile(t *testing.T, path string, content []byte) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", path, err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func writeJSON(t *testing.T, path string, record metadata.DocumentMetadata) {
	t.Helper()

	content, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		t.Fatalf("encode JSON: %v", err)
	}
	writeFile(t, path, append(content, '\n'))
}
