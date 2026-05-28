package models

import (
	"database/sql"
	"time"

	"crm-go/db"
)

type Product struct {
	ID          int64
	Name        string
	Model       string
	Description string
	UnitPrice   float64
	Unit        string
	Category    string
	Notes       string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

var productCols = `id, name, model, description, unit_price, unit, category, notes, created_at, updated_at`

func scanProduct(rows *sql.Rows) ([]Product, error) {
	var list []Product
	for rows.Next() {
		var p Product
		rows.Scan(&p.ID, &p.Name, &p.Model, &p.Description, &p.UnitPrice, &p.Unit, &p.Category, &p.Notes, &p.CreatedAt, &p.UpdatedAt)
		list = append(list, p)
	}
	return list, rows.Err()
}

func scanProductRow(row *sql.Row) (*Product, error) {
	p := &Product{}
	err := row.Scan(&p.ID, &p.Name, &p.Model, &p.Description, &p.UnitPrice, &p.Unit, &p.Category, &p.Notes, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func ListProducts(search string, offset, limit int) ([]Product, error) {
	var rows *sql.Rows
	var err error
	base := `SELECT ` + productCols + ` FROM products`
	if search != "" {
		rows, err = db.DB.Query(base+` WHERE name LIKE ? OR model LIKE ? OR category LIKE ? ORDER BY updated_at DESC LIMIT ? OFFSET ?`,
			"%"+search+"%", "%"+search+"%", "%"+search+"%", limit, offset)
	} else {
		rows, err = db.DB.Query(base+` ORDER BY updated_at DESC LIMIT ? OFFSET ?`, limit, offset)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProduct(rows)
}

func GetProduct(id int64) (*Product, error) {
	return scanProductRow(db.DB.QueryRow(`SELECT `+productCols+` FROM products WHERE id = ?`, id))
}

func CreateProduct(p *Product) error {
	r, err := db.DB.Exec(`INSERT INTO products (name, model, description, unit_price, unit, category, notes) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.Name, p.Model, p.Description, p.UnitPrice, p.Unit, p.Category, p.Notes)
	if err != nil {
		return err
	}
	p.ID, _ = r.LastInsertId()
	return nil
}

func UpdateProduct(p *Product) error {
	_, err := db.DB.Exec(`UPDATE products SET name=?, model=?, description=?, unit_price=?, unit=?, category=?, notes=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		p.Name, p.Model, p.Description, p.UnitPrice, p.Unit, p.Category, p.Notes, p.ID)
	return err
}

func DeleteProduct(id int64) error {
	_, err := db.DB.Exec("DELETE FROM products WHERE id=?", id)
	return err
}

func CountProducts(search string) (int, error) {
	var count int
	var err error
	if search != "" {
		err = db.DB.QueryRow(`SELECT COUNT(*) FROM products WHERE name LIKE ? OR model LIKE ? OR category LIKE ?`,
			"%"+search+"%", "%"+search+"%", "%"+search+"%").Scan(&count)
	} else {
		err = db.DB.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
	}
	return count, err
}

func AllProducts() ([]Product, error) {
	rows, err := db.DB.Query("SELECT id, name, model, unit_price FROM products ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Product
	for rows.Next() {
		var p Product
		rows.Scan(&p.ID, &p.Name, &p.Model, &p.UnitPrice)
		list = append(list, p)
	}
	return list, rows.Err()
}
