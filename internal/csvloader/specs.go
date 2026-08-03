package csvloader

func employeeSpec() csvSpec[Employee] {
	return csvSpec[Employee]{
		dataset: "Employees.csv",
		columns: []columnSpec{
			required("employee_id", "Employee ID", "ID"),
			required("first_name", "First Name"),
			optional("middle_name", "Middle Name"),
			required("last_name", "Last Name"),
			optional("preferred_name", "Preferred Name"),
			required("email", "Email"),
			required("department", "Department"),
			optional("division", "Division"),
			optional("business_unit", "Business Unit"),
			required("office", "Office"),
			optional("city", "City"),
			optional("state", "State"),
			optional("country", "Country"),
			optional("job_title", "Job Title"),
			optional("manager_id", "Manager ID"),
			optional("manager_name", "Manager Name"),
		},
		decode: func(row csvRow) (Employee, error) {
			id, err := row.requireValue("employee_id")
			if err != nil {
				return Employee{}, err
			}
			firstName, err := row.requireValue("first_name")
			if err != nil {
				return Employee{}, err
			}
			lastName, err := row.requireValue("last_name")
			if err != nil {
				return Employee{}, err
			}
			email, err := row.requireValue("email")
			if err != nil {
				return Employee{}, err
			}
			department, err := row.requireValue("department")
			if err != nil {
				return Employee{}, err
			}
			office, err := row.requireValue("office")
			if err != nil {
				return Employee{}, err
			}

			return Employee{
				ID:           id,
				FirstName:    firstName,
				MiddleName:   row.value("middle_name"),
				LastName:     lastName,
				Preferred:    row.value("preferred_name"),
				Email:        email,
				Department:   department,
				Division:     row.value("division"),
				BusinessUnit: row.value("business_unit"),
				Office:       office,
				City:         row.value("city"),
				State:        row.value("state"),
				Country:      row.value("country"),
				JobTitle:     row.value("job_title"),
				ManagerID:    row.value("manager_id"),
				ManagerName:  row.value("manager_name"),
			}, nil
		},
	}
}

func productSpec() csvSpec[Product] {
	return csvSpec[Product]{
		dataset: "Products.csv",
		columns: []columnSpec{
			required("product_id", "Product ID", "ID"),
			required("name", "Product Name", "Name"),
			optional("category", "Category"),
			optional("department", "Department"),
			optional("owner", "Owner"),
			optional("status", "Status"),
			optional("launch_date", "Launch Date"),
			optional("unit_price", "Unit Price"),
			optional("unit_cost", "Unit Cost"),
			optional("supplier", "Supplier"),
			optional("manufacturing_location", "Manufacturing Location"),
			optional("warranty", "Warranty"),
			optional("version", "Version"),
			optional("description", "Description"),
		},
		decode: func(row csvRow) (Product, error) {
			id, err := row.requireValue("product_id")
			if err != nil {
				return Product{}, err
			}
			name, err := row.requireValue("name")
			if err != nil {
				return Product{}, err
			}

			return Product{
				ID:                    id,
				Name:                  name,
				Category:              row.value("category"),
				Department:            row.value("department"),
				Owner:                 row.value("owner"),
				Status:                row.value("status"),
				LaunchDate:            row.value("launch_date"),
				UnitPrice:             row.value("unit_price"),
				UnitCost:              row.value("unit_cost"),
				Supplier:              row.value("supplier"),
				ManufacturingLocation: row.value("manufacturing_location"),
				Warranty:              row.value("warranty"),
				Version:               row.value("version"),
				Description:           row.value("description"),
			}, nil
		},
	}
}

func projectSpec() csvSpec[Project] {
	return csvSpec[Project]{
		dataset: "Projects.csv",
		columns: []columnSpec{
			required("project_id", "Project ID", "ID"),
			required("name", "Project Name", "Name"),
			optional("department", "Department"),
			optional("manager", "Manager"),
			optional("status", "Status"),
			optional("priority", "Priority"),
			optional("start_date", "Start Date"),
			optional("target_end_date", "Target End Date"),
			optional("budget", "Budget"),
			optional("primary_products", "Primary Products"),
			optional("office", "Office"),
			optional("description", "Description"),
		},
		decode: func(row csvRow) (Project, error) {
			id, err := row.requireValue("project_id")
			if err != nil {
				return Project{}, err
			}
			name, err := row.requireValue("name")
			if err != nil {
				return Project{}, err
			}

			return Project{
				ID:              id,
				Name:            name,
				Department:      row.value("department"),
				Manager:         row.value("manager"),
				Status:          row.value("status"),
				Priority:        row.value("priority"),
				StartDate:       row.value("start_date"),
				TargetEndDate:   row.value("target_end_date"),
				Budget:          row.value("budget"),
				PrimaryProducts: row.value("primary_products"),
				Office:          row.value("office"),
				Description:     row.value("description"),
			}, nil
		},
	}
}

func supplierSpec() csvSpec[Supplier] {
	return csvSpec[Supplier]{
		dataset: "Suppliers.csv",
		columns: []columnSpec{
			required("supplier_id", "Supplier ID", "ID"),
			required("company_name", "Supplier Name", "Company Name", "Name"),
			optional("category", "Category"),
			optional("contact_name", "Contact Name"),
			optional("email", "Email"),
			optional("phone", "Phone"),
			optional("country", "Country"),
			optional("city", "City"),
			optional("primary_products", "Primary Products"),
			optional("contract_start", "Contract Start"),
			optional("contract_end", "Contract End"),
			optional("annual_spend", "Annual Spend"),
			optional("risk_level", "Risk Level"),
			optional("status", "Status"),
			optional("description", "Description"),
		},
		decode: func(row csvRow) (Supplier, error) {
			id, err := row.requireValue("supplier_id")
			if err != nil {
				return Supplier{}, err
			}
			companyName, err := row.requireValue("company_name")
			if err != nil {
				return Supplier{}, err
			}

			return Supplier{
				ID:              id,
				CompanyName:     companyName,
				Category:        row.value("category"),
				ContactName:     row.value("contact_name"),
				Email:           row.value("email"),
				Phone:           row.value("phone"),
				Country:         row.value("country"),
				City:            row.value("city"),
				PrimaryProducts: row.value("primary_products"),
				ContractStart:   row.value("contract_start"),
				ContractEnd:     row.value("contract_end"),
				AnnualSpend:     row.value("annual_spend"),
				RiskLevel:       row.value("risk_level"),
				Status:          row.value("status"),
				Description:     row.value("description"),
			}, nil
		},
	}
}

func customerSpec() csvSpec[Customer] {
	return csvSpec[Customer]{
		dataset: "Customers.csv",
		columns: []columnSpec{
			required("customer_id", "Customer ID", "ID"),
			required("company_name", "Customer Name", "Company Name", "Name"),
			optional("industry", "Industry"),
			optional("contact_name", "Contact Name"),
			optional("email", "Email"),
			optional("phone", "Phone"),
			optional("country", "Country"),
			optional("city", "City"),
			optional("primary_products", "Primary Products"),
			optional("customer_since", "Customer Since"),
			optional("annual_revenue", "Annual Revenue"),
			optional("account_tier", "Account Tier"),
			optional("status", "Status"),
			optional("support_level", "Support Level"),
			optional("description", "Description"),
		},
		decode: func(row csvRow) (Customer, error) {
			id, err := row.requireValue("customer_id")
			if err != nil {
				return Customer{}, err
			}
			companyName, err := row.requireValue("company_name")
			if err != nil {
				return Customer{}, err
			}

			return Customer{
				ID:              id,
				CompanyName:     companyName,
				Industry:        row.value("industry"),
				ContactName:     row.value("contact_name"),
				Email:           row.value("email"),
				Phone:           row.value("phone"),
				Country:         row.value("country"),
				City:            row.value("city"),
				PrimaryProducts: row.value("primary_products"),
				CustomerSince:   row.value("customer_since"),
				AnnualRevenue:   row.value("annual_revenue"),
				AccountTier:     row.value("account_tier"),
				Status:          row.value("status"),
				SupportLevel:    row.value("support_level"),
				Description:     row.value("description"),
			}, nil
		},
	}
}

func officeLocationSpec() csvSpec[OfficeLocation] {
	return csvSpec[OfficeLocation]{
		dataset: "OfficeLocations.csv",
		columns: []columnSpec{
			required("office_id", "Office ID", "ID"),
			required("name", "Office Name", "Name"),
			optional("type", "Type"),
			optional("country", "Country"),
			optional("city", "City"),
			optional("address", "Address"),
			optional("postal_code", "Postal Code"),
			optional("time_zone", "Time Zone"),
			optional("employee_capacity", "Employee Capacity"),
			optional("main_departments", "Main Departments"),
			optional("opened_date", "Opened Date"),
			optional("status", "Status"),
			optional("description", "Description"),
		},
		decode: func(row csvRow) (OfficeLocation, error) {
			id, err := row.requireValue("office_id")
			if err != nil {
				return OfficeLocation{}, err
			}
			name, err := row.requireValue("name")
			if err != nil {
				return OfficeLocation{}, err
			}

			return OfficeLocation{
				ID:               id,
				Name:             name,
				Type:             row.value("type"),
				Country:          row.value("country"),
				City:             row.value("city"),
				Address:          row.value("address"),
				PostalCode:       row.value("postal_code"),
				TimeZone:         row.value("time_zone"),
				EmployeeCapacity: row.value("employee_capacity"),
				MainDepartments:  row.value("main_departments"),
				OpenedDate:       row.value("opened_date"),
				Status:           row.value("status"),
				Description:      row.value("description"),
			}, nil
		},
	}
}
