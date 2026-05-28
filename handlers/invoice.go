package handlers

import (
	"net/http"

	"crm-go/models"
)

func Invoices(w http.ResponseWriter, r *http.Request) {
	id, err := getQueryID(r)
	if err != nil {
		if r.Method == http.MethodPost {
			createInvoice(w, r)
			return
		}
		listInvoices(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		if len(r.URL.Path) >= 5 && r.URL.Path[len(r.URL.Path)-5:] == "/edit" {
			editInvoice(w, r, id)
			return
		}
		getInvoice(w, r, id)
	case http.MethodPost, http.MethodPut:
		updateInvoice(w, r, id)
	case http.MethodDelete:
		deleteInvoice(w, r, id)
	}
}

func listInvoices(w http.ResponseWriter, r *http.Request) {
	page, offset := getPagination(r)
	search := r.URL.Query().Get("q")

	list, err := models.ListInvoices(search, offset, pageSize)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	total, _ := models.CountInvoices(search)

	data := map[string]any{
		"Title":       "发票列表",
		"_breadcrumb": `<a href="/invoices" class="text-brand-600 hover:text-brand-700">发票</a>`,
		"Module":      "invoices",
		"List":        list,
		"Search":      search,
		"Page":        page,
		"TotalPages":  totalPages(total),
		"Total":       total,
	}
	if isHtmx(r) {
		renderPartial(w, "invoices/list", data)
	} else {
		render(w, "invoices/list", data)
	}
}

func getInvoice(w http.ResponseWriter, r *http.Request, id int64) {
	iv, err := models.GetInvoice(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	items, _ := models.GetInvoiceItems(id)
	payments, _ := models.PaymentsByInvoice(id)

	render(w, "invoices/detail", map[string]any{
		"Title":       "发票详情",
		"_breadcrumb": `<a href="/invoices" class="text-brand-600 hover:text-brand-700">发票</a> <span class="text-gray-400">/</span> ` + strOr(iv.InvoiceNo, itoa(iv.ID)),
		"Module":      "invoices",
		"Invoice":     iv,
		"Items":       items,
		"Payments":    payments,
	})
}

func createInvoice(w http.ResponseWriter, r *http.Request) {
	iv := &models.Invoice{
		ContractID: formNullableInt64(r, "contract_id"),
		CustomerID: formInt64(r, "customer_id"),
		InvoiceNo:  r.FormValue("invoice_no"),
		Amount:     formFloat(r, "amount"), TaxAmount: formFloat(r, "tax_amount"),
		Status: r.FormValue("status"),
		IssueDate: r.FormValue("issue_date"), DueDate: r.FormValue("due_date"),
		Notes: r.FormValue("notes"),
	}
	if err := models.CreateInvoice(iv); err != nil {
		if isHtmx(r) {
			hxToast(w, "创建失败", "error")
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if isHtmx(r) {
		hxRedirect(w, "/invoices/"+itoa(iv.ID))
	} else {
		http.Redirect(w, r, "/invoices/"+itoa(iv.ID), http.StatusSeeOther)
	}
}

func editInvoice(w http.ResponseWriter, r *http.Request, id int64) {
	iv, err := models.GetInvoice(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	customers, _ := models.AllCustomers()
	contracts, _ := models.ListContracts("", 0, 1000)
	render(w, "invoices/form", map[string]any{
		"Title":       "编辑发票",
		"_breadcrumb": `<a href="/invoices" class="text-brand-600 hover:text-brand-700">发票</a> <span class="text-gray-400">/</span> 编辑`,
		"Module":      "invoices",
		"Invoice":     iv,
		"Customers":   customers,
		"Contracts":   contracts,
	})
}

func updateInvoice(w http.ResponseWriter, r *http.Request, id int64) {
	iv := &models.Invoice{
		ID:         id,
		ContractID: formNullableInt64(r, "contract_id"),
		CustomerID: formInt64(r, "customer_id"),
		InvoiceNo:  r.FormValue("invoice_no"),
		Amount:     formFloat(r, "amount"), TaxAmount: formFloat(r, "tax_amount"),
		Status:     r.FormValue("status"),
		IssueDate:  r.FormValue("issue_date"), DueDate: r.FormValue("due_date"),
		Notes:      r.FormValue("notes"),
	}
	if err := models.UpdateInvoice(iv); err != nil {
		if isHtmx(r) {
			hxToast(w, "更新失败", "error")
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if isHtmx(r) {
		hxRedirect(w, "/invoices/"+itoa(id))
	} else {
		http.Redirect(w, r, "/invoices/"+itoa(id), http.StatusSeeOther)
	}
}

func deleteInvoice(w http.ResponseWriter, r *http.Request, id int64) {
	models.DeleteInvoice(id)
	if isHtmx(r) {
		hxToast(w, "发票已删除", "success")
	} else {
		http.Redirect(w, r, "/invoices", http.StatusSeeOther)
	}
}

func NewInvoiceForm(w http.ResponseWriter, r *http.Request) {
	customerID := formInt64(r, "customer_id")
	contractID := formInt64(r, "contract_id")
	customers, _ := models.AllCustomers()
	contracts, _ := models.ListContracts("", 0, 1000)
	iv := &models.Invoice{CustomerID: customerID, Status: "issued"}
	if contractID > 0 {
		iv.ContractID = &contractID
	}
	render(w, "invoices/form", map[string]any{
		"Title":       "新建发票",
		"_breadcrumb": `<a href="/invoices" class="text-brand-600 hover:text-brand-700">发票</a> <span class="text-gray-400">/</span> 新建`,
		"Module":      "invoices",
		"Invoice":     iv,
		"Customers":   customers,
		"Contracts":   contracts,
	})
}
