package models

import (
	"database/sql"
	"time"

	"crm-go/db"
)

type Customer struct {
	ID        int64
	Name      string
	Industry  string
	Phone     string
	Email     string
	Website   string
	Address   string
	Notes     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func ListCustomers(search string, offset, limit int) ([]Customer, error) {
	var rows *sql.Rows
	var err error
	if search != "" {
		rows, err = db.DB.Query(
			`SELECT id, name, industry, phone, email, website, address, notes, created_at, updated_at
			 FROM customers WHERE name LIKE ? OR industry LIKE ? OR phone LIKE ? OR email LIKE ?
			 ORDER BY updated_at DESC LIMIT ? OFFSET ?`,
			"%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%", limit, offset,
		)
	} else {
		rows, err = db.DB.Query(
			`SELECT id, name, industry, phone, email, website, address, notes, created_at, updated_at
			 FROM customers ORDER BY updated_at DESC LIMIT ? OFFSET ?`,
			limit, offset,
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []Customer
	for rows.Next() {
		var c Customer
		rows.Scan(&c.ID, &c.Name, &c.Industry, &c.Phone, &c.Email, &c.Website, &c.Address, &c.Notes, &c.CreatedAt, &c.UpdatedAt)
		customers = append(customers, c)
	}
	return customers, rows.Err()
}

func GetCustomer(id int64) (*Customer, error) {
	c := &Customer{}
	err := db.DB.QueryRow(
		`SELECT id, name, industry, phone, email, website, address, notes, created_at, updated_at
		 FROM customers WHERE id = ?`, id,
	).Scan(&c.ID, &c.Name, &c.Industry, &c.Phone, &c.Email, &c.Website, &c.Address, &c.Notes, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func CreateCustomer(c *Customer) error {
	result, err := db.DB.Exec(
		`INSERT INTO customers (name, industry, phone, email, website, address, notes)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		c.Name, c.Industry, c.Phone, c.Email, c.Website, c.Address, c.Notes,
	)
	if err != nil {
		return err
	}
	c.ID, _ = result.LastInsertId()
	return nil
}

func UpdateCustomer(c *Customer) error {
	_, err := db.DB.Exec(
		`UPDATE customers SET name=?, industry=?, phone=?, email=?, website=?, address=?, notes=?, updated_at=CURRENT_TIMESTAMP
		 WHERE id=?`,
		c.Name, c.Industry, c.Phone, c.Email, c.Website, c.Address, c.Notes, c.ID,
	)
	return err
}

func DeleteCustomer(id int64) error {
	_, err := db.DB.Exec("DELETE FROM customers WHERE id=?", id)
	return err
}

func CountCustomers(search string) (int, error) {
	var count int
	var err error
	if search != "" {
		err = db.DB.QueryRow(
			`SELECT COUNT(*) FROM customers WHERE name LIKE ? OR industry LIKE ? OR phone LIKE ? OR email LIKE ?`,
			"%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%",
		).Scan(&count)
	} else {
		err = db.DB.QueryRow("SELECT COUNT(*) FROM customers").Scan(&count)
	}
	return count, err
}

func AllCustomers() ([]Customer, error) {
	rows, err := db.DB.Query("SELECT id, name FROM customers ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Customer
	for rows.Next() {
		var c Customer
		rows.Scan(&c.ID, &c.Name)
		list = append(list, c)
	}
	return list, rows.Err()
}
