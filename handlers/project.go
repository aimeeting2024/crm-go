package handlers

import (
	"net/http"

	"crm-go/models"
)

func Projects(w http.ResponseWriter, r *http.Request) {
	id, err := getQueryID(r)
	if err != nil {
		if r.Method == http.MethodPost {
			createProject(w, r)
			return
		}
		listProjects(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		if len(r.URL.Path) >= 5 && r.URL.Path[len(r.URL.Path)-5:] == "/edit" {
			editProject(w, r, id)
			return
		}
		getProject(w, r, id)
	case http.MethodPost, http.MethodPut:
		updateProject(w, r, id)
	case http.MethodDelete:
		deleteProject(w, r, id)
	}
}

func listProjects(w http.ResponseWriter, r *http.Request) {
	page, offset := getPagination(r)
	search := r.URL.Query().Get("q")

	list, err := models.ListProjects(search, offset, pageSize)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	total, _ := models.CountProjects(search)

	data := map[string]any{
		"Title":       "项目列表",
		"_breadcrumb": `<a href="/projects" class="text-brand-600 hover:text-brand-700">项目</a>`,
		"Module":      "projects",
		"List":        list,
		"Search":      search,
		"Page":        page,
		"TotalPages":  totalPages(total),
		"Total":       total,
	}
	if isHtmx(r) {
		renderPartial(w, "projects/list", data)
	} else {
		render(w, "projects/list", data)
	}
}

func getProject(w http.ResponseWriter, r *http.Request, id int64) {
	p, err := models.GetProject(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	contracts, _ := models.ContractsByProject(id)

	render(w, "projects/detail", map[string]any{
		"Title":       p.Name + " - 项目详情",
		"_breadcrumb": `<a href="/projects" class="text-brand-600 hover:text-brand-700">项目</a> <span class="text-gray-400">/</span> ` + p.Name,
		"Module":      "projects",
		"Project":     p,
		"Contracts":   contracts,
	})
}

func createProject(w http.ResponseWriter, r *http.Request) {
	p := &models.Project{
		CustomerID:  formInt64(r, "customer_id"),
		Name:        r.FormValue("name"),
		Description: r.FormValue("description"),
		Status:      r.FormValue("status"),
		StartDate:   r.FormValue("start_date"),
		EndDate:     r.FormValue("end_date"),
		Budget:      formFloat(r, "budget"),
		Notes:       r.FormValue("notes"),
	}
	if err := models.CreateProject(p); err != nil {
		if isHtmx(r) {
			hxToast(w, "创建失败", "error")
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if isHtmx(r) {
		hxRedirect(w, "/projects/"+itoa(p.ID))
	} else {
		http.Redirect(w, r, "/projects/"+itoa(p.ID), http.StatusSeeOther)
	}
}

func editProject(w http.ResponseWriter, r *http.Request, id int64) {
	p, err := models.GetProject(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	customers, _ := models.AllCustomers()
	render(w, "projects/form", map[string]any{
		"Title":       "编辑项目",
		"_breadcrumb": `<a href="/projects" class="text-brand-600 hover:text-brand-700">项目</a> <span class="text-gray-400">/</span> 编辑`,
		"Module":      "projects",
		"Project":     p,
		"Customers":   customers,
	})
}

func updateProject(w http.ResponseWriter, r *http.Request, id int64) {
	p := &models.Project{
		ID:          id,
		CustomerID:  formInt64(r, "customer_id"),
		Name:        r.FormValue("name"), Description: r.FormValue("description"),
		Status:      r.FormValue("status"),
		StartDate:   r.FormValue("start_date"), EndDate: r.FormValue("end_date"),
		Budget:      formFloat(r, "budget"), Notes: r.FormValue("notes"),
	}
	if err := models.UpdateProject(p); err != nil {
		if isHtmx(r) {
			hxToast(w, "更新失败", "error")
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if isHtmx(r) {
		hxRedirect(w, "/projects/"+itoa(id))
	} else {
		http.Redirect(w, r, "/projects/"+itoa(id), http.StatusSeeOther)
	}
}

func deleteProject(w http.ResponseWriter, r *http.Request, id int64) {
	models.DeleteProject(id)
	if isHtmx(r) {
		hxToast(w, "项目已删除", "success")
	} else {
		http.Redirect(w, r, "/projects", http.StatusSeeOther)
	}
}

func NewProjectForm(w http.ResponseWriter, r *http.Request) {
	customerID := formInt64(r, "customer_id")
	customers, _ := models.AllCustomers()
	render(w, "projects/form", map[string]any{
		"Title":       "新建项目",
		"_breadcrumb": `<a href="/projects" class="text-brand-600 hover:text-brand-700">项目</a> <span class="text-gray-400">/</span> 新建`,
		"Module":      "projects",
		"Project":     &models.Project{CustomerID: customerID, Status: "active"},
		"Customers":   customers,
	})
}
