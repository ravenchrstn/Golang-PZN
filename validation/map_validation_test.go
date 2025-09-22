package validation

import (
	"os"
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestMapValidation(t *testing.T) {
	type Address struct {
		Country string `validate:"required,alpha"`
		City    string `validate:"required,number"`
	}

	type School struct {
		Name string `validate:"required"`
	}

	type User struct {
		Id        string            `validate:"required"`
		Name      string            `validate:"required"`
		Addresses []Address         `validate:"required,dive"`
		Hobbies   []string          `validate:"dive,required,min=1"`
		Schools   map[string]School `validate:"dive,keys,required,min=2,endkeys"`
	}

	user := &User{
		Id:   "2",
		Name: "Raven Christian",
		Addresses: []Address{
			{
				Country: "Indonesia",
				City:    "123",
			},
			{
				Country: "Malaysia",
				City:    "123",
			},
		},
		Hobbies: []string{"Drawing", "Singing"},
		Schools: map[string]School{
			"Igs": {
				Name: "Ignatius Global School",
			},
			"Xaverius": {
				Name: "Xaverius SMA 6",
			},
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

func TestBasicMapValidation(t *testing.T) {
	type Address struct {
		Country string `validate:"required,alpha"`
		City    string `validate:"required,number"`
	}

	type User struct {
		Id        string         `validate:"required"`
		Name      string         `validate:"required"`
		Addresses []Address      `validate:"required,dive"`
		Hobbies   []string       `validate:"dive,required,min=1"`
		Wallets   map[string]int `validate:"dive,keys,required,min=2,endkeys,gt=0,lt=10"`
	}

	user := &User{
		Id:   "2",
		Name: "Raven Christian",
		Addresses: []Address{
			{
				Country: "Indonesia",
				City:    "123",
			},
			{
				Country: "Malaysia",
				City:    "123",
			},
		},
		Hobbies: []string{"Drawing", "Singing"},
		Wallets: map[string]int{
			"Igs":      15,
			"Xaverius": 4,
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
