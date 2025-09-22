package main

import (
	"io"
	"net/http"
	"testing"

	"github.com/julienschmidt/httprouter"
)

func TestPanicAndNotFoundHandler(t *testing.T) {
	router := httprouter.New()
	router.PanicHandler = func(w http.ResponseWriter, r *http.Request, i any) {
		io.WriteString(w, "Cie Kena Panic!")
	}

	router.NotFound = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "Cie Ga Ketemu!")
	})

	router.GET("/", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		io.WriteString(w, "Halo dunia!\n")
		io.WriteString(w, "Halo dunia!")
	})

	router.GET("/panic", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		io.WriteString(w, "Halo panic!\n")
		panic("waduh")
	})

	server := http.Server{
		Addr:    "localhost:8080",
		Handler: router,
	}

	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
