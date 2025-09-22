package web

type CategoryResponse struct {
	Id   int    `validate:"required" json:"id"`
	Name string `validate:"required,max=255" json:"name"`
}
