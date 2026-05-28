package models

import (
	"database/sql"
	"time"

	"crm-go/db"
)

type Project struct {
	ID          int64
	CustomerID  int64
	Name        string
	Description string
	Status      string
	StartDate   string
	EndDate     string
	Budget      float64
	Notes       string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CustomerName string
}

func ListProjects(search string, offset, limit int) ([]Project, error) {
	var rows *sql.Rows
	var err error
	query := `SELECT p.id, p.customer_id, p.name, p.description, p.status, p.start_date, p.end_date, p.budget, p.notes, p.created_at, p.updated_at, cu.name
		FROM projects p JOIN customers cu ON p.customer_id = cu.id`
	if search != "" {
		query += ` WHERE p.name LIKE ? OR p.description LIKE ? OR p.status LIKE ?`
		query += ` ORDER BY p.updated_at DESC LIMIT ? OFFSET ?`
		rows, err = db.DB.Query(query, "%"+search+"%", "%"+search+"%", "%"+search+"%", limit, offset)
	} else {
		query += ` ORDER BY p.updated_at DESC LIMIT ? OFFSET ?`
		rows, err = db.DB.Query(query, limit, offset)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []Project
	for rows.Next() {
		var p Project
		rows.Scan(&p.ID, &p.CustomerID, &p.Name, &p.Description, &p.Status, &p.StartDate, &p.EndDate, &p.Budget, &p.Notes, &p.CreatedAt, &p.UpdatedAt, &p.CustomerName)
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

func GetProject(id int64) (*Project, error) {
	p := &Project{}
	err := db.DB.QueryRow(
		`SELECT p.id, p.customer_id, p.name, p.description, p.status, p.start_date, p.end_date, p.budget, p.notes, p.created_at, p.updated_at, cu.name
		 FROM projects p JOIN customers cu ON p.customer_id = cu.id WHERE p.id = ?`, id,
	).Scan(&p.ID, &p.CustomerID, &p.Name, &p.Description, &p.Status, &p.StartDate, &p.EndDate, &p.Budget, &p.Notes, &p.CreatedAt, &p.UpdatedAt, &p.CustomerName)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func CreateProject(p *Project) error {
	result, err := db.DB.Exec(
		`INSERT INTO projects (customer_id, name, description, status, start_date, end_date, budget, notes)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		p.CustomerID, p.Name, p.Description, p.Status, p.StartDate, p.EndDate, p.Budget, p.Notes,
	)
	if err != nil {
		return err
	}
	p.ID, _ = result.LastInsertId()
	return nil
}

func UpdateProject(p *Project) error {
	_, err := db.DB.Exec(
		`UPDATE projects SET customer_id=?, name=?, description=?, status=?, start_date=?, end_date=?, budget=?, notes=?, updated_at=CURRENT_TIMESTAMP
		 WHERE id=?`,
		p.CustomerID, p.Name, p.Description, p.Status, p.StartDate, p.EndDate, p.Budget, p.Notes, p.ID,
	)
	return err
}

func DeleteProject(id int64) error {
	_, err := db.DB.Exec("DELETE FROM projects WHERE id=?", id)
	return err
}

func CountProjects(search string) (int, error) {
	var count int
	var err error
	if search != "" {
		err = db.DB.QueryRow(
			`SELECT COUNT(*) FROM projects WHERE name LIKE ? OR description LIKE ? OR status LIKE ?`,
			"%"+search+"%", "%"+search+"%", "%"+search+"%",
		).Scan(&count)
	} else {
		err = db.DB.QueryRow("SELECT COUNT(*) FROM projects").Scan(&count)
	}
	return count, err
}

func ProjectsByCustomer(customerID int64) ([]Project, error) {
	rows, err := db.DB.Query(
		`SELECT id, customer_id, name, description, status, start_date, end_date, budget, notes, created_at, updated_at
		 FROM projects WHERE customer_id = ? ORDER BY updated_at DESC`, customerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Project
	for rows.Next() {
		var p Project
		rows.Scan(&p.ID, &p.CustomerID, &p.Name, &p.Description, &p.Status, &p.StartDate, &p.EndDate, &p.Budget, &p.Notes, &p.CreatedAt, &p.UpdatedAt)
		list = append(list, p)
	}
	return list, rows.Err()
}

func AllProjects() ([]Project, error) {
	rows, err := db.DB.Query("SELECT id, name FROM projects ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Project
	for rows.Next() {
		var p Project
		rows.Scan(&p.ID, &p.Name)
		list = append(list, p)
	}
	return list, rows.Err()
}
