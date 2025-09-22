package app

import (
	"dependency_injection/controller"
	"dependency_injection/errors"

	"github.com/julienschmidt/httprouter"
)

func NewRouter(controller controller.CategoryController) *httprouter.Router {
	router := httprouter.New()
	router.GET("/categories", controller.FindAll)
	router.GET("/categories/:categoryId", controller.FindById)
	router.POST("/categories", controller.Create)
	router.PUT("/categories/:categoryId", controller.Update)
	router.DELETE("/categories/:categoryId", controller.Delete)
	router.PanicHandler = errors.ErrorHandler

	return router
}
