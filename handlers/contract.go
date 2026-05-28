package handlers

import (
	"net/http"

	"crm-go/models"
)

func Contracts(w http.ResponseWriter, r *http.Request) {
	id, err := getQueryID(r)
	if err != nil {
		if r.Method == http.MethodPost { createContract(w, r); return }
		listContracts(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if len(r.URL.Path) >= 9 && r.URL.Path[len(r.URL.Path)-9:] == "/delivery" { deliveryNote(w, r, id); return }
		if len(r.URL.Path) >= 5 && r.URL.Path[len(r.URL.Path)-5:] == "/edit" { editContract(w, r, id); return }
		getContract(w, r, id)
	case http.MethodPost, http.MethodPut: updateContract(w, r, id)
	case http.MethodDelete: deleteContract(w, r, id)
	}
}

func listContracts(w http.ResponseWriter, r *http.Request) {
	page, offset := getPagination(r)
	search := r.URL.Query().Get("q")

	list, err := models.ListContracts(search, offset, pageSize)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	total, _ := models.CountContracts(search)

	data := map[string]any{
		"Title":       "合同列表",
		"_breadcrumb": `<a href="/contracts" class="text-brand-600 hover:text-brand-700">合同</a>`,
		"Module":      "contracts",
		"List":        list,
		"Search":      search,
		"Page":        page,
		"TotalPages":  totalPages(total),
		"Total":       total,
	}
	if isHtmx(r) {
		renderPartial(w, "contracts/list", data)
	} else {
		render(w, "contracts/list", data)
	}
}

func getContract(w http.ResponseWriter, r *http.Request, id int64) {
	c, err := models.GetContract(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	invoices, _ := models.InvoicesByContract(id)
	payments, _ := models.PaymentsByContract(id)

	render(w, "contracts/detail", map[string]any{
		"Title":       c.Name + " - 合同详情",
		"_breadcrumb": `<a href="/contracts" class="text-brand-600 hover:text-brand-700">合同</a> <span class="text-gray-400">/</span> ` + c.Name,
		"Module":      "contracts",
		"Contract":    c,
		"Invoices":    invoices,
		"Payments":    payments,
	})
}

func createContract(w http.ResponseWriter, r *http.Request) {
	c := &models.Contract{
		CustomerID: formInt64(r, "customer_id"),
		ProjectID:  formNullableInt64(r, "project_id"),
		ContractNo: r.FormValue("contract_no"), Name: r.FormValue("name"),
		Amount: formFloat(r, "amount"), Status: r.FormValue("status"),
		StartDate: r.FormValue("start_date"), EndDate: r.FormValue("end_date"),
		Notes: r.FormValue("notes"),
	}
	if err := models.CreateContract(c); err != nil {
		if isHtmx(r) {
			hxToast(w, "创建失败", "error")
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if isHtmx(r) {
		hxRedirect(w, "/contracts/"+itoa(c.ID))
	} else {
		http.Redirect(w, r, "/contracts/"+itoa(c.ID), http.StatusSeeOther)
	}
}

func editContract(w http.ResponseWriter, r *http.Request, id int64) {
	c, err := models.GetContract(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	customers, _ := models.AllCustomers()
	projects, _ := models.AllProjects()
	render(w, "contracts/form", map[string]any{
		"Title":       "编辑合同",
		"_breadcrumb": `<a href="/contracts" class="text-brand-600 hover:text-brand-700">合同</a> <span class="text-gray-400">/</span> 编辑`,
		"Module":      "contracts",
		"Contract":    c,
		"Customers":   customers,
		"Projects":    projects,
	})
}

func updateContract(w http.ResponseWriter, r *http.Request, id int64) {
	c := &models.Contract{
		ID: id, CustomerID: formInt64(r, "customer_id"),
		ProjectID: formNullableInt64(r, "project_id"),
		ContractNo: r.FormValue("contract_no"), Name: r.FormValue("name"),
		Amount: formFloat(r, "amount"), Status: r.FormValue("status"),
		StartDate: r.FormValue("start_date"), EndDate: r.FormValue("end_date"),
		Notes: r.FormValue("notes"),
	}
	if err := models.UpdateContract(c); err != nil {
		if isHtmx(r) {
			hxToast(w, "更新失败", "error")
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if isHtmx(r) {
		hxRedirect(w, "/contracts/"+itoa(id))
	} else {
		http.Redirect(w, r, "/contracts/"+itoa(id), http.StatusSeeOther)
	}
}

func deleteContract(w http.ResponseWriter, r *http.Request, id int64) {
	models.DeleteContract(id)
	if isHtmx(r) {
		hxToast(w, "合同已删除", "success")
	} else {
		http.Redirect(w, r, "/contracts", http.StatusSeeOther)
	}
}

func deliveryNote(w http.ResponseWriter, r *http.Request, id int64) {
	c, err := models.GetContract(id)
	if err != nil { http.NotFound(w, r); return }
	cust, _ := models.GetCustomer(c.CustomerID)
	items, _ := models.GetInvoiceItemsByContract(id)
	render(w, "contracts/delivery", map[string]any{
		"Title":    "出库单 - " + c.ContractNo,
		"Contract": c, "Customer": cust, "Items": items, "Date": r.URL.Query().Get("date"),
	})
}

func NewContractForm(w http.ResponseWriter, r *http.Request) {
	customerID := formInt64(r, "customer_id")
	projectID := formInt64(r, "project_id")
	customers, _ := models.AllCustomers()
	projects, _ := models.AllProjects()
	c := &models.Contract{CustomerID: customerID, Status: "draft"}
	if projectID > 0 {
		c.ProjectID = &projectID
	}
	render(w, "contracts/form", map[string]any{
		"Title":       "新建合同",
		"_breadcrumb": `<a href="/contracts" class="text-brand-600 hover:text-brand-700">合同</a> <span class="text-gray-400">/</span> 新建`,
		"Module":      "contracts",
		"Contract":    c,
		"Customers":   customers,
		"Projects":    projects,
	})
}
