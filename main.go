package main

import (
	"log"
	"net/http"

	"crm-go/db"
	"crm-go/handlers"
)

func main() {
	db.Init()
	defer db.DB.Close()

	if err := handlers.InitTemplates(); err != nil {
		log.Fatalf("Failed to init templates: %v", err)
	}

	mux := http.NewServeMux()

	// Static
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Dashboard
	mux.HandleFunc("GET /", handlers.Dashboard)

	// Customers
	mux.HandleFunc("GET /customers", handlers.Customers)
	mux.HandleFunc("POST /customers", handlers.Customers)
	mux.HandleFunc("GET /customers/new", handlers.NewCustomerForm)
	mux.HandleFunc("GET /customers/{id}", handlers.Customers)
	mux.HandleFunc("POST /customers/{id}", handlers.Customers)
	mux.HandleFunc("GET /customers/{id}/edit", handlers.Customers)
	mux.HandleFunc("POST /customers/{id}/edit", handlers.Customers)
	mux.HandleFunc("PUT /customers/{id}", handlers.Customers)
	mux.HandleFunc("DELETE /customers/{id}", handlers.Customers)

	// Contacts
	mux.HandleFunc("GET /contacts", handlers.Contacts)
	mux.HandleFunc("POST /contacts", handlers.Contacts)
	mux.HandleFunc("GET /contacts/new", handlers.NewContactForm)
	mux.HandleFunc("GET /contacts/{id}", handlers.Contacts)
	mux.HandleFunc("POST /contacts/{id}", handlers.Contacts)
	mux.HandleFunc("GET /contacts/{id}/edit", handlers.Contacts)
	mux.HandleFunc("POST /contacts/{id}/edit", handlers.Contacts)
	mux.HandleFunc("PUT /contacts/{id}", handlers.Contacts)
	mux.HandleFunc("DELETE /contacts/{id}", handlers.Contacts)

	// Projects
	mux.HandleFunc("GET /projects", handlers.Projects)
	mux.HandleFunc("POST /projects", handlers.Projects)
	mux.HandleFunc("GET /projects/new", handlers.NewProjectForm)
	mux.HandleFunc("GET /projects/{id}", handlers.Projects)
	mux.HandleFunc("POST /projects/{id}", handlers.Projects)
	mux.HandleFunc("GET /projects/{id}/edit", handlers.Projects)
	mux.HandleFunc("POST /projects/{id}/edit", handlers.Projects)
	mux.HandleFunc("PUT /projects/{id}", handlers.Projects)
	mux.HandleFunc("DELETE /projects/{id}", handlers.Projects)

	// Products
	mux.HandleFunc("GET /products", handlers.Products)
	mux.HandleFunc("POST /products", handlers.Products)
	mux.HandleFunc("GET /products/new", handlers.NewProductForm)
	mux.HandleFunc("GET /products/{id}", handlers.Products)
	mux.HandleFunc("POST /products/{id}", handlers.Products)
	mux.HandleFunc("GET /products/{id}/edit", handlers.Products)
	mux.HandleFunc("POST /products/{id}/edit", handlers.Products)
	mux.HandleFunc("PUT /products/{id}", handlers.Products)
	mux.HandleFunc("DELETE /products/{id}", handlers.Products)

	// Contracts
	mux.HandleFunc("GET /contracts", handlers.Contracts)
	mux.HandleFunc("POST /contracts", handlers.Contracts)
	mux.HandleFunc("GET /contracts/new", handlers.NewContractForm)
	mux.HandleFunc("GET /contracts/{id}", handlers.Contracts)
	mux.HandleFunc("POST /contracts/{id}", handlers.Contracts)
	mux.HandleFunc("GET /contracts/{id}/delivery", handlers.Contracts)
	mux.HandleFunc("GET /contracts/{id}/edit", handlers.Contracts)
	mux.HandleFunc("POST /contracts/{id}/edit", handlers.Contracts)
	mux.HandleFunc("PUT /contracts/{id}", handlers.Contracts)
	mux.HandleFunc("DELETE /contracts/{id}", handlers.Contracts)

	// Invoices
	mux.HandleFunc("GET /invoices", handlers.Invoices)
	mux.HandleFunc("POST /invoices", handlers.Invoices)
	mux.HandleFunc("GET /invoices/new", handlers.NewInvoiceForm)
	mux.HandleFunc("GET /invoices/{id}", handlers.Invoices)
	mux.HandleFunc("POST /invoices/{id}", handlers.Invoices)
	mux.HandleFunc("GET /invoices/{id}/edit", handlers.Invoices)
	mux.HandleFunc("POST /invoices/{id}/edit", handlers.Invoices)
	mux.HandleFunc("PUT /invoices/{id}", handlers.Invoices)
	mux.HandleFunc("DELETE /invoices/{id}", handlers.Invoices)

	// Payments
	mux.HandleFunc("GET /payments", handlers.Payments)
	mux.HandleFunc("POST /payments", handlers.Payments)
	mux.HandleFunc("GET /payments/new", handlers.NewPaymentForm)
	mux.HandleFunc("GET /payments/{id}", handlers.Payments)
	mux.HandleFunc("POST /payments/{id}", handlers.Payments)
	mux.HandleFunc("GET /payments/{id}/edit", handlers.Payments)
	mux.HandleFunc("POST /payments/{id}/edit", handlers.Payments)
	mux.HandleFunc("PUT /payments/{id}", handlers.Payments)
	mux.HandleFunc("DELETE /payments/{id}", handlers.Payments)

	addr := ":8088"
	log.Printf("CRM server starting on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
