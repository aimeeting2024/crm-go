package handlers

import (
	"net/http"

	"crm-go/db"
	"crm-go/models"
)

func Dashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" { http.NotFound(w, r); return }
	data := DashboardData{}
	data.Stats.Customers, _ = models.CountCustomers("")
	data.Stats.Contacts, _ = models.CountContacts("")
	data.Stats.Projects, _ = models.CountProjects("")
	data.Stats.Products, _ = models.CountProducts("")
	data.Stats.Contracts, _ = models.CountContracts("")
	data.Stats.Invoices, _ = models.CountInvoices("")

	// Compute total receivable across all customers (contract_amount - payments)
	var totalInvoiced, totalPayments, totalContract float64
	db.DB.QueryRow("SELECT COALESCE(SUM(total_amount),0) FROM invoices").Scan(&totalInvoiced)
	db.DB.QueryRow("SELECT COALESCE(SUM(amount),0) FROM payments").Scan(&totalPayments)
	db.DB.QueryRow("SELECT COALESCE(SUM(amount),0) FROM contracts").Scan(&totalContract)
	data.Stats.TotalInvoiced = totalInvoiced
	data.Stats.TotalReceived = totalPayments
	data.Stats.TotalReceivable = totalContract - totalPayments

	// Overdue: invoices past due date that have unpaid balance
	var totalUnpaid float64
	db.DB.QueryRow(`SELECT COALESCE(SUM(iv.total_amount - COALESCE((SELECT SUM(p.amount) FROM payments p WHERE p.invoice_id = iv.id), 0)), 0) FROM invoices iv WHERE iv.due_date != '' AND iv.due_date < date('now') AND iv.status != 'paid'`).Scan(&totalUnpaid)
	data.Stats.OverdueAmount = totalUnpaid

	// Recent payments for display
	payments, _ := models.ListPayments("", 0, 10)
	var upcoming []UpcomingReceivable
	for _, p := range payments {
		upcoming = append(upcoming, UpcomingReceivable{
			CustomerName: p.CustomerName, Remaining: p.Amount,
			DueDate: p.PaymentDate, Status: "received",
		})
	}
	recent, _ := models.ListCustomers("", 0, 10)
	data.RecentCustomers = recent
	data.UpcomingReceivables = upcoming

	render(w, "dashboard", map[string]any{
		"Title": "工作台", "_breadcrumb": `<span class="text-gray-600">工作台</span>`, "Module": "dashboard",
		"Stats": data.Stats, "RecentCustomers": data.RecentCustomers, "UpcomingReceivables": data.UpcomingReceivables,
	})
}

type DashboardData struct {
	Stats               Stats
	RecentCustomers     []models.Customer
	UpcomingReceivables []UpcomingReceivable
}
type Stats struct {
	Customers, Contacts, Projects, Products, Contracts, Invoices int
	TotalInvoiced, TotalReceived, TotalReceivable, OverdueAmount float64
}
type UpcomingReceivable struct {
	CustomerName string; Remaining float64; DueDate string; Status string
}
