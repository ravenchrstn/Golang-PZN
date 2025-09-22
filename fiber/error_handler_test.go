package main

import (
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/stretchr/testify/assert"
)

func TestErrorHandler(t *testing.T) {
	app := fiber.New()
	app.Get("/error", func(ctx *fiber.Ctx) error {
		return errors.New("ea")
	})

	req := httptest.NewRequest("GET", "/error", nil)
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 500, res.StatusCode)
	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Error: ups", string(bytes))
}

func TestRecover(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			return errors.New("ea")
		},
	})

	app.Use(recover.New())

	app.Get("/boom", func(ctx *fiber.Ctx) error { panic("oops") })
	req := httptest.NewRequest("GET", "/boom", nil)
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 500, res.StatusCode)
	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	// assert.Equal(t, "Error: ups", string(bytes))
	fmt.Println(string(bytes))
}
