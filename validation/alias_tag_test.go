package validation

import (
	"os"
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestAliasTag(t *testing.T) {
	validate := validator.New()
	validate.RegisterAlias("varchar", "required,max=255")
	type User struct {
		Id        string `validate:"varchar"`
		Name      string `validate:"varchar"`
		Addresses string `validate:"varchar"`
	}

	user := &User{
		Id:        "2",
		Name:      "Raven Christian",
		Addresses: "Sukabumi",
	}

	err := validate.Struct(user)

	if err != nil {
		validationErrors := err.(validator.ValidationErrors)

		for _, fieldError := range validationErrors {
			os.Stdout.WriteString("Error " + fieldError.Field() + " on tag " + fieldError.Tag() + " with error \n" + fieldError.Error())
		}
	}
}
