package db

import "log"

func runMigrations() {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS customers (
			id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, industry TEXT DEFAULT '',
			phone TEXT DEFAULT '', email TEXT DEFAULT '', website TEXT DEFAULT '', address TEXT DEFAULT '',
			notes TEXT DEFAULT '', created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS contacts (
			id INTEGER PRIMARY KEY AUTOINCREMENT, customer_id INTEGER NOT NULL, name TEXT NOT NULL,
			title TEXT DEFAULT '', phone TEXT DEFAULT '', email TEXT DEFAULT '', department TEXT DEFAULT '',
			is_primary INTEGER DEFAULT 0, notes TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS projects (
			id INTEGER PRIMARY KEY AUTOINCREMENT, customer_id INTEGER NOT NULL, name TEXT NOT NULL,
			description TEXT DEFAULT '', status TEXT DEFAULT 'active', start_date TEXT DEFAULT '',
			end_date TEXT DEFAULT '', budget REAL DEFAULT 0, notes TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS products (
			id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, model TEXT DEFAULT '',
			description TEXT DEFAULT '', unit_price REAL DEFAULT 0, unit TEXT DEFAULT '',
			category TEXT DEFAULT '', notes TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS contracts (
			id INTEGER PRIMARY KEY AUTOINCREMENT, customer_id INTEGER NOT NULL, project_id INTEGER,
			contract_no TEXT DEFAULT '', name TEXT NOT NULL, amount REAL DEFAULT 0,
			status TEXT DEFAULT 'draft', start_date TEXT DEFAULT '', end_date TEXT DEFAULT '', notes TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE CASCADE,
			FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL
		)`,
		`CREATE TABLE IF NOT EXISTS invoices (
			id INTEGER PRIMARY KEY AUTOINCREMENT, contract_id INTEGER, customer_id INTEGER NOT NULL,
			invoice_no TEXT DEFAULT '', amount REAL DEFAULT 0, tax_amount REAL DEFAULT 0,
			total_amount REAL DEFAULT 0, status TEXT DEFAULT 'issued',
			issue_date TEXT DEFAULT '', due_date TEXT DEFAULT '', notes TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (contract_id) REFERENCES contracts(id) ON DELETE SET NULL,
			FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS invoice_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT, invoice_id INTEGER NOT NULL, product_id INTEGER NOT NULL,
			quantity REAL DEFAULT 1, unit_price REAL DEFAULT 0, amount REAL DEFAULT 0,
			FOREIGN KEY (invoice_id) REFERENCES invoices(id) ON DELETE CASCADE,
			FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS payments (
			id INTEGER PRIMARY KEY AUTOINCREMENT, customer_id INTEGER NOT NULL,
			contract_id INTEGER, invoice_id INTEGER,
			amount REAL NOT NULL DEFAULT 0, payment_method TEXT DEFAULT 'bank_transfer',
			payment_date TEXT DEFAULT '', notes TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE CASCADE,
			FOREIGN KEY (contract_id) REFERENCES contracts(id) ON DELETE SET NULL,
			FOREIGN KEY (invoice_id) REFERENCES invoices(id) ON DELETE SET NULL
		)`,
	}
	for _, m := range migrations {
		if _, err := DB.Exec(m); err != nil {
			log.Fatalf("Migration failed: %v\nSQL: %s", err, m)
		}
	}
	// Soft migrations — ignore errors (columns may already exist)
	DB.Exec(`ALTER TABLE products ADD COLUMN model TEXT DEFAULT ''`)
}
