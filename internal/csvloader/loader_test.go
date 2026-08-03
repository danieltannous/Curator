package csvloader

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadEmployees(t *testing.T) {
	t.Parallel()

	root := writeCSV(t, employeesFile, strings.Join([]string{
		"employee_id,first_name,middle_name,last_name,preferred_name,email,department,division,business_unit,office,city,state,country,job_title,manager_id,manager_name",
		"E1,Ada,,Lovelace,Ada,ada@example.com,Engineering,Product,Automation,London,London,,United Kingdom,Engineer,M1,Grace Hopper",
	}, "\n"))

	employees, err := LoadEmployees(root)
	if err != nil {
		t.Fatalf("LoadEmployees returned error: %v", err)
	}
	if len(employees) != 1 {
		t.Fatalf("employees = %d, want 1", len(employees))
	}
	if employees[0].ID != "E1" || employees[0].Department != "Engineering" || employees[0].Office != "London" {
		t.Fatalf("unexpected employee: %#v", employees[0])
	}
}

func TestLoadProducts(t *testing.T) {
	t.Parallel()

	root := writeCSV(t, productsFile, strings.Join([]string{
		"Product ID,Name,Category,Department,Owner,Status,Launch Date,Unit Price,Unit Cost,Supplier,Manufacturing Location,Warranty,Version,Description",
		"PRD-001,AtlasBot X1,Industrial Robot,R&D,Project Falcon,Active,2024-02-15,18500,11200,Precision Robotics Ltd,Manchester,36 Months,v2.1,Warehouse robot",
	}, "\n"))

	products, err := LoadProducts(root)
	if err != nil {
		t.Fatalf("LoadProducts returned error: %v", err)
	}
	if len(products) != 1 {
		t.Fatalf("products = %d, want 1", len(products))
	}
	if products[0].ID != "PRD-001" || products[0].Supplier != "Precision Robotics Ltd" {
		t.Fatalf("unexpected product: %#v", products[0])
	}
}

func TestLoadProjects(t *testing.T) {
	t.Parallel()

	root := writeCSV(t, projectsFile, strings.Join([]string{
		"Project ID,Name,Department,Manager,Status,Priority,Start Date,Target End Date,Budget,Primary Products,Office,Description",
		"PRJ-001,Project Falcon,Research & Development,TBD,Active,Critical,2024-01-15,2026-12-31,4200000,AtlasBot X1,Manchester,Robotics platform",
	}, "\n"))

	projects, err := LoadProjects(root)
	if err != nil {
		t.Fatalf("LoadProjects returned error: %v", err)
	}
	if len(projects) != 1 {
		t.Fatalf("projects = %d, want 1", len(projects))
	}
	if projects[0].ID != "PRJ-001" || projects[0].PrimaryProducts != "AtlasBot X1" {
		t.Fatalf("unexpected project: %#v", projects[0])
	}
}

func TestLoadSuppliers(t *testing.T) {
	t.Parallel()

	root := writeCSV(t, suppliersFile, strings.Join([]string{
		"Supplier ID,Company Name,Category,Contact Name,Email,Phone,Country,City,Primary Products,Contract Start,Contract End,Annual Spend,Risk Level,Status,Description",
		"SUP-001,Precision Robotics Ltd,Components,James Walker,j.walker@example.com,+44 161 555 1001,United Kingdom,Manchester,AtlasBot X1,2022-01-15,2027-01-14,1850000,Low,Preferred,Robotics supplier",
	}, "\n"))

	suppliers, err := LoadSuppliers(root)
	if err != nil {
		t.Fatalf("LoadSuppliers returned error: %v", err)
	}
	if len(suppliers) != 1 {
		t.Fatalf("suppliers = %d, want 1", len(suppliers))
	}
	if suppliers[0].ID != "SUP-001" || suppliers[0].CompanyName != "Precision Robotics Ltd" {
		t.Fatalf("unexpected supplier: %#v", suppliers[0])
	}
}

func TestLoadSuppliersUsesAtlasExportFilename(t *testing.T) {
	t.Parallel()

	root := writeCSV(t, atlasSuppliersExportFile, strings.Join([]string{
		"Supplier ID,Company Name,Category,Primary Contact",
		"SUP-001,Precision Robotics Ltd,Components,James Walker",
	}, "\n"))

	suppliers, err := LoadSuppliers(root)
	if err != nil {
		t.Fatalf("LoadSuppliers returned error: %v", err)
	}
	if len(suppliers) != 1 {
		t.Fatalf("suppliers = %d, want 1", len(suppliers))
	}
	if suppliers[0].ID != "SUP-001" || suppliers[0].CompanyName != "Precision Robotics Ltd" {
		t.Fatalf("unexpected supplier: %#v", suppliers[0])
	}
}

func TestLoadCustomers(t *testing.T) {
	t.Parallel()

	root := writeCSV(t, customersFile, strings.Join([]string{
		"Customer ID,Company Name,Industry,Contact Name,Email,Phone,Country,City,Primary Products,Customer Since,Annual Revenue,Account Tier,Status,Support Level,Description",
		"CUS-001,Apex Automotive Ltd,Manufacturing,Emma Wilson,e.wilson@example.com,+44 121 555 1101,United Kingdom,Birmingham,AtlasBot X1,2022-03-14,1850000,Enterprise,Active,Priority,Major account",
	}, "\n"))

	customers, err := LoadCustomers(root)
	if err != nil {
		t.Fatalf("LoadCustomers returned error: %v", err)
	}
	if len(customers) != 1 {
		t.Fatalf("customers = %d, want 1", len(customers))
	}
	if customers[0].ID != "CUS-001" || customers[0].AccountTier != "Enterprise" {
		t.Fatalf("unexpected customer: %#v", customers[0])
	}
}

func TestLoadOfficeLocations(t *testing.T) {
	t.Parallel()

	root := writeCSV(t, officeLocationsFile, strings.Join([]string{
		"Office ID,Name,Type,Country,City,Address,Postal Code,Time Zone,Employee Capacity,Main Departments,Opened Date,Status,Description",
		"OFF-001,London Headquarters,Headquarters,United Kingdom,London,\"25 Canary Wharf, E14 5AB\",E14 5AB,Europe/London,180,\"Executive; Finance\",2014-03-15,Active,Global HQ",
	}, "\n"))

	offices, err := LoadOfficeLocations(root)
	if err != nil {
		t.Fatalf("LoadOfficeLocations returned error: %v", err)
	}
	if len(offices) != 1 {
		t.Fatalf("offices = %d, want 1", len(offices))
	}
	if offices[0].ID != "OFF-001" || offices[0].City != "London" {
		t.Fatalf("unexpected office location: %#v", offices[0])
	}
}

func TestLoadAll(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeCSVAt(t, root, employeesFile, strings.Join([]string{
		"employee_id,first_name,last_name,email,department,office",
		"E1,Ada,Lovelace,ada@example.com,Engineering,London",
	}, "\n"))
	writeCSVAt(t, root, productsFile, strings.Join([]string{
		"Product ID,Name",
		"PRD-001,AtlasBot X1",
	}, "\n"))
	writeCSVAt(t, root, projectsFile, strings.Join([]string{
		"Project ID,Name",
		"PRJ-001,Project Falcon",
	}, "\n"))
	writeCSVAt(t, root, suppliersFile, strings.Join([]string{
		"Supplier ID,Company Name",
		"SUP-001,Precision Robotics Ltd",
	}, "\n"))
	writeCSVAt(t, root, customersFile, strings.Join([]string{
		"Customer ID,Company Name",
		"CUS-001,Apex Automotive Ltd",
	}, "\n"))
	writeCSVAt(t, root, officeLocationsFile, strings.Join([]string{
		"Office ID,Name",
		"OFF-001,London Headquarters",
	}, "\n"))

	data, err := LoadAll(root)
	if err != nil {
		t.Fatalf("LoadAll returned error: %v", err)
	}

	counts := data.Counts()
	if counts.Employees != 1 || counts.Products != 1 || counts.Projects != 1 ||
		counts.Suppliers != 1 || counts.Customers != 1 || counts.OfficeLocations != 1 {
		t.Fatalf("unexpected counts: %#v", counts)
	}
}

func TestLoadAllReportsMissingCSV(t *testing.T) {
	t.Parallel()

	_, err := LoadAll(t.TempDir())
	if err == nil {
		t.Fatal("LoadAll succeeded with no CSV files")
	}

	var missing MissingFileError
	if !errors.As(err, &missing) {
		t.Fatalf("error = %v, want MissingFileError", err)
	}
	if missing.Filename != employeesFile {
		t.Fatalf("missing filename = %q, want %q", missing.Filename, employeesFile)
	}
}

func TestLoaderValidatesRequiredColumns(t *testing.T) {
	t.Parallel()

	root := writeCSV(t, productsFile, strings.Join([]string{
		"Product ID,Category",
		"PRD-001,Industrial Robot",
	}, "\n"))

	_, err := LoadProducts(root)
	if err == nil {
		t.Fatal("LoadProducts succeeded with a missing required column")
	}
	if !strings.Contains(err.Error(), "missing required column") {
		t.Fatalf("error = %v, want missing required column message", err)
	}
}

func TestLoaderValidatesRequiredValues(t *testing.T) {
	t.Parallel()

	root := writeCSV(t, officeLocationsFile, strings.Join([]string{
		"Office ID,Name",
		",London Headquarters",
	}, "\n"))

	_, err := LoadOfficeLocations(root)
	if err == nil {
		t.Fatal("LoadOfficeLocations succeeded with an empty required value")
	}
	if !strings.Contains(err.Error(), "required value") {
		t.Fatalf("error = %v, want required value message", err)
	}
}

func writeCSV(t *testing.T, filename, content string) string {
	t.Helper()

	root := t.TempDir()
	writeCSVAt(t, root, filepath.Join("nested", filename), content)
	return root
}

func writeCSVAt(t *testing.T, root, filename, content string) {
	t.Helper()

	path := filepath.Join(root, filename)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create fixture directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(content+"\n"), 0o644); err != nil {
		t.Fatalf("write fixture CSV: %v", err)
	}
}
