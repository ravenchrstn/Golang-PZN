package validation

import (
	"os"
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestStructValidation(t *testing.T) {
	type User struct {
		Username string `validate:"required,email"`
		Password string `validate:"required,min=5"`
	}

	validate := validator.New()

	user := User{
		Username: "ea@gmail.com",
		Password: "akupunyapisang",
	}

	err := validate.Struct(user)
	if err != nil {
		os.Stdout.WriteString(err.Error())
	}
}

func TestCrossFieldValidation(t *testing.T) {
	validate := validator.New()

	type UserPassword struct {
		Password             string `validate:"required,alpha,eqfield=ConfirmationPassword"`
		ConfirmationPassword string `validate:"required,min=5"`
	}

	userPassword := UserPassword{
		Password:             "kupulang",
		ConfirmationPassword: "kupulan",
	}

	err := validate.Struct(userPassword)

	if err != nil {
		validationErrors := err.(validator.ValidationErrors)

		for _, fieldError := range validationErrors {
			os.Stdout.WriteString("Error " + fieldError.Field() + " on tag " + fieldError.Tag() + " with error \n" + fieldError.Error())
		}
	}
}

func TestNestedStruct(t *testing.T) {
	type Address struct {
		Country string `validate:"required,alpha"`
		City    string `validate:"required,number"`
	}
	type User struct {
		Username string  `validate:"required,email"`
		Password string  `validate:"required,min=5"`
		Address  Address `validate:"required"`
	}

	user := &User{
		Username: "AnyaForger@gmail.com",
		Password: "anya123",
		Address: Address{
			Country: "Indonesia",
			City:    "123",
		},
	}

	validate := validator.New()
	err := validate.Struct(user)

	if err != nil {
		validationErrors := err.(validator.ValidationErrors)

		for _, fieldError := range validationErrors {
			os.Stdout.WriteString("Error " + fieldError.Field() + " on tag " + fieldError.Tag() + " with error \n" + fieldError.Error())
		}
	}
}
