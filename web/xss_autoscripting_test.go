package web

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// dia sudah auto escape secara otomatis

func AutoEscape(w http.ResponseWriter, r *http.Request) {
	myTemplates.ExecuteTemplate(w, "xss_autoescape.gohtml", map[string]any{
		"Title":      "Golang Auto Escape",
		"Body":       template.HTML("<h2>Selamat Belajar Golang Auto Escape</h2>"),
		"SecondBody": "<h2>Selamat Belajar Golang Auto Escape</h2>",
	})
}

func XSSCase(w http.ResponseWriter, r *http.Request) {
	myTemplates.ExecuteTemplate(w, "xss_autoescape.gohtml", map[string]any{
		"Title":      "Golang Auto Escape",
		"Body":       template.HTML("<h2>ini template</h2>"),
		"SecondBody": "<h2>Selamat Belajar Golang Auto Escape</h2>",
	})
}

func TestAutoEscape(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "http://localhost:8080/?body=<p>alert</p>", nil)

	XSSCase(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(string(body))
}

func TestServerAutoEscape(t *testing.T) {
	server := http.Server{
		Addr:    "localhost:8080",
		Handler: http.HandlerFunc(XSSCase),
	}

	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
