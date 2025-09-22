package main

import (
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func TestClient(t *testing.T) {
	// app := fiber.New()
	client := fiber.AcquireClient()

	fiber.ReleaseClient(client)
}

func TestClientExample(t *testing.T) {
	client := fiber.AcquireClient()

	agent := client.Get("https://example.com/")
	status, res, errors := agent.String()
	assert.Nil(t, errors)
	assert.Equal(t, 200, status)
	assert.Contains(t, res, "Example Domain")

	fiber.ReleaseClient(client)
}
