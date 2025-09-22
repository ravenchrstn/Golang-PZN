package controller

import (
	"net/http"
	"restful_api/helper"
	"restful_api/services"
	"restful_api/web"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

type CategoryControllerImpl struct {
	CategoryService services.CategoryService
}

func NewCategoryController(service services.CategoryService) CategoryController {
	return &CategoryControllerImpl{
		CategoryService: service,
	}
}

func (controller *CategoryControllerImpl) Create(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	request := web.CategoryCreate{}
	helper.Decode(r, &request)

	categoryResponse := controller.CategoryService.Create(r.Context(), request)

	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   categoryResponse,
	}

	helper.EncodeWrite(w, webResponse)
}

func (controller *CategoryControllerImpl) Update(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	categoryId, err := strconv.Atoi(params.ByName("categoryId"))
	helper.PanicError(err)

	request := web.CategoryUpdate{
		Id: categoryId,
	}
	helper.Decode(r, &request)

	categoryResponse := controller.CategoryService.Update(r.Context(), request)

	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   categoryResponse,
	}

	helper.EncodeWrite(w, webResponse)
}

func (controller *CategoryControllerImpl) Delete(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	categoryId, err := strconv.Atoi(params.ByName("categoryId"))
	helper.PanicError(err)

	controller.CategoryService.Delete(r.Context(), categoryId)

	webResponse := web.NoDataWebResponse{
		Code:   200,
		Status: "OK",
	}

	helper.EncodeWrite(w, webResponse)
}

func (controller *CategoryControllerImpl) FindById(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	categoryId, err := strconv.Atoi(params.ByName("categoryId"))
	helper.PanicError(err)

	categoryResponse := controller.CategoryService.FindById(r.Context(), categoryId)

	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   categoryResponse,
	}

	helper.EncodeWrite(w, webResponse)
}

func (controller *CategoryControllerImpl) FindAll(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	categoryResponses := controller.CategoryService.FindAll(r.Context())

	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   categoryResponses,
	}

	helper.EncodeWrite(w, webResponse)
}
