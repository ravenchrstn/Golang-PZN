package validation

import (
	"os"
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestOrRules(t *testing.T) {
	validate := validator.New()

	type User struct {
		Id        string `validate:"numeric"`
		Name      string `validate:"email|numeric"`
		Addresses string `validate:"alpha"`
	}

	user := &User{
		Id:        "",
		Name:      "12",
		Addresses: "asdasd",
	}

	err := validate.Struct(user)

	if err != nil {
		validationErrors := err.(validator.ValidationErrors)

		for _, fieldError := range validationErrors {
			os.Stdout.WriteString("Error " + fieldError.Field() + " on tag " + fieldError.Tag() + " with error \n")
		}
	}
}
