package web

type CategoryCreate struct {
	Name string `validate:"required,max=255" json:"name"`
}

type CategoryUpdate struct {
	Id   int    `validate:"required" json:"id"`
	Name string `validate:"required,max=255" json:"name"`
}
