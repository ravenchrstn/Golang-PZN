package web

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func FunctionPipelines(w http.ResponseWriter, r *http.Request) {
	funcs := template.FuncMap{
		"incrementByOne": func(a int) int {
			return a + 1
		},
		"sum": func(a, b int) int {
			return a + b
		},
	}

	t := template.Must(template.New("function_pipelines").Funcs(funcs).Parse(`{{sum 2 3 | incrementByOne}}`))
	t.ExecuteTemplate(w, "function_pipelines", nil)
}

func TestFunctionPipelines(t *testing.T) {
	req := httptest.NewRequest("GET", "http://localhost:8080", nil)
	rec := httptest.NewRecorder()

	FunctionPipelines(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(string(body))
}
