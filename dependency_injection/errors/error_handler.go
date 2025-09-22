package errors

import (
	"dependency_injection/helper"
	"dependency_injection/web"
	"net/http"

	"github.com/go-playground/validator/v10"
)

func ErrorHandler(w http.ResponseWriter, r *http.Request, err any) {
	if notFoundError(w, err) {
		return
	}

	if validationError(w, err) {
		return
	}

	// internalServerError(w, r, err)
}

func validationError(w http.ResponseWriter, err any) bool {
	validationErrors, ok := err.(validator.ValidationErrors)
	if ok {
		w.WriteHeader(http.StatusBadRequest)

		webResponse := web.WebResponse{
			Code:   http.StatusBadRequest,
			Status: "Bad Request",
			Data:   validationErrors.Error(),
		}

		helper.EncodeWrite(w, webResponse)
		return true
	}
	return false
}

func notFoundError(w http.ResponseWriter, err any) bool {
	exception, ok := err.(NotFoundError)
	if ok {
		w.WriteHeader(http.StatusNotFound)

		webResponse := web.WebResponse{
			Code:   http.StatusNotFound,
			Status: "Not Found",
			Data:   exception.Error,
		}

		helper.EncodeWrite(w, webResponse)
		return true
	}
	return false
}

func internalServerError(w http.ResponseWriter, err any) {
	w.WriteHeader(http.StatusInternalServerError)

	webResponse := web.WebResponse{
		Code:   http.StatusInternalServerError,
		Status: "Internal Server Error",
		Data:   err,
	}

	helper.EncodeWrite(w, webResponse)
}
