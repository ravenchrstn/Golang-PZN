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

func SimpleHTML(w http.ResponseWriter, r *http.Request) {
	templateText := "<html><body>{{.}}</body></html>"
	// t, err := template.New("SIMPLE").Parse(templateText)
	// if err != nil {
	// 	panic(err)
	// }

	t := template.Must(template.New("SIMPL").Parse(templateText))

	t.ExecuteTemplate(w, "SIMPL", "Hello From SimpleHTML")
}

func TestTemplate(t *testing.T) {
	req := httptest.NewRequest("GET", "http://localhost:8080", nil)
	rec := httptest.NewRecorder()

	SimpleHTML(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(string(body))
}

func SimpleHTMLFile(w http.ResponseWriter, r *http.Request) {
	t := template.Must(template.ParseFiles("./templates/simple.gohtml"))
	t.ExecuteTemplate(w, "simple.gohtml", "Hello From SimpleHTMLFile")
}

func TestTemplateFile(t *testing.T) {
	req := httptest.NewRequest("GET", "http://localhost:8080", nil)
	rec := httptest.NewRecorder()

	SimpleHTMLFile(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(string(body))
}

func SimpleHTMLDirectory(w http.ResponseWriter, r *http.Request) {
	t := template.Must(template.ParseGlob("./templates/*.gohtml"))
	t.ExecuteTemplate(w, "simple.gohtml", "Hello From SimpleHTMLFile")
}

func TestTemplateDirectory(t *testing.T) {
	req := httptest.NewRequest("GET", "http://localhost:8080", nil)
	rec := httptest.NewRecorder()

	SimpleHTMLDirectory(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(string(body))
}

//go:embed templates/*.gohtml
var templates embed.FS

func TemplateEmbed(w http.ResponseWriter, r *http.Request) {
	t := template.Must(template.ParseFS(templates, "templates/*.gohtml"))
	t.ExecuteTemplate(w, "simple.gohtml", "Hello From SimpleHTMLFile")
}

func TestTemplateEmbed(t *testing.T) {
	req := httptest.NewRequest("GET", "http://localhost:8080", nil)
	rec := httptest.NewRecorder()

	TemplateEmbed(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(string(body))
}

func EmbedMoreTemplate(w http.ResponseWriter, r *http.Request) {
	// m := map[string]interface{}{
	// 	"Title": "Kimetsu No Yaiba",
	// 	"Name":  "Kamado Tanjiro",
	// }

	s := struct {
		Title interface{}
		Name  interface{}
	}{
		Title: "Kimetsu No Yaiba",
		Name:  "Kamado Tanjiro",
	}

	t := template.Must(template.ParseFS(templates, "templates/*.gohtml"))
	t.ExecuteTemplate(w, "template_file.gohtml", s)
}

func TestEmbedMoreTemplate(t *testing.T) {
	req := httptest.NewRequest("GET", "http://localhost:8080", nil)
	rec := httptest.NewRecorder()

	EmbedMoreTemplate(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(string(body))
}

func EmbedIfElse(w http.ResponseWriter, r *http.Request) {
	// m := map[string]interface{}{
	// 	"Title": "Kimetsu No Yaiba",
	// 	"Name":  "Kamado Tanjiro",
	// }

	s := struct {
		Title interface{}
		Name  interface{}
	}{
		Title: "Kimetsu No Yaiba",
		Name:  "Kamado Tanjiro",
	}

	t := template.Must(template.ParseFS(templates, "templates/*.gohtml"))
	t.ExecuteTemplate(w, "ifelse.gohtml", s)
}

func TestEmbedIfElse(t *testing.T) {
	req := httptest.NewRequest("GET", "http://localhost:8080", nil)
	rec := httptest.NewRecorder()

	EmbedIfElse(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(string(body))
}

func EmbedValueOperator(w http.ResponseWriter, r *http.Request) {
	// m := map[string]interface{}{
	// 	"Title": "Kimetsu No Yaiba",
	// 	"Name":  "Kamado Tanjiro",
	// }

	s := struct {
		Title interface{}
		Name  interface{}
		Value interface{}
	}{
		Title: "Kimetsu No Yaiba",
		Name:  "Kamado Tanjiro",
		Value: 90,
	}

	t := template.Must(template.ParseFS(templates, "templates/*.gohtml"))
	t.ExecuteTemplate(w, "ifelse.gohtml", s)
}

func TestEmbedValueOperator(t *testing.T) {
	req := httptest.NewRequest("GET", "http://localhost:8080", nil)
	rec := httptest.NewRecorder()

	EmbedValueOperator(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(string(body))
}

func EmbedRange(w http.ResponseWriter, r *http.Request) {
	// m := map[string]interface{}{
	// 	"Title": "Kimetsu No Yaiba",
	// 	"Name":  "Kamado Tanjiro",
	// }

	s := struct {
		Title    interface{}
		Name     interface{}
		Value    interface{}
		Siblings interface{}
	}{
		Title:    "Kimetsu No Yaiba",
		Name:     "Kamado Tanjiro",
		Value:    90,
		Siblings: []string{"Nezuko", "Takeo", "Hanako", "Shigeru", "Rokuta"},
	}

	t := template.Must(template.ParseFS(templates, "templates/*.gohtml"))
	t.ExecuteTemplate(w, "range.gohtml", s)
}

func TestEmbedRange(t *testing.T) {
	req := httptest.NewRequest("GET", "http://localhost:8080", nil)
	rec := httptest.NewRecorder()

	EmbedRange(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(string(body))
}

func WithTemplate(w http.ResponseWriter, r *http.Request) {
	s := struct {
		Title    interface{}
		Name     interface{}
		Value    interface{}
		Siblings interface{}
	}{
		Title: "Kimetsu No Yaiba",
		Name:  "Kamado Tanjiro",
		Value: 90,
		Siblings: struct {
			First  interface{}
			Second interface{}
			Third  interface{}
			Fourth interface{}
			Fifth  interface{}
		}{
			First:  "Nezuko",
			Second: "Takeo",
			Third:  "Hanako",
			Fourth: "Shigeru",
			Fifth:  "Rokuta",
		},
	}

	t := template.Must(template.ParseFS(templates, "templates/*.gohtml"))
	t.ExecuteTemplate(w, "with_template.gohtml", s)
}

func TestWithTemplate(t *testing.T) {
	req := httptest.NewRequest("GET", "http://localhost:8080", nil)
	rec := httptest.NewRecorder()

	WithTemplate(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(string(body))
}

func LayoutTemplate(w http.ResponseWriter, r *http.Request) {
	s := struct {
		Title    interface{}
		Name     interface{}
		Value    interface{}
		Siblings interface{}
	}{
		Title: "Kimetsu No Yaiba",
		Name:  "Kamado Tanjiro",
		Value: 90,
		Siblings: struct {
			First  interface{}
			Second interface{}
			Third  interface{}
			Fourth interface{}
			Fifth  interface{}
		}{
			First:  "Nezuko",
			Second: "Takeo",
			Third:  "Hanako",
			Fourth: "Shigeru",
			Fifth:  "Rokuta",
		},
	}

	t := template.Must(template.ParseFS(templates, "templates/*.gohtml"))
	t.ExecuteTemplate(w, "layout", s)
}

func TestLayoutTemplate(t *testing.T) {
	req := httptest.NewRequest("GET", "http://localhost:8080", nil)
	rec := httptest.NewRecorder()

	LayoutTemplate(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(string(body))
}

type Person struct {
	Title    any
	Name     any
	Value    any
	Siblings any
}

var a = Person{
	Title: "Kimetsu No Yaiba",
	Name:  "Kamado Tanjiro",
	Value: 90,
	Siblings: []string{
		"Nezuko", "A", "B", "C",
	},
}

func (person *Person) GetNumber(index int) int {
	return index + 1
}

func TemplateFunction(w http.ResponseWriter, r *http.Request) {
	t := template.Must(template.ParseFS(templates, "templates/*.gohtml"))
	t.ExecuteTemplate(w, "template_function", &a)
}

func TestTemplateFunction(t *testing.T) {
	req := httptest.NewRequest("GET", "http://localhost:8080", nil)
	rec := httptest.NewRecorder()

	TemplateFunction(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	fmt.Println(string(body))
}
