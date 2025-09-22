package main

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New(fiber.Config{
		IdleTimeout:  time.Second * 5,
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 5,
		Prefork:      true, // agar 1 port yang sama dan cpu bisa melayani banyak proses (memanfaatkan multicore cpu)
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			return ctx.Status(fiber.StatusInternalServerError).SendString("Error: " + err.Error())
		},
	})

	// app.Use("/api", func(ctx *fiber.Ctx) error) // berarti jalan di /api

	app.Use(func(ctx *fiber.Ctx) error { // berarti jalan di semua path
		// middleware
		fmt.Println("before")
		err := ctx.Next()
		fmt.Println("after")
		return err
	})

	if fiber.IsChild() {
		fmt.Println("I'm child process")
	} else {
		fmt.Println("I'm parent process")
	}

	app.Get("/", func(ctx *fiber.Ctx) error {
		return ctx.SendString("Hello World!")
	})

	err := app.Listen("localhost:3000")

	if err != nil {
		panic(err)
	}

}
