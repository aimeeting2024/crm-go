package handlers

import (
	"net/http"

	"crm-go/models"
)

func Products(w http.ResponseWriter, r *http.Request) {
	id, err := getQueryID(r)
	if err != nil {
		if r.Method == http.MethodPost {
			createProduct(w, r)
			return
		}
		listProducts(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		if len(r.URL.Path) >= 5 && r.URL.Path[len(r.URL.Path)-5:] == "/edit" {
			editProduct(w, r, id)
			return
		}
		getProduct(w, r, id)
	case http.MethodPost, http.MethodPut:
		updateProduct(w, r, id)
	case http.MethodDelete:
		deleteProduct(w, r, id)
	}
}

func listProducts(w http.ResponseWriter, r *http.Request) {
	page, offset := getPagination(r)
	search := r.URL.Query().Get("q")

	list, err := models.ListProducts(search, offset, pageSize)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	total, _ := models.CountProducts(search)

	data := map[string]any{
		"Title":       "产品列表",
		"_breadcrumb": `<a href="/products" class="text-brand-600 hover:text-brand-700">产品</a>`,
		"Module":      "products",
		"List":        list,
		"Search":      search,
		"Page":        page,
		"TotalPages":  totalPages(total),
		"Total":       total,
	}
	if isHtmx(r) {
		renderPartial(w, "products/list", data)
	} else {
		render(w, "products/list", data)
	}
}

func getProduct(w http.ResponseWriter, r *http.Request, id int64) {
	p, err := models.GetProduct(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	invoices, _ := models.InvoicesByProduct(id)

	render(w, "products/detail", map[string]any{
		"Title":       p.Name + " - 产品详情",
		"_breadcrumb": `<a href="/products" class="text-brand-600 hover:text-brand-700">产品</a> <span class="text-gray-400">/</span> ` + p.Name,
		"Module":      "products",
		"Product":     p,
		"Invoices":    invoices,
	})
}

func createProduct(w http.ResponseWriter, r *http.Request) {
	p := &models.Product{
		Name: r.FormValue("name"), Model: r.FormValue("model"), Description: r.FormValue("description"),
		UnitPrice: formFloat(r, "unit_price"), Unit: r.FormValue("unit"),
		Category: r.FormValue("category"), Notes: r.FormValue("notes"),
	}
	if err := models.CreateProduct(p); err != nil {
		if isHtmx(r) {
			hxToast(w, "创建失败", "error")
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if isHtmx(r) {
		hxRedirect(w, "/products/"+itoa(p.ID))
	} else {
		http.Redirect(w, r, "/products/"+itoa(p.ID), http.StatusSeeOther)
	}
}

func editProduct(w http.ResponseWriter, r *http.Request, id int64) {
	p, err := models.GetProduct(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	render(w, "products/form", map[string]any{
		"Title":       "编辑产品",
		"_breadcrumb": `<a href="/products" class="text-brand-600 hover:text-brand-700">产品</a> <span class="text-gray-400">/</span> 编辑`,
		"Module":      "products",
		"Product":     p,
	})
}

func updateProduct(w http.ResponseWriter, r *http.Request, id int64) {
	p := &models.Product{
		ID: id, Name: r.FormValue("name"), Model: r.FormValue("model"), Description: r.FormValue("description"),
		UnitPrice: formFloat(r, "unit_price"), Unit: r.FormValue("unit"),
		Category: r.FormValue("category"), Notes: r.FormValue("notes"),
	}
	if err := models.UpdateProduct(p); err != nil {
		if isHtmx(r) {
			hxToast(w, "更新失败", "error")
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if isHtmx(r) {
		hxRedirect(w, "/products/"+itoa(id))
	} else {
		http.Redirect(w, r, "/products/"+itoa(id), http.StatusSeeOther)
	}
}

func deleteProduct(w http.ResponseWriter, r *http.Request, id int64) {
	models.DeleteProduct(id)
	if isHtmx(r) {
		hxToast(w, "产品已删除", "success")
	} else {
		http.Redirect(w, r, "/products", http.StatusSeeOther)
	}
}

func NewProductForm(w http.ResponseWriter, r *http.Request) {
	render(w, "products/form", map[string]any{
		"Title":       "新建产品",
		"_breadcrumb": `<a href="/products" class="text-brand-600 hover:text-brand-700">产品</a> <span class="text-gray-400">/</span> 新建`,
		"Module":      "products",
		"Product":     &models.Product{},
	})
}
