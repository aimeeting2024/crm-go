package handlers

import (
	"net/http"

	"crm-go/models"
)

func Customers(w http.ResponseWriter, r *http.Request) {
	id, err := getQueryID(r)
	if err != nil {
		if r.Method == http.MethodPost { createCustomer(w, r); return }
		listCustomers(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if len(r.URL.Path) >= 5 && r.URL.Path[len(r.URL.Path)-5:] == "/edit" { editCustomer(w, r, id); return }
		getCustomer(w, r, id)
	case http.MethodPost, http.MethodPut: updateCustomer(w, r, id)
	case http.MethodDelete: deleteCustomer(w, r, id)
	}
}

func listCustomers(w http.ResponseWriter, r *http.Request) {
	page, offset := getPagination(r); search := r.URL.Query().Get("q")
	list, err := models.ListCustomers(search, offset, pageSize)
	if err != nil { http.Error(w, err.Error(), http.StatusInternalServerError); return }
	total, _ := models.CountCustomers(search)
	data := map[string]any{
		"Title": "客户列表", "_breadcrumb": `<a href="/customers" class="text-brand-600 hover:text-brand-700">客户</a>`,
		"Module": "customers", "List": list, "Search": search, "Page": page, "TotalPages": totalPages(total), "Total": total,
	}
	if isHtmx(r) { renderPartial(w, "customers/list", data) } else { render(w, "customers/list", data) }
}

func getCustomer(w http.ResponseWriter, r *http.Request, id int64) {
	c, err := models.GetCustomer(id)
	if err != nil { http.NotFound(w, r); return }

	stats, _ := models.GetCustomerStats(id)
	contacts, _ := models.ContactsByCustomer(id)
	projects, _ := models.ProjectsByCustomer(id)
	contracts, _ := models.ContractsByCustomer(id)
	invoices, _ := models.InvoicesByCustomer(id)
	payments, _ := models.PaymentsByCustomer(id)

	render(w, "customers/detail", map[string]any{
		"Title": c.Name + " - 客户详情",
		"_breadcrumb": `<a href="/customers" class="text-brand-600 hover:text-brand-700">客户</a> <span class="text-gray-400">/</span> ` + c.Name,
		"Module": "customers", "Customer": c, "Stats": stats,
		"Contacts": contacts, "Projects": projects, "Contracts": contracts,
		"Invoices": invoices, "Payments": payments,
	})
}

func createCustomer(w http.ResponseWriter, r *http.Request) {
	c := &models.Customer{Name: r.FormValue("name"), Industry: r.FormValue("industry"), Phone: r.FormValue("phone"), Email: r.FormValue("email"), Website: r.FormValue("website"), Address: r.FormValue("address"), Notes: r.FormValue("notes")}
	if err := models.CreateCustomer(c); err != nil {
		if isHtmx(r) { hxToast(w, "创建失败", "error") } else { http.Error(w, err.Error(), http.StatusInternalServerError) }
		return
	}
	if isHtmx(r) { hxRedirect(w, "/customers/"+itoa(c.ID)) } else { http.Redirect(w, r, "/customers/"+itoa(c.ID), http.StatusSeeOther) }
}

func editCustomer(w http.ResponseWriter, r *http.Request, id int64) {
	c, err := models.GetCustomer(id)
	if err != nil { http.NotFound(w, r); return }
	render(w, "customers/form", map[string]any{
		"Title": "编辑客户", "_breadcrumb": `<a href="/customers" class="text-brand-600 hover:text-brand-700">客户</a> <span class="text-gray-400">/</span> 编辑`,
		"Module": "customers", "Customer": c,
	})
}

func updateCustomer(w http.ResponseWriter, r *http.Request, id int64) {
	c := &models.Customer{ID: id, Name: r.FormValue("name"), Industry: r.FormValue("industry"), Phone: r.FormValue("phone"), Email: r.FormValue("email"), Website: r.FormValue("website"), Address: r.FormValue("address"), Notes: r.FormValue("notes")}
	if err := models.UpdateCustomer(c); err != nil {
		if isHtmx(r) { hxToast(w, "更新失败", "error") } else { http.Error(w, err.Error(), http.StatusInternalServerError) }
		return
	}
	if isHtmx(r) { hxRedirect(w, "/customers/"+itoa(id)) } else { http.Redirect(w, r, "/customers/"+itoa(id), http.StatusSeeOther) }
}

func deleteCustomer(w http.ResponseWriter, r *http.Request, id int64) {
	models.DeleteCustomer(id)
	if isHtmx(r) { hxToast(w, "客户已删除", "success") } else { http.Redirect(w, r, "/customers", http.StatusSeeOther) }
}

func NewCustomerForm(w http.ResponseWriter, r *http.Request) {
	render(w, "customers/form", map[string]any{
		"Title": "新建客户", "_breadcrumb": `<a href="/customers" class="text-brand-600 hover:text-brand-700">客户</a> <span class="text-gray-400">/</span> 新建`,
		"Module": "customers", "Customer": &models.Customer{},
	})
}
