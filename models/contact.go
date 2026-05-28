package models

import (
	"database/sql"
	"time"

	"crm-go/db"
)

type Contact struct {
	ID         int64
	CustomerID int64
	Name       string
	Title      string
	Phone      string
	Email      string
	Department string
	IsPrimary  bool
	Notes      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	// Joined fields
	CustomerName string
}

func ListContacts(search string, offset, limit int) ([]Contact, error) {
	var rows *sql.Rows
	var err error
	query := `SELECT co.id, co.customer_id, co.name, co.title, co.phone, co.email, co.department, co.is_primary, co.notes, co.created_at, co.updated_at, cu.name
		FROM contacts co JOIN customers cu ON co.customer_id = cu.id`
	if search != "" {
		query += ` WHERE co.name LIKE ? OR co.phone LIKE ? OR co.email LIKE ? OR cu.name LIKE ?`
		query += ` ORDER BY co.updated_at DESC LIMIT ? OFFSET ?`
		rows, err = db.DB.Query(query, "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%", limit, offset)
	} else {
		query += ` ORDER BY co.updated_at DESC LIMIT ? OFFSET ?`
		rows, err = db.DB.Query(query, limit, offset)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contacts []Contact
	for rows.Next() {
		var c Contact
		rows.Scan(&c.ID, &c.CustomerID, &c.Name, &c.Title, &c.Phone, &c.Email, &c.Department, &c.IsPrimary, &c.Notes, &c.CreatedAt, &c.UpdatedAt, &c.CustomerName)
		contacts = append(contacts, c)
	}
	return contacts, rows.Err()
}

func GetContact(id int64) (*Contact, error) {
	c := &Contact{}
	err := db.DB.QueryRow(
		`SELECT co.id, co.customer_id, co.name, co.title, co.phone, co.email, co.department, co.is_primary, co.notes, co.created_at, co.updated_at, cu.name
		 FROM contacts co JOIN customers cu ON co.customer_id = cu.id WHERE co.id = ?`, id,
	).Scan(&c.ID, &c.CustomerID, &c.Name, &c.Title, &c.Phone, &c.Email, &c.Department, &c.IsPrimary, &c.Notes, &c.CreatedAt, &c.UpdatedAt, &c.CustomerName)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func CreateContact(c *Contact) error {
	result, err := db.DB.Exec(
		`INSERT INTO contacts (customer_id, name, title, phone, email, department, is_primary, notes)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.CustomerID, c.Name, c.Title, c.Phone, c.Email, c.Department, c.IsPrimary, c.Notes,
	)
	if err != nil {
		return err
	}
	c.ID, _ = result.LastInsertId()
	return nil
}

func UpdateContact(c *Contact) error {
	_, err := db.DB.Exec(
		`UPDATE contacts SET customer_id=?, name=?, title=?, phone=?, email=?, department=?, is_primary=?, notes=?, updated_at=CURRENT_TIMESTAMP
		 WHERE id=?`,
		c.CustomerID, c.Name, c.Title, c.Phone, c.Email, c.Department, c.IsPrimary, c.Notes, c.ID,
	)
	return err
}

func DeleteContact(id int64) error {
	_, err := db.DB.Exec("DELETE FROM contacts WHERE id=?", id)
	return err
}

func CountContacts(search string) (int, error) {
	var count int
	var err error
	if search != "" {
		err = db.DB.QueryRow(
			`SELECT COUNT(*) FROM contacts co JOIN customers cu ON co.customer_id = cu.id
			 WHERE co.name LIKE ? OR co.phone LIKE ? OR co.email LIKE ? OR cu.name LIKE ?`,
			"%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%",
		).Scan(&count)
	} else {
		err = db.DB.QueryRow("SELECT COUNT(*) FROM contacts").Scan(&count)
	}
	return count, err
}

func ContactsByCustomer(customerID int64) ([]Contact, error) {
	rows, err := db.DB.Query(
		`SELECT id, customer_id, name, title, phone, email, department, is_primary, notes, created_at, updated_at
		 FROM contacts WHERE customer_id = ? ORDER BY is_primary DESC, name`, customerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Contact
	for rows.Next() {
		var c Contact
		rows.Scan(&c.ID, &c.CustomerID, &c.Name, &c.Title, &c.Phone, &c.Email, &c.Department, &c.IsPrimary, &c.Notes, &c.CreatedAt, &c.UpdatedAt)
		list = append(list, c)
	}
	return list, rows.Err()
}
