package models

import (
	"database/sql"
	"time"

	"crm-go/db"
)

type Invoice struct {
	ID          int64
	ContractID  *int64 // nullable
	CustomerID  int64
	InvoiceNo   string
	Amount      float64
	TaxAmount   float64
	TotalAmount float64
	Status      string
	IssueDate   string
	DueDate     string
	Notes       string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CustomerName string
	ContractName string
}

type InvoiceItem struct {
	ID        int64
	InvoiceID int64
	ProductID int64
	Quantity  float64
	UnitPrice float64
	Amount    float64
	// Joined
	ProductName string
	Model       string
	Unit        string
}

func ListInvoices(search string, offset, limit int) ([]Invoice, error) {
	var rows *sql.Rows
	var err error
	query := `SELECT iv.id, iv.contract_id, iv.customer_id, iv.invoice_no, iv.amount, iv.tax_amount, iv.total_amount, iv.status, iv.issue_date, iv.due_date, iv.notes, iv.created_at, iv.updated_at, cu.name, COALESCE(ct.name, '')
		FROM invoices iv JOIN customers cu ON iv.customer_id = cu.id LEFT JOIN contracts ct ON iv.contract_id = ct.id`
	if search != "" {
		query += ` WHERE iv.invoice_no LIKE ? OR cu.name LIKE ? OR iv.status LIKE ?`
		query += ` ORDER BY iv.updated_at DESC LIMIT ? OFFSET ?`
		rows, err = db.DB.Query(query, "%"+search+"%", "%"+search+"%", "%"+search+"%", limit, offset)
	} else {
		query += ` ORDER BY iv.updated_at DESC LIMIT ? OFFSET ?`
		rows, err = db.DB.Query(query, limit, offset)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invoices []Invoice
	for rows.Next() {
		var iv Invoice
		rows.Scan(&iv.ID, &iv.ContractID, &iv.CustomerID, &iv.InvoiceNo, &iv.Amount, &iv.TaxAmount, &iv.TotalAmount, &iv.Status, &iv.IssueDate, &iv.DueDate, &iv.Notes, &iv.CreatedAt, &iv.UpdatedAt, &iv.CustomerName, &iv.ContractName)
		invoices = append(invoices, iv)
	}
	return invoices, rows.Err()
}

func GetInvoice(id int64) (*Invoice, error) {
	iv := &Invoice{}
	err := db.DB.QueryRow(
		`SELECT iv.id, iv.contract_id, iv.customer_id, iv.invoice_no, iv.amount, iv.tax_amount, iv.total_amount, iv.status, iv.issue_date, iv.due_date, iv.notes, iv.created_at, iv.updated_at, cu.name, COALESCE(ct.name, '')
		 FROM invoices iv JOIN customers cu ON iv.customer_id = cu.id LEFT JOIN contracts ct ON iv.contract_id = ct.id WHERE iv.id = ?`, id,
	).Scan(&iv.ID, &iv.ContractID, &iv.CustomerID, &iv.InvoiceNo, &iv.Amount, &iv.TaxAmount, &iv.TotalAmount, &iv.Status, &iv.IssueDate, &iv.DueDate, &iv.Notes, &iv.CreatedAt, &iv.UpdatedAt, &iv.CustomerName, &iv.ContractName)
	if err != nil {
		return nil, err
	}
	return iv, nil
}

func CreateInvoice(iv *Invoice) error {
	if iv.TotalAmount == 0 {
		iv.TotalAmount = iv.Amount + iv.TaxAmount
	}
	result, err := db.DB.Exec(
		`INSERT INTO invoices (contract_id, customer_id, invoice_no, amount, tax_amount, total_amount, status, issue_date, due_date, notes)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		iv.ContractID, iv.CustomerID, iv.InvoiceNo, iv.Amount, iv.TaxAmount, iv.TotalAmount, iv.Status, iv.IssueDate, iv.DueDate, iv.Notes,
	)
	if err != nil {
		return err
	}
	iv.ID, _ = result.LastInsertId()
	return nil
}

func UpdateInvoice(iv *Invoice) error {
	if iv.TotalAmount == 0 {
		iv.TotalAmount = iv.Amount + iv.TaxAmount
	}
	_, err := db.DB.Exec(
		`UPDATE invoices SET contract_id=?, customer_id=?, invoice_no=?, amount=?, tax_amount=?, total_amount=?, status=?, issue_date=?, due_date=?, notes=?, updated_at=CURRENT_TIMESTAMP
		 WHERE id=?`,
		iv.ContractID, iv.CustomerID, iv.InvoiceNo, iv.Amount, iv.TaxAmount, iv.TotalAmount, iv.Status, iv.IssueDate, iv.DueDate, iv.Notes, iv.ID,
	)
	return err
}

func DeleteInvoice(id int64) error {
	_, err := db.DB.Exec("DELETE FROM invoices WHERE id=?", id)
	return err
}

func CountInvoices(search string) (int, error) {
	var count int
	var err error
	if search != "" {
		err = db.DB.QueryRow(
			`SELECT COUNT(*) FROM invoices iv JOIN customers cu ON iv.customer_id = cu.id
			 WHERE iv.invoice_no LIKE ? OR cu.name LIKE ? OR iv.status LIKE ?`,
			"%"+search+"%", "%"+search+"%", "%"+search+"%",
		).Scan(&count)
	} else {
		err = db.DB.QueryRow("SELECT COUNT(*) FROM invoices").Scan(&count)
	}
	return count, err
}

func InvoicesByCustomer(customerID int64) ([]Invoice, error) {
	rows, err := db.DB.Query(
		`SELECT iv.id, iv.contract_id, iv.customer_id, iv.invoice_no, iv.amount, iv.tax_amount, iv.total_amount, iv.status, iv.issue_date, iv.due_date, iv.notes, iv.created_at, iv.updated_at, COALESCE(ct.name, '')
		 FROM invoices iv LEFT JOIN contracts ct ON iv.contract_id = ct.id WHERE iv.customer_id = ? ORDER BY iv.updated_at DESC`, customerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Invoice
	for rows.Next() {
		var iv Invoice
		rows.Scan(&iv.ID, &iv.ContractID, &iv.CustomerID, &iv.InvoiceNo, &iv.Amount, &iv.TaxAmount, &iv.TotalAmount, &iv.Status, &iv.IssueDate, &iv.DueDate, &iv.Notes, &iv.CreatedAt, &iv.UpdatedAt, &iv.ContractName)
		list = append(list, iv)
	}
	return list, rows.Err()
}

func InvoicesByContract(contractID int64) ([]Invoice, error) {
	rows, err := db.DB.Query(
		`SELECT id, contract_id, customer_id, invoice_no, amount, tax_amount, total_amount, status, issue_date, due_date, notes, created_at, updated_at
		 FROM invoices WHERE contract_id = ? ORDER BY updated_at DESC`, contractID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Invoice
	for rows.Next() {
		var iv Invoice
		rows.Scan(&iv.ID, &iv.ContractID, &iv.CustomerID, &iv.InvoiceNo, &iv.Amount, &iv.TaxAmount, &iv.TotalAmount, &iv.Status, &iv.IssueDate, &iv.DueDate, &iv.Notes, &iv.CreatedAt, &iv.UpdatedAt)
		list = append(list, iv)
	}
	return list, rows.Err()
}

// InvoiceItems

func GetInvoiceItems(invoiceID int64) ([]InvoiceItem, error) {
	rows, err := db.DB.Query(
		`SELECT ii.id, ii.invoice_id, ii.product_id, ii.quantity, ii.unit_price, ii.amount, p.name, p.model, p.unit
		 FROM invoice_items ii JOIN products p ON ii.product_id = p.id WHERE ii.invoice_id = ?`, invoiceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []InvoiceItem
	for rows.Next() {
		var it InvoiceItem
		rows.Scan(&it.ID, &it.InvoiceID, &it.ProductID, &it.Quantity, &it.UnitPrice, &it.Amount, &it.ProductName, &it.Model, &it.Unit)
		items = append(items, it)
	}
	return items, rows.Err()
}

func AddInvoiceItem(it *InvoiceItem) error {
	if it.Amount == 0 {
		it.Amount = it.Quantity * it.UnitPrice
	}
	result, err := db.DB.Exec(
		`INSERT INTO invoice_items (invoice_id, product_id, quantity, unit_price, amount) VALUES (?, ?, ?, ?, ?)`,
		it.InvoiceID, it.ProductID, it.Quantity, it.UnitPrice, it.Amount,
	)
	if err != nil {
		return err
	}
	it.ID, _ = result.LastInsertId()
	return nil
}

func DeleteInvoiceItem(id int64) error {
	_, err := db.DB.Exec("DELETE FROM invoice_items WHERE id=?", id)
	return err
}

func DeleteInvoiceItemsByInvoice(invoiceID int64) error {
	_, err := db.DB.Exec("DELETE FROM invoice_items WHERE invoice_id=?", invoiceID)
	return err
}

func InvoicesByProduct(productID int64) ([]Invoice, error) {
	rows, err := db.DB.Query(
		`SELECT DISTINCT iv.id, iv.contract_id, iv.customer_id, iv.invoice_no, iv.amount, iv.tax_amount, iv.total_amount, iv.status, iv.issue_date, iv.due_date, iv.notes, iv.created_at, iv.updated_at, cu.name, COALESCE(ct.name, '')
		 FROM invoices iv
		 JOIN invoice_items ii ON iv.id = ii.invoice_id
		 JOIN customers cu ON iv.customer_id = cu.id
		 LEFT JOIN contracts ct ON iv.contract_id = ct.id
		 WHERE ii.product_id = ? ORDER BY iv.updated_at DESC`, productID,
	)
	if err != nil { return nil, err }
	defer rows.Close()
	var list []Invoice
	for rows.Next() {
		var iv Invoice
		rows.Scan(&iv.ID, &iv.ContractID, &iv.CustomerID, &iv.InvoiceNo, &iv.Amount, &iv.TaxAmount, &iv.TotalAmount, &iv.Status, &iv.IssueDate, &iv.DueDate, &iv.Notes, &iv.CreatedAt, &iv.UpdatedAt, &iv.CustomerName, &iv.ContractName)
		list = append(list, iv)
	}
	return list, rows.Err()
}

func GetInvoiceItemsByContract(contractID int64) ([]InvoiceItem, error) {
	rows, err := db.DB.Query(
		`SELECT ii.id, ii.invoice_id, ii.product_id, ii.quantity, ii.unit_price, ii.amount, p.name, p.model, p.unit
		 FROM invoice_items ii JOIN products p ON ii.product_id = p.id
		 JOIN invoices iv ON ii.invoice_id = iv.id
		 WHERE iv.contract_id = ? ORDER BY p.name`, contractID,
	)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []InvoiceItem
	for rows.Next() {
		var it InvoiceItem
		rows.Scan(&it.ID, &it.InvoiceID, &it.ProductID, &it.Quantity, &it.UnitPrice, &it.Amount, &it.ProductName, &it.Model, &it.Unit)
		items = append(items, it)
	}
	return items, rows.Err()
}
