package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func TestHttpRequest(t *testing.T) {
	app := fiber.New()
	app.Get("/hello", func(ctx *fiber.Ctx) error {
		first := ctx.Get("firstname")   // ambil dari header
		last := ctx.Cookies("lastname") // cookie
		return ctx.SendString("Hello " + first + " " + last)
	})

	req := httptest.NewRequest("GET", "/hello", nil)
	req.Header.Set("firstname", "Raven")
	req.AddCookie(&http.Cookie{Name: "lastname", Value: "Christian"})
	res, err := app.Test(req)
	assert.Nil(t, err)
	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)

	assert.Equal(t, "Hello Raven Christian", string(bytes))
}

func TestRouteParameter(t *testing.T) {
	app := fiber.New()
	app.Get("/hello/:userId/orders/:orderId", func(ctx *fiber.Ctx) error {
		userId := ctx.Params("userId")
		orderId := ctx.Params("orderId")
		return ctx.SendString("UserId " + userId + " dengan OrderId " + orderId)
	})

	req := httptest.NewRequest("GET", "/hello/2/orders/4", nil)
	res, err := app.Test(req)
	assert.Nil(t, err)
	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)

	assert.Equal(t, "UserId 2 dengan OrderId 4", string(bytes))
}

func TestForm(t *testing.T) {
	app := fiber.New()
	app.Post("/hello", func(ctx *fiber.Ctx) error {
		name := ctx.FormValue("name")
		return ctx.SendString("Name: " + name)
	})
	body := strings.NewReader("name=Eko")
	req := httptest.NewRequest("POST", "/hello", body)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	res, err := app.Test(req)
	assert.Nil(t, err)
	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)

	assert.Equal(t, "Name: Eko", string(bytes))
}

//go:embed source/contoh.txt
var contohFile []byte

func TestFormUpload(t *testing.T) {
	app := fiber.New()
	app.Post("/upload", func(ctx *fiber.Ctx) error {
		file, err := ctx.FormFile("file")
		if err != nil {
			return err
		}

		err = ctx.SaveFile(file, "./target/"+file.Filename)
		if err != nil {
			return err
		}
		return ctx.SendString("Upload Success")
	})

	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	file, _ := writer.CreateFormFile("file", "contoh.txt")
	file.Write(contohFile)
	writer.Close()

	req := httptest.NewRequest("POST", "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res, err := app.Test(req)
	assert.Nil(t, err)
	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)

	assert.Equal(t, "Upload Success", string(bytes))
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func TestRequestBodyJson(t *testing.T) {
	app := fiber.New()
	app.Post("/login", func(ctx *fiber.Ctx) error {
		body := ctx.Body()
		req := &LoginRequest{}
		err := json.Unmarshal(body, req)
		if err != nil {
			return err
		}

		return ctx.SendString("Login Success " + req.Username)
	})

	body := strings.NewReader(`{"username" : "Raven", "password" : "Christian"}`)

	req := httptest.NewRequest("POST", "/login", body)
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	assert.Nil(t, err)
	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)

	assert.Equal(t, "Login Success Raven", string(bytes))
}

type RegisterRequest struct {
	Username string `json:"username" xml:"username" form:"username"`
	Password string `json:"password" xml:"password" form:"password"`
	Name     string `json:"name" xml:"name" form:"name"`
}

func TestBodyParser(t *testing.T) {
	app := fiber.New()
	app.Post("/register", func(ctx *fiber.Ctx) error {
		req := &RegisterRequest{}
		err := ctx.BodyParser(req)
		if err != nil {
			return err
		}

		return ctx.SendString("Register Success " + req.Name)
	})

	body := strings.NewReader(`{"username" : "Raven", "password" : "Christian", "name" : "Raven Christian"}`) //json

	// body := strings.NewReader(`username=Raven&password=Christian&name=Raven+Christian`) // parser form

	// body := strings.NewReader(
	// 	`<RegisterRequest>
	// 		<username>Raven</username>
	// 		<password>Christian</password>
	// 		<name>Raven Christian</name>
	// 	</RegisterRequest>`) // xml

	req := httptest.NewRequest("POST", "/register", body)
	req.Header.Set("Content-Type", "application/json")
	// req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// req.Header.Set("Content-Type", "application/xml")
	res, err := app.Test(req)
	assert.Nil(t, err)
	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)

	// assert.Equal(t, "Register Success Raven", string(bytes))
	assert.Equal(t, "Register Success Raven Christian", string(bytes))
}

func TestResponseJson(t *testing.T) {
	app := fiber.New()
	app.Get("/user", func(ctx *fiber.Ctx) error {
		return ctx.JSON(fiber.Map{
			"username": "Raven",
			"password": "Christian",
		})
	})

	req := httptest.NewRequest("GET", "/user", nil)
	res, err := app.Test(req)
	assert.Nil(t, err)
	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)

	// assert.Equal(t, "Register Success Raven", string(bytes))
	assert.Equal(t, `{"password":"Christian","username":"Raven"}`, string(bytes))
}
