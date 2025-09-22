package main

import (
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func TestDownloadFile(t *testing.T) {
	app := fiber.New()

	app.Get("/download", func(ctx *fiber.Ctx) error {
		return ctx.Download("./source/contoh.txt", "niaiwo.txt") // maksa download, dan Download() mengembalikan isinya
	})

	req := httptest.NewRequest("GET", "/download", nil)
	res, err := app.Test(req)

	assert.Nil(t, err)
	assert.Equal(t, 200, res.StatusCode)
	assert.Equal(t, "attachment; filename=\"niaiwo.txt\"", res.Header.Get("Content-Disposition"))

	bytes, err := io.ReadAll(res.Body)
	assert.Nil(t, err)
	assert.Equal(t, "ni ai wo", string(bytes))
}
