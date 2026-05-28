package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func isHtmx(r *http.Request) bool {
	return r.Header.Get("HX-Request") != ""
}

func hxRedirect(w http.ResponseWriter, url string) {
	if url != "" {
		w.Header().Set("HX-Redirect", url)
	}
	w.WriteHeader(http.StatusOK)
}

func hxTrigger(w http.ResponseWriter, event, message, msgType string) {
	payload := map[string]any{
		event: map[string]string{
			"message": message,
			"type":    msgType,
		},
	}
	b, _ := json.Marshal(payload)
	w.Header().Set("HX-Trigger", string(b))
}

func hxToast(w http.ResponseWriter, message, msgType string) {
	hxTrigger(w, "show-toast", message, msgType)
}

// renderPartial renders a template without the layout wrapper (for HTMX responses).
func renderPartial(w http.ResponseWriter, name string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	data["Htmx"] = true
	data["Breadcrumb"] = data["_breadcrumb"]
	render(w, name, data)
}

// buildBreadcrumb stores breadcrumb in a way that render can handle
func bc(html string) string {
	return html
}

// strOr returns a if non-empty, else b
func strOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// fmt.Sprintf helpers to avoid importing fmt in templates
func formatFloat(f float64) string {
	return fmt.Sprintf("%.2f", f)
}

func formatInt(i int64) string {
	return fmt.Sprintf("%d", i)
}
