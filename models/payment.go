package models

import (
	"database/sql"
	"time"

	"crm-go/db"
)

type Payment struct {
	ID            int64
	CustomerID    int64
	ContractID    *int64
	InvoiceID     *int64
	Amount        float64
	PaymentMethod string
	PaymentDate   string
	Notes         string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	CustomerName  string
	ContractName  string
	InvoiceNo     string
}

func ListPayments(search string, offset, limit int) ([]Payment, error) {
	var rows *sql.Rows
	var err error
	query := `SELECT p.id, p.customer_id, p.contract_id, p.invoice_id, p.amount, p.payment_method, p.payment_date, p.notes, p.created_at, p.updated_at, cu.name, COALESCE(ct.name,''), COALESCE(iv.invoice_no,'')
		FROM payments p JOIN customers cu ON p.customer_id = cu.id LEFT JOIN contracts ct ON p.contract_id = ct.id LEFT JOIN invoices iv ON p.invoice_id = iv.id`
	if search != "" {
		query += ` WHERE cu.name LIKE ? OR p.payment_method LIKE ? OR p.notes LIKE ?`
		query += ` ORDER BY p.payment_date DESC, p.updated_at DESC LIMIT ? OFFSET ?`
		rows, err = db.DB.Query(query, "%"+search+"%", "%"+search+"%", "%"+search+"%", limit, offset)
	} else {
		query += ` ORDER BY p.payment_date DESC, p.updated_at DESC LIMIT ? OFFSET ?`
		rows, err = db.DB.Query(query, limit, offset)
	}
	if err != nil { return nil, err }
	defer rows.Close()
	var list []Payment
	for rows.Next() {
		var p Payment
		rows.Scan(&p.ID, &p.CustomerID, &p.ContractID, &p.InvoiceID, &p.Amount, &p.PaymentMethod, &p.PaymentDate, &p.Notes, &p.CreatedAt, &p.UpdatedAt, &p.CustomerName, &p.ContractName, &p.InvoiceNo)
		list = append(list, p)
	}
	return list, rows.Err()
}

func GetPayment(id int64) (*Payment, error) {
	p := &Payment{}
	err := db.DB.QueryRow(
		`SELECT p.id, p.customer_id, p.contract_id, p.invoice_id, p.amount, p.payment_method, p.payment_date, p.notes, p.created_at, p.updated_at, cu.name, COALESCE(ct.name,''), COALESCE(iv.invoice_no,'')
		 FROM payments p JOIN customers cu ON p.customer_id = cu.id LEFT JOIN contracts ct ON p.contract_id = ct.id LEFT JOIN invoices iv ON p.invoice_id = iv.id WHERE p.id = ?`, id,
	).Scan(&p.ID, &p.CustomerID, &p.ContractID, &p.InvoiceID, &p.Amount, &p.PaymentMethod, &p.PaymentDate, &p.Notes, &p.CreatedAt, &p.UpdatedAt, &p.CustomerName, &p.ContractName, &p.InvoiceNo)
	if err != nil { return nil, err }
	return p, nil
}

func CreatePayment(p *Payment) error {
	result, err := db.DB.Exec(
		`INSERT INTO payments (customer_id, contract_id, invoice_id, amount, payment_method, payment_date, notes) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.CustomerID, p.ContractID, p.InvoiceID, p.Amount, p.PaymentMethod, p.PaymentDate, p.Notes,
	)
	if err != nil { return err }
	p.ID, _ = result.LastInsertId()
	return nil
}

func UpdatePayment(p *Payment) error {
	_, err := db.DB.Exec(
		`UPDATE payments SET customer_id=?, contract_id=?, invoice_id=?, amount=?, payment_method=?, payment_date=?, notes=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		p.CustomerID, p.ContractID, p.InvoiceID, p.Amount, p.PaymentMethod, p.PaymentDate, p.Notes, p.ID,
	)
	return err
}

func DeletePayment(id int64) error {
	_, err := db.DB.Exec("DELETE FROM payments WHERE id=?", id)
	return err
}

func CountPayments(search string) (int, error) {
	var count int
	var err error
	if search != "" {
		err = db.DB.QueryRow(`SELECT COUNT(*) FROM payments p JOIN customers cu ON p.customer_id = cu.id WHERE cu.name LIKE ? OR p.payment_method LIKE ?`, "%"+search+"%", "%"+search+"%").Scan(&count)
	} else {
		err = db.DB.QueryRow("SELECT COUNT(*) FROM payments").Scan(&count)
	}
	return count, err
}

func PaymentsByCustomer(customerID int64) ([]Payment, error) {
	rows, err := db.DB.Query(
		`SELECT p.id, p.customer_id, p.contract_id, p.invoice_id, p.amount, p.payment_method, p.payment_date, p.notes, p.created_at, p.updated_at, COALESCE(ct.name,''), COALESCE(iv.invoice_no,'')
		 FROM payments p LEFT JOIN contracts ct ON p.contract_id = ct.id LEFT JOIN invoices iv ON p.invoice_id = iv.id WHERE p.customer_id = ? ORDER BY p.payment_date DESC`, customerID,
	)
	if err != nil { return nil, err }
	defer rows.Close()
	var list []Payment
	for rows.Next() {
		var p Payment
		rows.Scan(&p.ID, &p.CustomerID, &p.ContractID, &p.InvoiceID, &p.Amount, &p.PaymentMethod, &p.PaymentDate, &p.Notes, &p.CreatedAt, &p.UpdatedAt, &p.ContractName, &p.InvoiceNo)
		list = append(list, p)
	}
	return list, rows.Err()
}

func PaymentsByContract(contractID int64) ([]Payment, error) {
	rows, err := db.DB.Query(`SELECT id, customer_id, contract_id, invoice_id, amount, payment_method, payment_date, notes, created_at, updated_at FROM payments WHERE contract_id = ? ORDER BY payment_date DESC`, contractID)
	if err != nil { return nil, err }
	defer rows.Close()
	var list []Payment
	for rows.Next() {
		var p Payment
		rows.Scan(&p.ID, &p.CustomerID, &p.ContractID, &p.InvoiceID, &p.Amount, &p.PaymentMethod, &p.PaymentDate, &p.Notes, &p.CreatedAt, &p.UpdatedAt)
		list = append(list, p)
	}
	return list, rows.Err()
}

func PaymentsByInvoice(invoiceID int64) ([]Payment, error) {
	rows, err := db.DB.Query(`SELECT id, customer_id, contract_id, invoice_id, amount, payment_method, payment_date, notes, created_at, updated_at FROM payments WHERE invoice_id = ? ORDER BY payment_date DESC`, invoiceID)
	if err != nil { return nil, err }
	defer rows.Close()
	var list []Payment
	for rows.Next() {
		var p Payment
		rows.Scan(&p.ID, &p.CustomerID, &p.ContractID, &p.InvoiceID, &p.Amount, &p.PaymentMethod, &p.PaymentDate, &p.Notes, &p.CreatedAt, &p.UpdatedAt)
		list = append(list, p)
	}
	return list, rows.Err()
}

// CustomerStats computes aggregate financial stats for a customer
type CustomerStats struct {
	TotalContract   float64
	TotalInvoiced   float64
	RemainingToInvoice float64
	TotalReceived   float64
	Receivable      float64
}

func GetCustomerStats(customerID int64) (CustomerStats, error) {
	var s CustomerStats
	err := db.DB.QueryRow(`SELECT COALESCE(SUM(amount), 0) FROM contracts WHERE customer_id = ?`, customerID).Scan(&s.TotalContract)
	if err != nil { return s, err }
	err = db.DB.QueryRow(`SELECT COALESCE(SUM(total_amount), 0) FROM invoices WHERE customer_id = ?`, customerID).Scan(&s.TotalInvoiced)
	if err != nil { return s, err }
	err = db.DB.QueryRow(`SELECT COALESCE(SUM(amount), 0) FROM payments WHERE customer_id = ?`, customerID).Scan(&s.TotalReceived)
	if err != nil { return s, err }
	s.RemainingToInvoice = s.TotalContract - s.TotalInvoiced
	s.Receivable = s.TotalContract - s.TotalReceived
	return s, nil
}
