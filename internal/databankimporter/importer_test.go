package databankimporter

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestImportCreatesFoldersAndUploadsManifestPDFs(t *testing.T) {
	t.Parallel()
	paths := writeDataset(t, []testDocument{
		{category: "Invoices", filename: "INV-2026-001.pdf"},
		{category: "ShippingOrders", filename: "SHIP-2026-001.pdf"},
	})

	var createdFolders []string
	uploads := make(map[string][]string)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		requireBearer(t, request)
		switch {
		case request.Method == http.MethodGet && request.URL.Path == "/api/me":
			writeJSON(t, w, map[string]string{"id": "person_1"})
		case request.Method == http.MethodGet && request.URL.Path == "/api/people/me/folders":
			writeJSON(t, w, []folder{})
		case request.Method == http.MethodPost && request.URL.Path == "/api/folders":
			var body struct {
				Name string `json:"name"`
			}
			if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
				t.Fatalf("decode folder request: %v", err)
			}
			createdFolders = append(createdFolders, body.Name)
			writeJSON(t, w, folder{ID: fmt.Sprintf("folder_%d", len(createdFolders)), Name: body.Name})
		case request.Method == http.MethodGet && strings.HasPrefix(request.URL.Path, "/api/folders/"):
			writeJSON(t, w, filePage{Files: []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			}{}})
		case request.Method == http.MethodPost && strings.HasPrefix(request.URL.Path, "/api/folders/"):
			if err := request.ParseMultipartForm(1 << 20); err != nil {
				t.Fatalf("parse upload: %v", err)
			}
			if privacy := request.FormValue("privacy"); privacy != PrivacyEveryone {
				t.Fatalf("privacy = %q, want %q", privacy, PrivacyEveryone)
			}
			file, header, err := request.FormFile("file")
			if err != nil {
				t.Fatalf("read upload file: %v", err)
			}
			file.Close()
			uploads[request.URL.Path] = append(uploads[request.URL.Path], header.Filename)
			writeJSON(t, w, map[string]any{"file": map[string]string{"id": "file_1"}})
		default:
			t.Fatalf("unexpected request: %s %s", request.Method, request.URL.Path)
		}
	}))
	defer server.Close()

	stats, err := Import(context.Background(), Options{
		ManifestPath:         paths.manifest,
		ValidationReportPath: paths.report,
		BaseURL:              server.URL,
		Token:                "test-token",
		Privacy:              PrivacyEveryone,
	})
	if err != nil {
		t.Fatalf("Import returned error: %v", err)
	}
	if stats != (Statistics{FoldersCreated: 2, Uploaded: 2}) {
		t.Fatalf("stats = %#v", stats)
	}
	sort.Strings(createdFolders)
	wantFolders := []string{"Atlas Curator - Invoices", "Atlas Curator - Shipping Orders"}
	if strings.Join(createdFolders, ",") != strings.Join(wantFolders, ",") {
		t.Fatalf("folders = %#v, want %#v", createdFolders, wantFolders)
	}
	if len(uploads) != 2 {
		t.Fatalf("uploads = %#v, want two folder uploads", uploads)
	}
}

func TestImportSkipsExistingFiles(t *testing.T) {
	t.Parallel()
	paths := writeDataset(t, []testDocument{{category: "Invoices", filename: "INV-2026-001.pdf"}})
	posts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		requireBearer(t, request)
		switch {
		case request.URL.Path == "/api/me":
			writeJSON(t, w, map[string]string{"id": "person_1"})
		case request.URL.Path == "/api/people/me/folders":
			writeJSON(t, w, []folder{{ID: "folder_1", Name: "Atlas Curator - Invoices"}})
		case request.URL.Path == "/api/folders/folder_1/files":
			writeJSON(t, w, map[string]any{"files": []map[string]string{{"id": "file_1", "name": "INV-2026-001.pdf"}}, "nextCursor": nil})
		case request.Method == http.MethodPatch && request.URL.Path == "/api/files/file_1/curator-metadata":
			writeJSON(t, w, map[string]any{})
		case request.Method == http.MethodPost:
			posts++
			w.WriteHeader(http.StatusInternalServerError)
		default:
			t.Fatalf("unexpected request: %s %s", request.Method, request.URL.Path)
		}
	}))
	defer server.Close()

	stats, err := Import(context.Background(), Options{
		ManifestPath: paths.manifest, ValidationReportPath: paths.report, BaseURL: server.URL,
		Token: "test-token", Privacy: PrivacyPrivate,
	})
	if err != nil {
		t.Fatalf("Import returned error: %v", err)
	}
	if stats != (Statistics{SkippedExisting: 1, MetadataUpdated: 1}) {
		t.Fatalf("stats = %#v", stats)
	}
	if posts != 0 {
		t.Fatalf("upload POSTs = %d, want 0", posts)
	}
}

func TestImportRejectsNonPassingValidation(t *testing.T) {
	t.Parallel()
	paths := writeDataset(t, []testDocument{{category: "Invoices", filename: "INV-2026-001.pdf"}})
	if err := os.WriteFile(paths.report, []byte(`{"status":"FAILED"}`), 0o644); err != nil {
		t.Fatalf("write report: %v", err)
	}

	_, err := Import(context.Background(), Options{
		ManifestPath: paths.manifest, ValidationReportPath: paths.report, BaseURL: "http://example.test",
		Token: "test-token", Privacy: PrivacyEveryone,
	})
	if err == nil || !strings.Contains(err.Error(), "want PASS") {
		t.Fatalf("Import error = %v, want PASS validation error", err)
	}
}

func TestImportReturnsUploadFailure(t *testing.T) {
	t.Parallel()
	paths := writeDataset(t, []testDocument{{category: "Invoices", filename: "INV-2026-001.pdf"}})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		requireBearer(t, request)
		switch {
		case request.URL.Path == "/api/me":
			writeJSON(t, w, map[string]string{"id": "person_1"})
		case request.URL.Path == "/api/people/me/folders":
			writeJSON(t, w, []folder{{ID: "folder_1", Name: "Atlas Curator - Invoices"}})
		case request.Method == http.MethodGet && request.URL.Path == "/api/folders/folder_1/files":
			writeJSON(t, w, map[string]any{"files": []any{}, "nextCursor": nil})
		case request.Method == http.MethodPost && request.URL.Path == "/api/folders/folder_1/files":
			http.Error(w, "storage unavailable", http.StatusBadGateway)
		default:
			t.Fatalf("unexpected request: %s %s", request.Method, request.URL.Path)
		}
	}))
	defer server.Close()

	_, err := Import(context.Background(), Options{
		ManifestPath: paths.manifest, ValidationReportPath: paths.report, BaseURL: server.URL,
		Token: "test-token", Privacy: PrivacyEveryone,
	})
	if err == nil || !strings.Contains(err.Error(), "storage unavailable") {
		t.Fatalf("Import error = %v, want upload failure", err)
	}
}

type testDocument struct {
	category string
	filename string
}

type datasetPaths struct {
	manifest string
	report   string
}

func writeDataset(t *testing.T, documents []testDocument) datasetPaths {
	t.Helper()
	directory := t.TempDir()
	manifestPath := filepath.Join(directory, "manifest.csv")
	reportPath := filepath.Join(directory, "validation-report.json")
	manifestFile, err := os.Create(manifestPath)
	if err != nil {
		t.Fatalf("create manifest: %v", err)
	}
	writer := csv.NewWriter(manifestFile)
	if err := writer.Write([]string{"document_id", "category", "original_filename", "curated_filename", "curated_path", "sha256", "pipeline_version"}); err != nil {
		t.Fatalf("write manifest header: %v", err)
	}
	for _, document := range documents {
		pdfPath := filepath.Join(directory, document.filename)
		if err := os.WriteFile(pdfPath, []byte("test PDF"), 0o644); err != nil {
			t.Fatalf("write PDF: %v", err)
		}
		if err := writer.Write([]string{"DOC-" + document.filename, document.category, "original-" + document.filename, document.filename, pdfPath, "checksum", "v1"}); err != nil {
			t.Fatalf("write manifest row: %v", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		t.Fatalf("flush manifest: %v", err)
	}
	if err := manifestFile.Close(); err != nil {
		t.Fatalf("close manifest: %v", err)
	}
	if err := os.WriteFile(reportPath, []byte(`{"status":"PASS"}`), 0o644); err != nil {
		t.Fatalf("write validation report: %v", err)
	}
	return datasetPaths{manifest: manifestPath, report: reportPath}
}

func requireBearer(t *testing.T, request *http.Request) {
	t.Helper()
	if got := request.Header.Get("Authorization"); got != "Bearer test-token" {
		t.Fatalf("authorization = %q", got)
	}
}

func writeJSON(t *testing.T, writer http.ResponseWriter, value any) {
	t.Helper()
	writer.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(writer).Encode(value); err != nil {
		t.Fatalf("encode JSON: %v", err)
	}
}
