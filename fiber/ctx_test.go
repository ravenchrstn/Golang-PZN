package main

import (
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func TestCtx(t *testing.T) {
	app := fiber.New()
	app.Get("/hello", func(ctx *fiber.Ctx) error {
		name := ctx.Query("name", "Guest") // kalau query name tidak ada, maka Guest menjadi default value
		return ctx.SendString("Hello " + name)
	})

	req := httptest.NewRequest("GET", "/hello?name=Anya", nil)
	res, err := app.Test(req)
	assert.Nil(t, err)
	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello Anya", string(bytes))
}
