package main

import (
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func TestRoutingGroup(t *testing.T) {
	app := fiber.New()
	helloWorld := func(ctx *fiber.Ctx) error {
		return ctx.SendString("Hello World!")
	}

	api := app.Group("/api")
	api.Get("/hello", helloWorld) // /api/hello
	api.Get("/world", helloWorld)

	web := app.Group("/web")
	web.Get("/hello", helloWorld) // /web/hello
	web.Get("/world", helloWorld)

	req := httptest.NewRequest("GET", "/web/hello", nil)
	// req := httptest.NewRequest("GET", "/api/hello", nil)
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello World!", string(bytes))
}
