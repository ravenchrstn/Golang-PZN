package web

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func GlobalFunc(w http.ResponseWriter, r *http.Request) {
	funcs := template.FuncMap{
		"incrementByOne": func(a int) int {
			return a + 1
		},
		"sum": func(a, b int) int {
			return a + b
		},
	}

	t := template.Must(template.New("global_func").Funcs(funcs).Parse(
		`{{incrementByOne 2}}
	{{printf "%d + %d = %d" 2 3 (sum 2 3)}}`))
	t.ExecuteTemplate(w, "global_func", nil)
}

func TestGlobalFunc(t *testing.T) {
	req := httptest.NewRequest("GET", "http://localhost:8080", nil)
	rec := httptest.NewRecorder()

	GlobalFunc(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(string(body))
}
