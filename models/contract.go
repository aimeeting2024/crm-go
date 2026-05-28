package models

import (
	"database/sql"
	"time"

	"crm-go/db"
)

type Contract struct {
	ID           int64
	CustomerID   int64
	ProjectID    *int64 // nullable
	ContractNo   string
	Name         string
	Amount       float64
	Status       string
	StartDate    string
	EndDate      string
	Notes        string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	CustomerName string
	ProjectName  string
}

func ListContracts(search string, offset, limit int) ([]Contract, error) {
	var rows *sql.Rows
	var err error
	query := `SELECT ct.id, ct.customer_id, ct.project_id, ct.contract_no, ct.name, ct.amount, ct.status, ct.start_date, ct.end_date, ct.notes, ct.created_at, ct.updated_at, cu.name, COALESCE(pj.name, '')
		FROM contracts ct JOIN customers cu ON ct.customer_id = cu.id LEFT JOIN projects pj ON ct.project_id = pj.id`
	if search != "" {
		query += ` WHERE ct.name LIKE ? OR ct.contract_no LIKE ? OR cu.name LIKE ?`
		query += ` ORDER BY ct.updated_at DESC LIMIT ? OFFSET ?`
		rows, err = db.DB.Query(query, "%"+search+"%", "%"+search+"%", "%"+search+"%", limit, offset)
	} else {
		query += ` ORDER BY ct.updated_at DESC LIMIT ? OFFSET ?`
		rows, err = db.DB.Query(query, limit, offset)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contracts []Contract
	for rows.Next() {
		var c Contract
		rows.Scan(&c.ID, &c.CustomerID, &c.ProjectID, &c.ContractNo, &c.Name, &c.Amount, &c.Status, &c.StartDate, &c.EndDate, &c.Notes, &c.CreatedAt, &c.UpdatedAt, &c.CustomerName, &c.ProjectName)
		contracts = append(contracts, c)
	}
	return contracts, rows.Err()
}

func GetContract(id int64) (*Contract, error) {
	c := &Contract{}
	err := db.DB.QueryRow(
		`SELECT ct.id, ct.customer_id, ct.project_id, ct.contract_no, ct.name, ct.amount, ct.status, ct.start_date, ct.end_date, ct.notes, ct.created_at, ct.updated_at, cu.name, COALESCE(pj.name, '')
		 FROM contracts ct JOIN customers cu ON ct.customer_id = cu.id LEFT JOIN projects pj ON ct.project_id = pj.id WHERE ct.id = ?`, id,
	).Scan(&c.ID, &c.CustomerID, &c.ProjectID, &c.ContractNo, &c.Name, &c.Amount, &c.Status, &c.StartDate, &c.EndDate, &c.Notes, &c.CreatedAt, &c.UpdatedAt, &c.CustomerName, &c.ProjectName)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func CreateContract(c *Contract) error {
	result, err := db.DB.Exec(
		`INSERT INTO contracts (customer_id, project_id, contract_no, name, amount, status, start_date, end_date, notes)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.CustomerID, c.ProjectID, c.ContractNo, c.Name, c.Amount, c.Status, c.StartDate, c.EndDate, c.Notes,
	)
	if err != nil {
		return err
	}
	c.ID, _ = result.LastInsertId()
	return nil
}

func UpdateContract(c *Contract) error {
	_, err := db.DB.Exec(
		`UPDATE contracts SET customer_id=?, project_id=?, contract_no=?, name=?, amount=?, status=?, start_date=?, end_date=?, notes=?, updated_at=CURRENT_TIMESTAMP
		 WHERE id=?`,
		c.CustomerID, c.ProjectID, c.ContractNo, c.Name, c.Amount, c.Status, c.StartDate, c.EndDate, c.Notes, c.ID,
	)
	return err
}

func DeleteContract(id int64) error {
	_, err := db.DB.Exec("DELETE FROM contracts WHERE id=?", id)
	return err
}

func CountContracts(search string) (int, error) {
	var count int
	var err error
	if search != "" {
		err = db.DB.QueryRow(
			`SELECT COUNT(*) FROM contracts ct JOIN customers cu ON ct.customer_id = cu.id
			 WHERE ct.name LIKE ? OR ct.contract_no LIKE ? OR cu.name LIKE ?`,
			"%"+search+"%", "%"+search+"%", "%"+search+"%",
		).Scan(&count)
	} else {
		err = db.DB.QueryRow("SELECT COUNT(*) FROM contracts").Scan(&count)
	}
	return count, err
}

func ContractsByCustomer(customerID int64) ([]Contract, error) {
	rows, err := db.DB.Query(
		`SELECT ct.id, ct.customer_id, ct.project_id, ct.contract_no, ct.name, ct.amount, ct.status, ct.start_date, ct.end_date, ct.notes, ct.created_at, ct.updated_at, COALESCE(pj.name, '')
		 FROM contracts ct LEFT JOIN projects pj ON ct.project_id = pj.id WHERE ct.customer_id = ? ORDER BY ct.updated_at DESC`, customerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Contract
	for rows.Next() {
		var c Contract
		rows.Scan(&c.ID, &c.CustomerID, &c.ProjectID, &c.ContractNo, &c.Name, &c.Amount, &c.Status, &c.StartDate, &c.EndDate, &c.Notes, &c.CreatedAt, &c.UpdatedAt, &c.ProjectName)
		list = append(list, c)
	}
	return list, rows.Err()
}

func ContractsByProject(projectID int64) ([]Contract, error) {
	rows, err := db.DB.Query(
		`SELECT id, customer_id, project_id, contract_no, name, amount, status, start_date, end_date, notes, created_at, updated_at
		 FROM contracts WHERE project_id = ? ORDER BY updated_at DESC`, projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Contract
	for rows.Next() {
		var c Contract
		rows.Scan(&c.ID, &c.CustomerID, &c.ProjectID, &c.ContractNo, &c.Name, &c.Amount, &c.Status, &c.StartDate, &c.EndDate, &c.Notes, &c.CreatedAt, &c.UpdatedAt)
		list = append(list, c)
	}
	return list, rows.Err()
}
