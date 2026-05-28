package handlers

import (
	"net/http"
	"strconv"
)

const pageSize = 20

func getQueryID(r *http.Request) (int64, error) {
	idStr := r.PathValue("id")
	return strconv.ParseInt(idStr, 10, 64)
}

func getPagination(r *http.Request) (int, int) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * pageSize
	return page, offset
}

func totalPages(total int) int {
	if total == 0 {
		return 1
	}
	return (total + pageSize - 1) / pageSize
}

func formInt64(r *http.Request, key string) int64 {
	v, _ := strconv.ParseInt(r.FormValue(key), 10, 64)
	return v
}

func formFloat(r *http.Request, key string) float64 {
	v, _ := strconv.ParseFloat(r.FormValue(key), 64)
	return v
}

func formBool(r *http.Request, key string) bool {
	return r.FormValue(key) == "true"
}

func formNullableInt64(r *http.Request, key string) *int64 {
	s := r.FormValue(key)
	if s == "" {
		return nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil
	}
	return &v
}

func getMethod(r *http.Request) string {
	if r.Method == http.MethodPost {
		if m := r.FormValue("_method"); m != "" {
			return m
		}
	}
	return r.Method
}
