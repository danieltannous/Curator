package csvloader

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

const (
	employeesFile            = "Employees.csv"
	productsFile             = "Products.csv"
	projectsFile             = "Projects.csv"
	suppliersFile            = "Suppliers.csv"
	atlasSuppliersExportFile = "Atlas Manufacturing Group Suppliers.csv"
	customersFile            = "Customers.csv"
	officeLocationsFile      = "OfficeLocations.csv"
)

// MissingFileError reports a required CSV that was not found.
type MissingFileError struct {
	Filename string
	Root     string
}

func (err MissingFileError) Error() string {
	return fmt.Sprintf("required CSV file %q was not found under %q", err.Filename, err.Root)
}

// LoadAll discovers and loads all required Atlas core data CSV files.
func LoadAll(root string) (CoreData, error) {
	var data CoreData
	var err error

	data.Employees, err = LoadEmployees(root)
	if err != nil {
		return data, fmt.Errorf("load employees: %w", err)
	}
	data.Products, err = LoadProducts(root)
	if err != nil {
		return data, fmt.Errorf("load products: %w", err)
	}
	data.Projects, err = LoadProjects(root)
	if err != nil {
		return data, fmt.Errorf("load projects: %w", err)
	}
	data.Suppliers, err = LoadSuppliers(root)
	if err != nil {
		return data, fmt.Errorf("load suppliers: %w", err)
	}
	data.Customers, err = LoadCustomers(root)
	if err != nil {
		return data, fmt.Errorf("load customers: %w", err)
	}
	data.OfficeLocations, err = LoadOfficeLocations(root)
	if err != nil {
		return data, fmt.Errorf("load office locations: %w", err)
	}

	return data, nil
}

// LoadEmployees discovers and loads Employees.csv.
func LoadEmployees(root string) ([]Employee, error) {
	path, err := discoverCSV(root, employeesFile)
	if err != nil {
		return nil, err
	}
	return loadCSV(path, employeeSpec())
}

// LoadProducts discovers and loads Products.csv.
func LoadProducts(root string) ([]Product, error) {
	path, err := discoverCSV(root, productsFile)
	if err != nil {
		return nil, err
	}
	return loadCSV(path, productSpec())
}

// LoadProjects discovers and loads Projects.csv.
func LoadProjects(root string) ([]Project, error) {
	path, err := discoverCSV(root, projectsFile)
	if err != nil {
		return nil, err
	}
	return loadCSV(path, projectSpec())
}

// LoadSuppliers discovers and loads Suppliers.csv.
func LoadSuppliers(root string) ([]Supplier, error) {
	path, err := discoverCSVAny(root, suppliersFile, atlasSuppliersExportFile)
	if err != nil {
		return nil, err
	}
	return loadCSV(path, supplierSpec())
}

// LoadCustomers discovers and loads Customers.csv.
func LoadCustomers(root string) ([]Customer, error) {
	path, err := discoverCSV(root, customersFile)
	if err != nil {
		return nil, err
	}
	return loadCSV(path, customerSpec())
}

// LoadOfficeLocations discovers and loads OfficeLocations.csv.
func LoadOfficeLocations(root string) ([]OfficeLocation, error) {
	path, err := discoverCSV(root, officeLocationsFile)
	if err != nil {
		return nil, err
	}
	return loadCSV(path, officeLocationSpec())
}

type csvSpec[T any] struct {
	dataset string
	columns []columnSpec
	decode  func(csvRow) (T, error)
}

type columnSpec struct {
	name     string
	required bool
	aliases  []string
}

func required(name string, aliases ...string) columnSpec {
	return columnSpec{name: name, required: true, aliases: aliases}
}

func optional(name string, aliases ...string) columnSpec {
	return columnSpec{name: name, aliases: aliases}
}

func loadCSV[T any](path string, spec csvSpec[T]) ([]T, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("read header from %s: empty CSV", path)
		}
		return nil, fmt.Errorf("read header from %s: %w", path, err)
	}

	indexes, err := buildColumnIndexes(header, spec.columns)
	if err != nil {
		return nil, fmt.Errorf("validate %s columns in %s: %w", spec.dataset, path, err)
	}

	records := make([]T, 0)
	for line := 2; ; line++ {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read %s row %d from %s: %w", spec.dataset, line, path, err)
		}

		parsed, err := spec.decode(csvRow{
			dataset: spec.dataset,
			line:    line,
			values:  record,
			indexes: indexes,
		})
		if err != nil {
			return nil, fmt.Errorf("parse %s row %d in %s: %w", spec.dataset, line, path, err)
		}
		records = append(records, parsed)
	}

	return records, nil
}

type columnIndexes struct {
	indexes map[string]int
}

type csvRow struct {
	dataset string
	line    int
	values  []string
	indexes columnIndexes
}

func (row csvRow) value(name string) string {
	index, ok := row.indexes.indexes[name]
	if !ok || index >= len(row.values) {
		return ""
	}
	return strings.TrimSpace(row.values[index])
}

func (row csvRow) requireValue(name string) (string, error) {
	value := row.value(name)
	if value == "" {
		return "", fmt.Errorf("required value %q is empty", name)
	}
	return value, nil
}

func buildColumnIndexes(header []string, columns []columnSpec) (columnIndexes, error) {
	headerIndexes := make(map[string]int, len(header))
	for i, column := range header {
		normalized := normalizeColumn(column)
		if normalized == "" {
			continue
		}
		if _, exists := headerIndexes[normalized]; !exists {
			headerIndexes[normalized] = i
		}
	}

	indexes := columnIndexes{indexes: make(map[string]int)}
	missing := make([]string, 0)

	for _, column := range columns {
		index, ok := findColumnIndex(headerIndexes, column)
		if !ok {
			if column.required {
				missing = append(missing, column.name)
			}
			continue
		}
		indexes.indexes[column.name] = index
	}

	if len(missing) > 0 {
		slices.Sort(missing)
		return columnIndexes{}, fmt.Errorf("missing required column(s): %s", strings.Join(missing, ", "))
	}

	return indexes, nil
}

func findColumnIndex(headerIndexes map[string]int, column columnSpec) (int, bool) {
	candidates := append([]string{column.name}, column.aliases...)
	for _, candidate := range candidates {
		index, ok := headerIndexes[normalizeColumn(candidate)]
		if ok {
			return index, true
		}
	}
	return 0, false
}

func discoverCSV(root, filename string) (string, error) {
	return discoverCSVAny(root, filename)
}

func discoverCSVAny(root string, filenames ...string) (string, error) {
	if strings.TrimSpace(root) == "" {
		return "", errors.New("CSV root is required")
	}
	if len(filenames) == 0 {
		return "", errors.New("at least one CSV filename is required")
	}

	info, err := os.Stat(root)
	if err != nil {
		return "", fmt.Errorf("stat CSV root %q: %w", root, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("CSV root %q is not a directory", root)
	}

	matches := make([]string, 0, 1)
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("walk %q: %w", path, walkErr)
		}
		if entry.IsDir() {
			return nil
		}
		for _, filename := range filenames {
			if strings.EqualFold(entry.Name(), filename) {
				matches = append(matches, path)
				break
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}

	switch len(matches) {
	case 0:
		return "", MissingFileError{Filename: filenames[0], Root: root}
	case 1:
		return matches[0], nil
	default:
		slices.Sort(matches)
		return "", fmt.Errorf("found multiple CSV files matching %q under %q: %s", strings.Join(filenames, ", "), root, strings.Join(matches, ", "))
	}
}

func normalizeColumn(value string) string {
	var builder strings.Builder
	for _, r := range strings.ToLower(value) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}
