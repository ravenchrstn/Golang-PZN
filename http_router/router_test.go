package main

import (
	"embed"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
)

func TestRouter(t *testing.T) {
	router := httprouter.New()
	router.GET("/", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		io.WriteString(w, "Hello World!\n")
	})
	router.GET("/products/:productId", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		productName := "Product " + p.ByName("productId")
		io.WriteString(w, productName)
	})
	// router.GET("/products/:productId/users/:userId", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	// 	productName := "Product " + p.ByName("productId")
	// 	userName := "User " + p.ByName("userId")
	// 	io.WriteString(w, productName+" : "+userName)
	// })
	router.GET("/products/:productId/*images", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		// kita harus matiin dulu yang /products/:productId/users/:userId sehingga nanti sehingga yang kita ketik setelah /products/:productId tidak masuk ke /users/:userId karena catch all parameter
		productName := "Product " + p.ByName("productId")
		userName := "Image " + p.ByName("images")
		io.WriteString(w, productName+" : "+userName)
	})

	// req := httptest.NewRequest("GET", "http://localhost:8080/", nil)
	// req := httptest.NewRequest("GET", "http://localhost:8080/products/1", nil)
	// req := httptest.NewRequest("GET", "http://localhost:8080/products/2/users/3", nil)
	req := httptest.NewRequest("GET", "http://localhost:8080/products/2/sukasuka", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	res := rec.Result()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		panic(err)
	}
	// assert.Equal(t, "Hello World!", string(body), "Tidak sama!")
	// assert.Equal(t, "Product 2", string(body), "Tidak sama!")
	// assert.Equal(t, "Product 2 : User 3", string(body), "Tidak sama!")
	assert.Equal(t, "Product 2 : Image /sukasuka", string(body), "Tidak sama!")
}

//go:embed resources
var resources embed.FS

func TestServeFile(t *testing.T) {
	router := httprouter.New()

	dir, err := fs.Sub(resources, "resources")
	if err != nil {
		panic(err)
	}
	router.ServeFiles("/files/*filepath", http.FS(dir))

	req := httptest.NewRequest("GET", "http://localhost:8080/files/hello.txt", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	body, err := io.ReadAll(rec.Result().Body)
	if err != nil {
		panic(err)
	}
	assert.Equal(t, "Hai Dunia!", string(body))
}
