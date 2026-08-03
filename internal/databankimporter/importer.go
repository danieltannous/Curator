// Package databankimporter uploads validated curated PDFs to Infograph Data-Bank.
package databankimporter

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"slices"
	"strings"
)

const (
	PrivacyEveryone = "everyone"
	PrivacyPrivate  = "private"
)

var categoryFolders = map[string]string{
	"Invoices":         "Atlas Curator - Invoices",
	"PurchaseOrders":   "Atlas Curator - Purchase Orders",
	"ShippingOrders":   "Atlas Curator - Shipping Orders",
	"InventoryReports": "Atlas Curator - Inventory Reports",
}

// Options controls an import into a running Data-Bank API.
type Options struct {
	ManifestPath         string
	ValidationReportPath string
	BaseURL              string
	Token                string
	Privacy              string
	HTTPClient           *http.Client
}

// Statistics records the result of an import attempt.
type Statistics struct {
	FoldersCreated  int
	Uploaded        int
	SkippedExisting int
	MetadataUpdated int
}

type validationReport struct {
	Status string `json:"status"`
}

type manifestRow struct {
	DocumentID       string
	Category         string
	OriginalFilename string
	CuratedFilename  string
	CuratedPath      string
	SHA256           string
	PipelineVersion  string
}

type folder struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type filePage struct {
	Files []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"files"`
	NextCursor *string `json:"nextCursor"`
}

// Import uploads every manifest PDF after confirming the dataset passed validation.
// Existing files with the same curated filename in the mapped folder are skipped.
func Import(ctx context.Context, opts Options) (Statistics, error) {
	if err := validateOptions(opts); err != nil {
		return Statistics{}, err
	}
	if err := requirePassingValidationReport(opts.ValidationReportPath); err != nil {
		return Statistics{}, err
	}

	rows, err := loadManifest(opts.ManifestPath)
	if err != nil {
		return Statistics{}, err
	}

	client := apiClient{
		baseURL: strings.TrimRight(opts.BaseURL, "/"),
		token:   opts.Token,
		http:    opts.HTTPClient,
		privacy: opts.Privacy,
	}
	if client.http == nil {
		client.http = http.DefaultClient
	}
	if err := client.verifyIdentity(ctx); err != nil {
		return Statistics{}, err
	}

	stats := Statistics{}
	folders, err := client.folders(ctx)
	if err != nil {
		return stats, err
	}

	for _, category := range orderedCategories(rows) {
		folderName := categoryFolders[category]
		mappedFolder, created, err := client.ensureFolder(ctx, folders, folderName)
		if err != nil {
			return stats, fmt.Errorf("ensure Data-Bank folder for %s: %w", category, err)
		}
		if created {
			stats.FoldersCreated++
			folders = append(folders, mappedFolder)
		}

		existing, err := client.fileNames(ctx, mappedFolder.ID)
		if err != nil {
			return stats, fmt.Errorf("list Data-Bank files in %q: %w", mappedFolder.Name, err)
		}
		for _, row := range rows {
			if row.Category != category {
				continue
			}
			if fileID := existing[row.CuratedFilename]; fileID != "" {
				if err := client.updateMetadata(ctx, fileID, row); err != nil {
					return stats, fmt.Errorf("update Curator metadata for %q: %w", row.CuratedFilename, err)
				}
				stats.SkippedExisting++
				stats.MetadataUpdated++
				continue
			}
			if err := client.upload(ctx, mappedFolder.ID, row); err != nil {
				return stats, fmt.Errorf("upload %q: %w", row.CuratedFilename, err)
			}
			existing[row.CuratedFilename] = "uploaded"
			stats.Uploaded++
		}
	}

	return stats, nil
}

func validateOptions(opts Options) error {
	if strings.TrimSpace(opts.ManifestPath) == "" {
		return errors.New("manifest path is required")
	}
	if strings.TrimSpace(opts.ValidationReportPath) == "" {
		return errors.New("validation report path is required")
	}
	if strings.TrimSpace(opts.BaseURL) == "" {
		return errors.New("Data-Bank base URL is required")
	}
	if _, err := url.ParseRequestURI(opts.BaseURL); err != nil {
		return fmt.Errorf("parse Data-Bank base URL: %w", err)
	}
	if strings.TrimSpace(opts.Token) == "" {
		return errors.New("Data-Bank token is required")
	}
	if opts.Privacy != PrivacyEveryone && opts.Privacy != PrivacyPrivate {
		return fmt.Errorf("privacy must be %q or %q", PrivacyEveryone, PrivacyPrivate)
	}
	return nil
}

func requirePassingValidationReport(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read validation report %q: %w", path, err)
	}
	var report validationReport
	if err := json.Unmarshal(content, &report); err != nil {
		return fmt.Errorf("decode validation report %q: %w", path, err)
	}
	if report.Status != "PASS" {
		return fmt.Errorf("validation report %q has status %q, want PASS", path, report.Status)
	}
	return nil
}

func loadManifest(path string) ([]manifestRow, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open manifest %q: %w", path, err)
	}
	defer file.Close()

	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read manifest %q: %w", path, err)
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("manifest %q has no document rows", path)
	}
	indexes := make(map[string]int, len(records[0]))
	for index, column := range records[0] {
		indexes[strings.TrimSpace(column)] = index
	}
	for _, column := range []string{"document_id", "category", "original_filename", "curated_filename", "curated_path", "sha256", "pipeline_version"} {
		if _, ok := indexes[column]; !ok {
			return nil, fmt.Errorf("manifest %q is missing required column %q", path, column)
		}
	}

	rows := make([]manifestRow, 0, len(records)-1)
	seen := make(map[string]bool)
	for recordIndex, record := range records[1:] {
		row := manifestRow{
			DocumentID:       value(record, indexes["document_id"]),
			Category:         value(record, indexes["category"]),
			OriginalFilename: value(record, indexes["original_filename"]),
			CuratedFilename:  value(record, indexes["curated_filename"]),
			CuratedPath:      value(record, indexes["curated_path"]),
			SHA256:           value(record, indexes["sha256"]),
			PipelineVersion:  value(record, indexes["pipeline_version"]),
		}
		if row.DocumentID == "" || row.Category == "" || row.CuratedFilename == "" || row.CuratedPath == "" || row.SHA256 == "" {
			return nil, fmt.Errorf("manifest row %d has an empty import field", recordIndex+2)
		}
		if _, ok := categoryFolders[row.Category]; !ok {
			return nil, fmt.Errorf("manifest row %d has unsupported category %q", recordIndex+2, row.Category)
		}
		key := row.Category + "\x00" + row.CuratedFilename
		if seen[key] {
			return nil, fmt.Errorf("manifest row %d duplicates %q in category %q", recordIndex+2, row.CuratedFilename, row.Category)
		}
		seen[key] = true
		if info, err := os.Stat(row.CuratedPath); err != nil {
			return nil, fmt.Errorf("stat curated PDF %q: %w", row.CuratedPath, err)
		} else if info.IsDir() {
			return nil, fmt.Errorf("curated PDF path %q is a directory", row.CuratedPath)
		}
		rows = append(rows, row)
	}

	slices.SortFunc(rows, func(left, right manifestRow) int {
		if left.Category != right.Category {
			return strings.Compare(left.Category, right.Category)
		}
		return strings.Compare(left.CuratedFilename, right.CuratedFilename)
	})
	return rows, nil
}

func value(record []string, index int) string {
	if index >= len(record) {
		return ""
	}
	return strings.TrimSpace(record[index])
}

func orderedCategories(rows []manifestRow) []string {
	set := make(map[string]bool)
	for _, row := range rows {
		set[row.Category] = true
	}
	categories := make([]string, 0, len(set))
	for category := range set {
		categories = append(categories, category)
	}
	slices.Sort(categories)
	return categories
}

type apiClient struct {
	baseURL string
	token   string
	privacy string
	http    *http.Client
}

func (client apiClient) verifyIdentity(ctx context.Context) error {
	request, err := client.request(ctx, http.MethodGet, "/api/me", nil)
	if err != nil {
		return err
	}
	return client.expectSuccess(request, "verify Data-Bank identity", nil)
}

func (client apiClient) folders(ctx context.Context) ([]folder, error) {
	request, err := client.request(ctx, http.MethodGet, "/api/people/me/folders", nil)
	if err != nil {
		return nil, err
	}
	var folders []folder
	if err := client.expectSuccess(request, "list Data-Bank folders", &folders); err != nil {
		return nil, err
	}
	return folders, nil
}

func (client apiClient) ensureFolder(ctx context.Context, folders []folder, name string) (folder, bool, error) {
	var found *folder
	for index := range folders {
		if folders[index].Name != name {
			continue
		}
		if found != nil {
			return folder{}, false, fmt.Errorf("multiple folders named %q", name)
		}
		found = &folders[index]
	}
	if found != nil {
		return *found, false, nil
	}

	body, err := json.Marshal(map[string]string{"name": name})
	if err != nil {
		return folder{}, false, err
	}
	request, err := client.request(ctx, http.MethodPost, "/api/folders", bytes.NewReader(body))
	if err != nil {
		return folder{}, false, err
	}
	request.Header.Set("Content-Type", "application/json")
	var created folder
	if err := client.expectSuccess(request, "create Data-Bank folder", &created); err != nil {
		return folder{}, false, err
	}
	return created, true, nil
}

func (client apiClient) fileNames(ctx context.Context, folderID string) (map[string]string, error) {
	names := make(map[string]string)
	cursor := ""
	for {
		path := "/api/folders/" + url.PathEscape(folderID) + "/files?limit=100"
		if cursor != "" {
			path += "&cursor=" + url.QueryEscape(cursor)
		}
		request, err := client.request(ctx, http.MethodGet, path, nil)
		if err != nil {
			return nil, err
		}
		var page filePage
		if err := client.expectSuccess(request, "list Data-Bank files", &page); err != nil {
			return nil, err
		}
		for _, file := range page.Files {
			names[file.Name] = file.ID
		}
		if page.NextCursor == nil || *page.NextCursor == "" {
			return names, nil
		}
		cursor = *page.NextCursor
	}
}

func (client apiClient) upload(ctx context.Context, folderID string, row manifestRow) error {
	source, err := os.Open(row.CuratedPath)
	if err != nil {
		return fmt.Errorf("open curated PDF: %w", err)
	}
	defer source.Close()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("privacy", client.privacy); err != nil {
		return err
	}
	for key, value := range map[string]string{
		"curator_document_id":       row.DocumentID,
		"curator_category":          row.Category,
		"curator_original_filename": row.OriginalFilename,
		"curator_sha256":            row.SHA256,
		"curator_pipeline_version":  row.PipelineVersion,
	} {
		if err := writer.WriteField(key, value); err != nil {
			return err
		}
	}
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{"name": "file", "filename": row.CuratedFilename}))
	header.Set("Content-Type", "application/pdf")
	part, err := writer.CreatePart(header)
	if err != nil {
		return err
	}
	if _, err := io.Copy(part, source); err != nil {
		return fmt.Errorf("read curated PDF: %w", err)
	}
	if err := writer.Close(); err != nil {
		return err
	}

	path := "/api/folders/" + url.PathEscape(folderID) + "/files"
	request, err := client.request(ctx, http.MethodPost, path, &body)
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return client.expectSuccess(request, "upload Data-Bank file", nil)
}

func (client apiClient) updateMetadata(ctx context.Context, fileID string, row manifestRow) error {
	body, err := json.Marshal(map[string]string{
		"documentId": row.DocumentID, "category": row.Category, "originalFilename": row.OriginalFilename,
		"sha256": row.SHA256, "pipelineVersion": row.PipelineVersion,
	})
	if err != nil {
		return err
	}
	request, err := client.request(ctx, http.MethodPatch, "/api/files/"+url.PathEscape(fileID)+"/curator-metadata", bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	return client.expectSuccess(request, "update Curator metadata", nil)
}

func (client apiClient) request(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	request, err := http.NewRequestWithContext(ctx, method, client.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+client.token)
	return request, nil
}

func (client apiClient) expectSuccess(request *http.Request, operation string, destination any) error {
	response, err := client.http.Do(request)
	if err != nil {
		return fmt.Errorf("%s: %w", operation, err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		return fmt.Errorf("%s: API returned %s: %s", operation, response.Status, strings.TrimSpace(string(body)))
	}
	if destination == nil {
		return nil
	}
	if err := json.NewDecoder(response.Body).Decode(destination); err != nil {
		return fmt.Errorf("decode %s response: %w", operation, err)
	}
	return nil
}
