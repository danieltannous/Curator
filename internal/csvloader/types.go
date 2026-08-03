package csvloader

// CoreData contains all Atlas core data records loaded from CSV files.
type CoreData struct {
	Employees       []Employee
	Products        []Product
	Projects        []Project
	Suppliers       []Supplier
	Customers       []Customer
	OfficeLocations []OfficeLocation
}

// Counts returns record counts for each loaded core data file.
func (data CoreData) Counts() RecordCounts {
	return RecordCounts{
		Employees:       len(data.Employees),
		Products:        len(data.Products),
		Projects:        len(data.Projects),
		Suppliers:       len(data.Suppliers),
		Customers:       len(data.Customers),
		OfficeLocations: len(data.OfficeLocations),
	}
}

// RecordCounts summarizes loaded record counts.
type RecordCounts struct {
	Employees       int
	Products        int
	Projects        int
	Suppliers       int
	Customers       int
	OfficeLocations int
}

// Employee is a strongly typed row from Employees.csv.
type Employee struct {
	ID           string
	FirstName    string
	MiddleName   string
	LastName     string
	Preferred    string
	Email        string
	Department   string
	Division     string
	BusinessUnit string
	Office       string
	City         string
	State        string
	Country      string
	JobTitle     string
	ManagerID    string
	ManagerName  string
}

// Product is a strongly typed row from Products.csv.
type Product struct {
	ID                    string
	Name                  string
	Category              string
	Department            string
	Owner                 string
	Status                string
	LaunchDate            string
	UnitPrice             string
	UnitCost              string
	Supplier              string
	ManufacturingLocation string
	Warranty              string
	Version               string
	Description           string
}

// Project is a strongly typed row from Projects.csv.
type Project struct {
	ID              string
	Name            string
	Department      string
	Manager         string
	Status          string
	Priority        string
	StartDate       string
	TargetEndDate   string
	Budget          string
	PrimaryProducts string
	Office          string
	Description     string
}

// Supplier is a strongly typed row from Suppliers.csv.
type Supplier struct {
	ID              string
	CompanyName     string
	Category        string
	ContactName     string
	Email           string
	Phone           string
	Country         string
	City            string
	PrimaryProducts string
	ContractStart   string
	ContractEnd     string
	AnnualSpend     string
	RiskLevel       string
	Status          string
	Description     string
}

// Customer is a strongly typed row from Customers.csv.
type Customer struct {
	ID              string
	CompanyName     string
	Industry        string
	ContactName     string
	Email           string
	Phone           string
	Country         string
	City            string
	PrimaryProducts string
	CustomerSince   string
	AnnualRevenue   string
	AccountTier     string
	Status          string
	SupportLevel    string
	Description     string
}

// OfficeLocation is a strongly typed row from OfficeLocations.csv.
type OfficeLocation struct {
	ID               string
	Name             string
	Type             string
	Country          string
	City             string
	Address          string
	PostalCode       string
	TimeZone         string
	EmployeeCapacity string
	MainDepartments  string
	OpenedDate       string
	Status           string
	Description      string
}
