package testing

import (
	"database/sql"
	"dependency_injection/app"
	"dependency_injection/controller"
	"dependency_injection/helper"
	"dependency_injection/middleware"
	"dependency_injection/repositories"
	"dependency_injection/services"
	"dependency_injection/web"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	_ "github.com/go-sql-driver/mysql"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
)

func NewTestingDB() *sql.DB {
	db, err := sql.Open("mysql", "root:@tcp(localhost:3306)/golang_test_todolist?parseTime=true")
	helper.PanicError(err)
	return db
}

func setupRouter() http.Handler {
	db := NewTestingDB()
	validate := validator.New()

	controller := controller.NewCategoryController(services.NewCategoryService(repositories.NewCategoryRepository(), db, validate))

	router := app.NewRouter(controller)

	return middleware.NewAuthMiddleware(router)
}

func TestCreateCategorySuccess(t *testing.T) {
	router := setupRouter()

	requestBody := strings.NewReader(`{"name" : "Gadget"}`)
	request := httptest.NewRequest(http.MethodPost, "http://localhost:3000/categories", requestBody)
	request.Header.Add("Content-Type", "application-json")
	request.Header.Add("CategoryApiKey", "RAHASIA")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	res := recorder.Result()
	decoder := json.NewDecoder(res.Body)

	webResponse := web.WebResponse{}
	err := decoder.Decode(&webResponse)
	helper.PanicError(err)

	assert.Equal(t, 200, res.StatusCode)
	assert.Equal(t, 200, webResponse.Code)
	assert.Equal(t, "OK", webResponse.Status)
	assert.Equal(t, "Gadget", webResponse.Data.(map[string]any)["name"])

}

func TestCreateCategoryFailed(t *testing.T) {
	router := setupRouter()

	requestBody := strings.NewReader(`{"name" : ""}`)

	request := httptest.NewRequest(http.MethodPost, "http://localhost:3000/categories", requestBody)
	request.Header.Add("Content-Type", "application-json")
	request.Header.Add("CategoryApiKey", "RAHASIA")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	res := recorder.Result()
	decoder := json.NewDecoder(res.Body)

	webResponse := web.WebResponse{}
	err := decoder.Decode(&webResponse)
	helper.PanicError(err)

	assert.Equal(t, 400, res.StatusCode)
	assert.Equal(t, 400, webResponse.Code)
	assert.Equal(t, "Bad Request", webResponse.Status)
}

func TestGetCategoriesSuccess(t *testing.T) {
	router := setupRouter()

	request := httptest.NewRequest(http.MethodGet, "http://localhost:3000/categories", nil)
	request.Header.Add("Content-Type", "application-json")
	request.Header.Add("CategoryApiKey", "RAHASIA")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	res := recorder.Result()

	decoder := json.NewDecoder(res.Body)

	webResponse := web.WebResponse{}
	err := decoder.Decode(&webResponse)
	helper.PanicError(err)

	// harusnya buat slices untuk menampung data ehe

	assert.Equal(t, 200, res.StatusCode)
	assert.Equal(t, 200, webResponse.Code)
	assert.Equal(t, "OK", webResponse.Status)
	assert.Equal(t, "konco", webResponse.Data.([]any)[0].(map[string]any)["name"])
	assert.Equal(t, 1, int(webResponse.Data.([]any)[0].(map[string]any)["id"].(float64)))
}

func TestGetCategorySuccess(t *testing.T) {
	router := setupRouter()

	request := httptest.NewRequest(http.MethodGet, "http://localhost:3000/categories/1", nil)
	request.Header.Add("Content-Type", "application-json")
	request.Header.Add("CategoryApiKey", "RAHASIA")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	res := recorder.Result()
	decoder := json.NewDecoder(res.Body)

	webResponse := web.WebResponse{}
	err := decoder.Decode(&webResponse)
	helper.PanicError(err)

	assert.Equal(t, 200, res.StatusCode)
	assert.Equal(t, 200, webResponse.Code)
	assert.Equal(t, "OK", webResponse.Status)
	assert.Equal(t, "konco", webResponse.Data.(map[string]any)["name"])
}

func TestGetCategoryFailed(t *testing.T) {
	router := setupRouter()

	request := httptest.NewRequest(http.MethodGet, "http://localhost:3000/categories/100", nil)
	request.Header.Add("Content-Type", "application-json")
	request.Header.Add("CategoryApiKey", "RAHASIA")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	res := recorder.Result()
	decoder := json.NewDecoder(res.Body)

	webResponse := web.WebResponse{}
	err := decoder.Decode(&webResponse)
	helper.PanicError(err)

	assert.Equal(t, 404, res.StatusCode)
	assert.Equal(t, 404, webResponse.Code)
	assert.Equal(t, "Not Found", webResponse.Status)
	assert.Equal(t, "category is not found", webResponse.Data)
}

func TestUpdateCategorySuccess(t *testing.T) {
	router := setupRouter()

	// harusnya dimasukkan dulu datanya ke db (melalui repo), baru diubah

	requestBody := strings.NewReader(`{"name" : "ravenlock"}`)
	request := httptest.NewRequest(http.MethodPut, "http://localhost:3000/categories/2", requestBody)
	request.Header.Add("Content-Type", "application-json")
	request.Header.Add("CategoryApiKey", "RAHASIA")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	res := recorder.Result()
	decoder := json.NewDecoder(res.Body)

	webResponse := web.WebResponse{}
	err := decoder.Decode(&webResponse)
	helper.PanicError(err)

	assert.Equal(t, 200, res.StatusCode)
	assert.Equal(t, 200, webResponse.Code)
	assert.Equal(t, "OK", webResponse.Status)
	assert.Equal(t, "ravenlock", webResponse.Data.(map[string]any)["name"])
}

func TestUpdateCategoryFailed(t *testing.T) {
	router := setupRouter()

	requestBody := strings.NewReader(`{"name" : ""}`)
	request := httptest.NewRequest(http.MethodPut, "http://localhost:3000/categories/2", requestBody)
	request.Header.Add("Content-Type", "application-json")
	request.Header.Add("CategoryApiKey", "RAHASIA")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	res := recorder.Result()
	decoder := json.NewDecoder(res.Body)

	webResponse := web.WebResponse{}
	err := decoder.Decode(&webResponse)
	helper.PanicError(err)

	assert.Equal(t, 400, res.StatusCode)
	assert.Equal(t, 400, webResponse.Code)
	assert.Equal(t, "Bad Request", webResponse.Status)
}

func TestDeleteCategorySuccess(t *testing.T) {
	router := setupRouter()

	request := httptest.NewRequest(http.MethodDelete, "http://localhost:3000/categories/2", nil)
	request.Header.Add("Content-Type", "application-json")
	request.Header.Add("CategoryApiKey", "RAHASIA")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	res := recorder.Result()
	decoder := json.NewDecoder(res.Body)

	webResponse := web.WebResponse{}
	err := decoder.Decode(&webResponse)
	helper.PanicError(err)

	assert.Equal(t, 200, res.StatusCode)
	assert.Equal(t, 200, webResponse.Code)
	assert.Equal(t, "OK", webResponse.Status)
}

func TestDeleteCategoryFailed(t *testing.T) {
	router := setupRouter()

	request := httptest.NewRequest(http.MethodDelete, "http://localhost:3000/categories/100", nil)
	request.Header.Add("Content-Type", "application-json")
	request.Header.Add("CategoryApiKey", "RAHASIA")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	res := recorder.Result()
	decoder := json.NewDecoder(res.Body)

	webResponse := web.WebResponse{}
	err := decoder.Decode(&webResponse)
	helper.PanicError(err)

	assert.Equal(t, 404, res.StatusCode)
	assert.Equal(t, 404, webResponse.Code)
	assert.Equal(t, "Not Found", webResponse.Status)
}

func TestUnauthorized(t *testing.T) {
	router := setupRouter()

	request := httptest.NewRequest(http.MethodGet, "http://localhost:3000/categories", nil)
	request.Header.Add("Content-Type", "application-json")
	// request.Header.Add("CategoryApiKey", "RAHASIA")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	res := recorder.Result()
	decoder := json.NewDecoder(res.Body)

	webResponse := web.WebResponse{}
	err := decoder.Decode(&webResponse)
	helper.PanicError(err)

	assert.Equal(t, 401, res.StatusCode)
	assert.Equal(t, 401, webResponse.Code)
	assert.Equal(t, "Unauthorized", webResponse.Status)
}
