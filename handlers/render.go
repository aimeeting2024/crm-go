package handlers

import (
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
)

var tpl *template.Template

func InitTemplates() error {
	funcMap := template.FuncMap{
		"dict":          dict,
		"or":            or,
		"add":           func(a, b int) int { return a + b },
		"subtract":      func(a, b int) int { return a - b },
		"subtractFloat": func(a, b float64) float64 { return a - b },
		"truncate":      truncate,
		"derefInt64":    derefInt64,
		"itoa":          itoa,
	}
	tpl = template.New("").Funcs(funcMap)
	return filepath.WalkDir("templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil { return err }
		if d.IsDir() || !strings.HasSuffix(path, ".html") { return nil }
		_, err = tpl.ParseFiles(path)
		return err
	})
}

func render(w http.ResponseWriter, name string, data map[string]any) {
	if data == nil { data = map[string]any{} }
	if bc, ok := data["_breadcrumb"].(string); ok { data["Breadcrumb"] = template.HTML(bc) }
	if err := tpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("Template error in %s: %v", name, err)
	}
}

// Template helper functions
func dict(v ...any) map[string]any {
	m := make(map[string]any)
	for i := 0; i+1 < len(v); i += 2 {
		key, _ := v[i].(string)
		m[key] = v[i+1]
	}
	return m
}
func or(a, b string) string                  { if a != "" { return a }; return b }
func truncate(s string, n int) string         { r := []rune(s); if len(r) > n { return string(r[:n])+"..." }; return s }
func derefInt64(p *int64) int64               { if p == nil { return 0 }; return *p }
func itoa(i int64) string                     { return strconv.FormatInt(i, 10) }
