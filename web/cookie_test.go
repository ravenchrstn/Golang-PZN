package web

import (
	"fmt"
	"net/http"
	"testing"
)

func SetCookie(w http.ResponseWriter, r *http.Request) {
	cookie := new(http.Cookie)
	cookie.Name = "Login"
	cookie.Value = "successful"
	cookie.Path = "/"

	http.SetCookie(w, cookie)
	fmt.Fprint(w, "Success creating cookie\n")
}

func GetCookie(w http.ResponseWriter, r *http.Request) {
	_, err := r.Cookie("Login")
	if err != nil {
		fmt.Fprint(w, "No cookie")
	} else {
		fmt.Fprint(w, "There is cookie\n")
	}
}

// func TestCookie(t *testing.T) {
// 	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
// 	// request.Header.Add("Content-Type", "application/x-www-form-urlencoded")
// 	recorder := httptest.NewRecorder()
// 	SetCookie(recorder, request)
// 	GetCookie(recorder, request)

// 	response := recorder.Result()
// 	body, _ := io.ReadAll(response.Body)
// 	fmt.Println(string(body))
// }

func TestCookie(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/set-cookie", SetCookie)
	mux.HandleFunc("/get-cookie", GetCookie)

	server := http.Server{
		Addr:    "localhost:8080",
		Handler: mux,
	}

	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
