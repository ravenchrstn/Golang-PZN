package main

import (
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func TestStatic(t *testing.T) {
	app := fiber.New()

	// static sebagai file server, langsung kasih file kalau akses (tidak bisa digunakan bersamaan dengan app.Get, dll)
	app.Static("/public", "./source") // route /public akan mengakses folder /source

	req := httptest.NewRequest("GET", "/public/contoh.txt", nil)
	res, err := app.Test(req)
	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)
	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "ni ai wo", string(bytes))
}
