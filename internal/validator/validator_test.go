package validator

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/danieltannous/curator/internal/metadata"
)

func TestValidateSupportsJSONAndBinaryFiles(t *testing.T) {
	root := t.TempDir()
	addFixtureFile(t, root, "data.json", []byte(`{"a":1}`))
	addFixtureFile(t, root, "archive.zip", []byte("zip"))
	writeManifest(t, root)
	report, err := Validate(Options{ManifestPath: filepath.Join(root, "manifest.csv"), DatasetRoots: []string{root}, ReportPath: filepath.Join(root, "validation-report.json")})
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != StatusPass || report.FilesChecked != 2 || report.MetadataChecked != 2 {
		t.Fatalf("%#v", report)
	}
}

func TestValidateReportsChecksumAndOrphanFailures(t *testing.T) {
	root := t.TempDir()
	addFixtureFile(t, root, "image.png", []byte("image"))
	writeManifest(t, root)
	metadataPath := filepath.Join(root, "image.png.metadata.json")
	var record metadata.DocumentMetadata
	content, err := os.ReadFile(metadataPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, &record); err != nil {
		t.Fatal(err)
	}
	record.SHA256 = "bad"
	content, err = json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(metadataPath, content, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "orphan.txt"), []byte("orphan"), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := Validate(Options{ManifestPath: filepath.Join(root, "manifest.csv"), DatasetRoots: []string{root}, ReportPath: filepath.Join(root, "validation-report.json")})
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != StatusFailed || len(report.ChecksumFailures) == 0 || len(report.OrphanFiles) == 0 {
		t.Fatalf("%#v", report)
	}
}

func addFixtureFile(t *testing.T, root, name string, content []byte) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(content)
	record := metadata.DocumentMetadata{DocumentID: "DOC-" + name, DocumentType: "General", Category: "General", OriginalFilename: name, CuratedFilename: name, SourcePath: "source/" + name, CuratedPath: path, FileSizeBytes: int64(len(content)), SHA256: hex.EncodeToString(hash[:]), PipelineVersion: "v2"}
	encoded, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".metadata.json", encoded, 0o644); err != nil {
		t.Fatal(err)
	}
}
func writeManifest(t *testing.T, root string) {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(root, "manifest.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	defer writer.Flush()
	_ = writer.Write(requiredColumns)
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) == ".csv" || filepath.Ext(entry.Name()) == ".json" && filepath.Ext(entry.Name()) == ".metadata.json" {
			continue
		}
		path := filepath.Join(root, entry.Name())
		if filepath.Ext(entry.Name()) == ".json" || filepath.Ext(entry.Name()) != ".json" {
			metadataPath := path + ".metadata.json"
			content, err := os.ReadFile(metadataPath)
			if err != nil {
				continue
			}
			var record metadata.DocumentMetadata
			if err := json.Unmarshal(content, &record); err != nil {
				t.Fatal(err)
			}
			_ = writer.Write([]string{record.DocumentID, record.DocumentType, record.Category, record.OriginalFilename, record.CuratedFilename, filepath.Base(metadataPath), record.SourcePath, record.CuratedPath, strconv.FormatInt(record.FileSizeBytes, 10), record.SHA256, record.PipelineVersion})
		}
	}
}
