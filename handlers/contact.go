package handlers

import (
	"net/http"

	"crm-go/models"
)

func Contacts(w http.ResponseWriter, r *http.Request) {
	id, err := getQueryID(r)
	if err != nil {
		if r.Method == http.MethodPost {
			createContact(w, r)
			return
		}
		listContacts(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		if len(r.URL.Path) >= 5 && r.URL.Path[len(r.URL.Path)-5:] == "/edit" {
			editContact(w, r, id)
			return
		}
		getContact(w, r, id)
	case http.MethodPost, http.MethodPut:
		updateContact(w, r, id)
	case http.MethodDelete:
		deleteContact(w, r, id)
	}
}

func listContacts(w http.ResponseWriter, r *http.Request) {
	page, offset := getPagination(r)
	search := r.URL.Query().Get("q")

	list, err := models.ListContacts(search, offset, pageSize)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	total, _ := models.CountContacts(search)

	data := map[string]any{
		"Title":       "联系人列表",
		"_breadcrumb": `<a href="/contacts" class="text-brand-600 hover:text-brand-700">联系人</a>`,
		"Module":      "contacts",
		"List":        list,
		"Search":      search,
		"Page":        page,
		"TotalPages":  totalPages(total),
		"Total":       total,
	}
	if isHtmx(r) {
		renderPartial(w, "contacts/list", data)
	} else {
		render(w, "contacts/list", data)
	}
}

func getContact(w http.ResponseWriter, r *http.Request, id int64) {
	c, err := models.GetContact(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	render(w, "contacts/detail", map[string]any{
		"Title":       c.Name + " - 联系人详情",
		"_breadcrumb": `<a href="/contacts" class="text-brand-600 hover:text-brand-700">联系人</a> <span class="text-gray-400">/</span> ` + c.Name,
		"Module":      "contacts",
		"Contact":     c,
	})
}

func createContact(w http.ResponseWriter, r *http.Request) {
	c := &models.Contact{
		CustomerID: formInt64(r, "customer_id"),
		Name: r.FormValue("name"), Title: r.FormValue("title"),
		Phone: r.FormValue("phone"), Email: r.FormValue("email"),
		Department: r.FormValue("department"), IsPrimary: formBool(r, "is_primary"),
		Notes: r.FormValue("notes"),
	}
	if err := models.CreateContact(c); err != nil {
		if isHtmx(r) {
			hxToast(w, "创建失败", "error")
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if isHtmx(r) {
		hxRedirect(w, "/contacts/"+itoa(c.ID))
	} else {
		http.Redirect(w, r, "/contacts/"+itoa(c.ID), http.StatusSeeOther)
	}
}

func editContact(w http.ResponseWriter, r *http.Request, id int64) {
	c, err := models.GetContact(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	customers, _ := models.AllCustomers()
	render(w, "contacts/form", map[string]any{
		"Title":       "编辑联系人",
		"_breadcrumb": `<a href="/contacts" class="text-brand-600 hover:text-brand-700">联系人</a> <span class="text-gray-400">/</span> 编辑`,
		"Module":      "contacts",
		"Contact":     c,
		"Customers":   customers,
	})
}

func updateContact(w http.ResponseWriter, r *http.Request, id int64) {
	c := &models.Contact{
		ID:         id,
		CustomerID: formInt64(r, "customer_id"),
		Name: r.FormValue("name"), Title: r.FormValue("title"),
		Phone: r.FormValue("phone"), Email: r.FormValue("email"),
		Department: r.FormValue("department"), IsPrimary: formBool(r, "is_primary"),
		Notes: r.FormValue("notes"),
	}
	if err := models.UpdateContact(c); err != nil {
		if isHtmx(r) {
			hxToast(w, "更新失败", "error")
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if isHtmx(r) {
		hxRedirect(w, "/contacts/"+itoa(id))
	} else {
		http.Redirect(w, r, "/contacts/"+itoa(id), http.StatusSeeOther)
	}
}

func deleteContact(w http.ResponseWriter, r *http.Request, id int64) {
	models.DeleteContact(id)
	if isHtmx(r) {
		hxToast(w, "联系人已删除", "success")
	} else {
		http.Redirect(w, r, "/contacts", http.StatusSeeOther)
	}
}

func NewContactForm(w http.ResponseWriter, r *http.Request) {
	customerID := formInt64(r, "customer_id")
	customers, _ := models.AllCustomers()
	c := &models.Contact{CustomerID: customerID}
	render(w, "contacts/form", map[string]any{
		"Title":       "新建联系人",
		"_breadcrumb": `<a href="/contacts" class="text-brand-600 hover:text-brand-700">联系人</a> <span class="text-gray-400">/</span> 新建`,
		"Module":      "contacts",
		"Contact":     c,
		"Customers":   customers,
	})
}
