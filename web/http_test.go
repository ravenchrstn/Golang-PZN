package web

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello World")
}

func SayHello(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	name := query.Get("name")
	if name == "" {
		fmt.Fprint(w, "Hello")
	} else {
		fmt.Fprint(w, "Hello "+name)
	}
}

func TestHttp(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080?name=raven", nil)
	recorder := httptest.NewRecorder()

	// HelloHandler(recorder, request)
	SayHello(recorder, request)

	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	bodyString := string(body)
	fmt.Println(bodyString)
}

func MultipleQueryParameterHello(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	firstname := query.Get("firstname")
	lastname := query.Get("lastname")

	if firstname != "" && lastname != "" {
		fmt.Fprintf(w, "Hey %s %s", firstname, lastname)
	} else if firstname != "" {
		fmt.Fprintf(w, "Hey %s", firstname)
	} else if lastname != "" {
		fmt.Fprintf(w, "Hey %s", lastname)
	}
}

func TestHttpMultipleQuery(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080?firstname=raven&lastname=chrisitan", nil)
	recorder := httptest.NewRecorder()

	MultipleQueryParameterHello(recorder, request)

	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	bodyString := string(body)
	fmt.Println(bodyString)
}

func MultipleParameterValuesHello(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	names := query["name"]
	fmt.Fprint(w, strings.Join(names, " "))

}

func TestHttpMultipleParameterValues(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080?name=raven&name=christian", nil)
	recorder := httptest.NewRecorder()

	MultipleParameterValuesHello(recorder, request)

	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)
	bodyString := string(body)
	fmt.Println(bodyString)
}
