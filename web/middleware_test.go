package web

import (
	"fmt"
	"net/http"
	"os"
	"testing"
)

type LogMiddleware struct {
	Handler http.Handler
}

type ErrorHandler struct {
	Handler http.Handler
}

func (handler *ErrorHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		err := recover()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			// fmt.Fprint(w, "Error :", err)
		}
	}()

	fmt.Println("sebelum execute error handler")
	handler.Handler.ServeHTTP(w, r)
	fmt.Println("setelah execute error handler")
}

func (handler *LogMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Println("sebelum execute log middleware")
	handler.Handler.ServeHTTP(w, r)
	fmt.Println("setelah execute log middleware")
}

func TestMiddleware(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "halo")
	})

	mux.HandleFunc("/panic", func(w http.ResponseWriter, r *http.Request) {
		defer fmt.Println("ini sebelum di handlefunc")
		panic("oops")
		// fmt.Println("ini setelah di handlefunc")
	})

	middleware := &LogMiddleware{
		Handler: mux,
	}

	errorHandler := &ErrorHandler{
		Handler: middleware,
	}

	server := http.Server{
		Addr:    "localhost:8080",
		Handler: errorHandler,
	}

	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}

	po, _ := os.OpenFile("po", os.O_RDONLY, 0666)
	// po := bufio.NewReader("po")
	fmt.Println(po)
}
