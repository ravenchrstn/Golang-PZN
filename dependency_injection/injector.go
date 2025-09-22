//go:build wireinject
// +build wireinject

package main

import (
	"dependency_injection/app"
	"dependency_injection/controller"
	"dependency_injection/middleware"
	"dependency_injection/repositories"
	"dependency_injection/services"
	"net/http"

	"github.com/google/wire"
	"github.com/julienschmidt/httprouter"

	"github.com/go-playground/validator/v10"
)

var categoryRepositorySet = wire.NewSet(repositories.NewCategoryRepository)

var categoryServiceSet = wire.NewSet(services.NewCategoryService)

var categoryControllerSet = wire.NewSet(controller.NewCategoryController)

var routerSet = wire.NewSet(app.NewRouter, wire.Bind(new(http.Handler), new(*httprouter.Router)))

var categorySet = wire.NewSet(categoryRepositorySet, categoryControllerSet, categoryServiceSet)

func NewValidator() *validator.Validate {
	return validator.New()
}

func InitializeServer() *http.Server {
	wire.Build(app.NewDB, NewValidator, categorySet, routerSet, middleware.NewAuthMiddleware, app.NewServer)
	return nil
}
