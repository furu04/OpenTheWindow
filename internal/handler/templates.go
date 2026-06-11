package handler

import (
	"fmt"
	"html/template"

	"github.com/furu04/openthewindow/web"
)

func LoadTemplates() (*template.Template, error) {
	funcs := template.FuncMap{
		"formatMinutes":  formatMinutes,
		"percent":        percent,
		"seq":            seq,
		"recordsPageURL": recordsPageURL,
		"toMinutes":      toMinutes,
		"containsString": containsString,
	}
	return template.New("base").Funcs(funcs).ParseFS(web.TemplatesFS, "templates/*.html")
}

func formatMinutes(m int) string {
	if m <= 0 {
		return "0分"
	}
	h := m / 60
	mm := m % 60
	switch {
	case h == 0:
		return fmt.Sprintf("%d分", mm)
	case mm == 0:
		return fmt.Sprintf("%d時間", h)
	default:
		return fmt.Sprintf("%d時間%d分", h, mm)
	}
}

func percent(value, total int) int {
	if total <= 0 {
		return 0
	}
	p := value * 100 / total
	switch {
	case p > 100:
		return 100
	case p < 0:
		return 0
	default:
		return p
	}
}

func seq(start, end int) []int {
	if end < start {
		return nil
	}
	out := make([]int, 0, end-start+1)
	for i := start; i <= end; i++ {
		out = append(out, i)
	}
	return out
}

func recordsPageURL(page int, categoryID int64) string {
	if categoryID > 0 {
		return fmt.Sprintf("/admin?page=%d&category_id=%d", page, categoryID)
	}
	return fmt.Sprintf("/admin?page=%d", page)
}

func toMinutes(seconds int) int {
	return seconds / 60
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
