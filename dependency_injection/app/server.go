package app

import (
	"dependency_injection/middleware"
	"net/http"
)

func NewServer(middleware *middleware.AuthMiddleware) *http.Server {
	return &http.Server{
		Addr:    "localhost:3000",
		Handler: middleware,
	}
}
