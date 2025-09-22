package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
)

type Middleware struct {
	Handler http.Handler
}

func (middleware *Middleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	io.WriteString(os.Stdout, "sebelum handler utama\n")
	middleware.Handler.ServeHTTP(w, r)
	io.WriteString(os.Stdout, "setelah handler utama\n")
}

func TestMiddleware(t *testing.T) {
	router := httprouter.New()
	router.MethodNotAllowed = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "You are not allowed!")
	})

	router.POST("/", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		io.WriteString(w, "Masuk ke post!")
	})

	req := httptest.NewRequest("GET", "http://localhost:8080/", nil)
	rec := httptest.NewRecorder()

	middleware := &Middleware{
		Handler: router,
	}

	middleware.ServeHTTP(rec, req)

	body, err := io.ReadAll(rec.Result().Body)
	if err != nil {
		panic(err)
	}

	assert.Equal(t, "You are not allowed!", string(body))
}
