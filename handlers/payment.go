package handlers

import (
	"net/http"

	"crm-go/models"
)

func Payments(w http.ResponseWriter, r *http.Request) {
	id, err := getQueryID(r)
	if err != nil {
		if r.Method == http.MethodPost { createPayment(w, r); return }
		listPayments(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if len(r.URL.Path) >= 5 && r.URL.Path[len(r.URL.Path)-5:] == "/edit" { editPayment(w, r, id); return }
		getPayment(w, r, id)
	case http.MethodPost, http.MethodPut: updatePayment(w, r, id)
	case http.MethodDelete: deletePayment(w, r, id)
	}
}

func listPayments(w http.ResponseWriter, r *http.Request) {
	page, offset := getPagination(r)
	search := r.URL.Query().Get("q")
	list, err := models.ListPayments(search, offset, pageSize)
	if err != nil { http.Error(w, err.Error(), http.StatusInternalServerError); return }
	total, _ := models.CountPayments(search)
	data := map[string]any{
		"Title": "收款记录", "_breadcrumb": `<a href="/payments" class="text-brand-600 hover:text-brand-700">收款记录</a>`,
		"Module": "payments", "List": list, "Search": search, "Page": page, "TotalPages": totalPages(total), "Total": total,
	}
	if isHtmx(r) { renderPartial(w, "payments/list", data) } else { render(w, "payments/list", data) }
}

func getPayment(w http.ResponseWriter, r *http.Request, id int64) {
	p, err := models.GetPayment(id)
	if err != nil { http.NotFound(w, r); return }
	render(w, "payments/detail", map[string]any{
		"Title": "收款详情", "_breadcrumb": `<a href="/payments" class="text-brand-600 hover:text-brand-700">收款记录</a> <span class="text-gray-400">/</span> #` + itoa(id),
		"Module": "payments", "Payment": p,
	})
}

func createPayment(w http.ResponseWriter, r *http.Request) {
	p := &models.Payment{
		CustomerID: formInt64(r, "customer_id"), ContractID: formNullableInt64(r, "contract_id"),
		InvoiceID: formNullableInt64(r, "invoice_id"), Amount: formFloat(r, "amount"),
		PaymentMethod: r.FormValue("payment_method"), PaymentDate: r.FormValue("payment_date"),
		Notes: r.FormValue("notes"),
	}
	if err := models.CreatePayment(p); err != nil {
		if isHtmx(r) { hxToast(w, "创建失败", "error") } else { http.Error(w, err.Error(), http.StatusInternalServerError) }
		return
	}
	if isHtmx(r) { hxRedirect(w, "/customers/"+itoa(p.CustomerID)) } else { http.Redirect(w, r, "/customers/"+itoa(p.CustomerID), http.StatusSeeOther) }
}

func editPayment(w http.ResponseWriter, r *http.Request, id int64) {
	p, err := models.GetPayment(id)
	if err != nil { http.NotFound(w, r); return }
	customers, _ := models.AllCustomers()
	contracts, _ := models.ListContracts("", 0, 1000)
	invoices, _ := models.ListInvoices("", 0, 1000)
	render(w, "payments/form", map[string]any{
		"Title": "编辑收款", "_breadcrumb": `<a href="/payments" class="text-brand-600 hover:text-brand-700">收款记录</a> <span class="text-gray-400">/</span> 编辑`,
		"Module": "payments", "Payment": p, "Customers": customers, "Contracts": contracts, "Invoices": invoices,
	})
}

func updatePayment(w http.ResponseWriter, r *http.Request, id int64) {
	p := &models.Payment{
		ID: id, CustomerID: formInt64(r, "customer_id"), ContractID: formNullableInt64(r, "contract_id"),
		InvoiceID: formNullableInt64(r, "invoice_id"), Amount: formFloat(r, "amount"),
		PaymentMethod: r.FormValue("payment_method"), PaymentDate: r.FormValue("payment_date"),
		Notes: r.FormValue("notes"),
	}
	if err := models.UpdatePayment(p); err != nil {
		if isHtmx(r) { hxToast(w, "更新失败", "error") } else { http.Error(w, err.Error(), http.StatusInternalServerError) }
		return
	}
	if isHtmx(r) { hxRedirect(w, "/customers/"+itoa(p.CustomerID)) } else { http.Redirect(w, r, "/customers/"+itoa(p.CustomerID), http.StatusSeeOther) }
}

func deletePayment(w http.ResponseWriter, r *http.Request, id int64) {
	models.DeletePayment(id)
	if isHtmx(r) { hxToast(w, "收款记录已删除", "success") } else { http.Redirect(w, r, "/payments", http.StatusSeeOther) }
}

func NewPaymentForm(w http.ResponseWriter, r *http.Request) {
	customerID := formInt64(r, "customer_id"); contractID := formInt64(r, "contract_id"); invoiceID := formInt64(r, "invoice_id")
	customers, _ := models.AllCustomers(); contracts, _ := models.ListContracts("", 0, 1000); invoices, _ := models.ListInvoices("", 0, 1000)
	p := &models.Payment{CustomerID: customerID, PaymentMethod: "bank_transfer"}
	if contractID > 0 { p.ContractID = &contractID }
	if invoiceID > 0 { p.InvoiceID = &invoiceID }
	render(w, "payments/form", map[string]any{
		"Title": "新建收款", "_breadcrumb": `<a href="/payments" class="text-brand-600 hover:text-brand-700">收款记录</a> <span class="text-gray-400">/</span> 新建`,
		"Module": "payments", "Payment": p, "Customers": customers, "Contracts": contracts, "Invoices": invoices,
	})
}
