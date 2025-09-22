package web

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func ResponseCode(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		panic(err)
	}

	name := r.PostForm.Get("name")

	if name != "" {
		w.WriteHeader(200)
		fmt.Fprintf(w, "Nama saya %s", name)
	} else {
		w.WriteHeader(400)
		fmt.Fprint(w, "Saya tidak punya nama")
	}
}

func TestResponseCode(t *testing.T) {
	requestBody := strings.NewReader("name=Raven Christian")
	request := httptest.NewRequest("POST", "http://localhost:8080", requestBody)
	request.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()
	ResponseCode(recorder, request)

	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	code := response.StatusCode
	fmt.Println(string(body))
	fmt.Printf("Status Code: %d\n", code)
}
