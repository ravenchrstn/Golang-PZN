package web

import (
	"bytes"
	"embed"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func DownloadFile(w http.ResponseWriter, r *http.Request) {
	fileName := r.URL.Query().Get("file")

	if fileName == "" {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, "BAD REQUEST")
		return
	}

	w.Header().Add("Content-Disposition", "attachment; filename=\""+fileName+"\"")
	http.ServeFile(w, r, "resources/"+fileName)
}

func Upload(w http.ResponseWriter, r *http.Request) {
	file, fileHeader, err := r.FormFile("file")

	if err != nil {
		panic(err)
	}

	fileDestination, err := os.Create("resources/" + fileHeader.Filename)
	if err != nil {
		panic(err)
	}
	_, err = io.Copy(fileDestination, file)
	if err != nil {
		panic(err)
	}

	name := r.PostFormValue("name")
	myTemplates.ExecuteTemplate(w, "upload_success_gohtml", map[string]any{
		"Name": name,
		"File": "/static/" + fileHeader.Filename,
	})
	defer file.Close()
}

func UploadForm(w http.ResponseWriter, r *http.Request) {
	err := myTemplates.ExecuteTemplate(w, "upload_form_gohtml", nil)
	if err != nil {
		panic(err)
	}
}

//go:embed resources/*.jpg
var images embed.FS

func TestSuccessUploadForm(t *testing.T) {
	body := new(bytes.Buffer)
	w := multipart.NewWriter(body)
	w.WriteField("name", "Raven Christian")

	file, err := w.CreateFormFile("file", "NewLogo.jpg")
	if err != nil {
		panic(err)
	}

	logo, err := images.ReadFile("resources/bukti_dateng_opening.jpg")
	if err != nil {
		panic(err)
	}

	file.Write(logo)

	w.Close()

	req := httptest.NewRequest("POST", "localhost:8080", body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()

	Upload(rec, req)

	res := rec.Result()
	bodyResult, _ := io.ReadAll(res.Body)
	fmt.Println(string(bodyResult))
}

func TestUploadForm(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("/", UploadForm)
	mux.HandleFunc("/upload", Upload)
	mux.HandleFunc("/download", DownloadFile)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./resources"))))

	server := http.Server{
		Addr:    "localhost:8080",
		Handler: mux,
	}

	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
