package validation

import (
	"os"
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestValidationError(t *testing.T) {
	type User struct {
		Username string `validate:"required,email"`
		Password string `validate:"required,min=5"`
	}

	validate := validator.New()

	user := User{
		Username: "ea@gmm",
		Password: "akupunyapisang",
	}

	var err error = validate.Struct(user)
	if err != nil {
		validationErrors := err.(validator.ValidationErrors)
		for _, fieldError := range validationErrors {
			os.Stdout.WriteString("Error " + fieldError.Field() + " on tag " + fieldError.Tag() + " with error \n" + fieldError.Error())
		}
	}
}
