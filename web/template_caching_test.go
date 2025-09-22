package web

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

//go:embed templates/*.gohtml
var otherTemplates embed.FS

var myTemplates = template.Must(template.ParseFS(otherTemplates, "templates/*.gohtml"))

func TemplateCaching(w http.ResponseWriter, r *http.Request) {
	myTemplates.ExecuteTemplate(w, "simple.gohtml", "Hello HTML Template")
}

func TestTemplateCaching(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "localhost:8080", nil)

	TemplateCaching(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(string(body))
}
