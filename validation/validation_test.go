package validation

import (
	"os"
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestValidator(t *testing.T) {
	validate := validator.New()
	if validate == nil {
		t.Error("Validate is nil")
	}

}

func TestValidatorRequired(t *testing.T) {
	validate := validator.New()
	if validate == nil {
		t.Error("Validate is nil")
	}

	user := "a"
	err := validate.Var(user, "required")
	if err != nil {
		os.Stdout.WriteString(err.Error() + "\n")
	}
}

func TestValidatorTwoVariables(t *testing.T) {
	validate := validator.New()
	if validate == nil {
		t.Error("Validate is nil")
	}

	password := "ea"
	confirmPassword := "e"
	err := validate.VarWithValue(password, confirmPassword, "eqfield")
	if err != nil {
		os.Stdout.WriteString(err.Error() + "\n")
	}
}

func TestValidatorMultipleTags(t *testing.T) {
	validate := validator.New()
	if validate == nil {
		t.Error("Validate is nil")
	}

	password := "ea123"
	confirmPassword := "ea123"
	err := validate.VarWithValue(password, confirmPassword, "eqfield,required,alpha")
	if err != nil {
		os.Stdout.WriteString(err.Error() + "\n")
	}
}

func TestValidatorTagParameter(t *testing.T) {
	validate := validator.New()
	user := 1

	err := validate.Var(user, "required,numeric,min=5,max=10")
	if err != nil {
		os.Stdout.WriteString(err.Error())
	}
}

func TestBasicCollection(t *testing.T) {
	type Address struct {
		Country string   `validate:"required,alpha"`
		City    []string `validate:"dive,required,alpha"` // masalahnya array tidak dicek keseluruhan [jika nil atau lengthnya > 0]
	}

	addresses := Address{
		Country: "Indonesia",
		City:    []string{"ea"},
	}

	validate := validator.New()
	err := validate.Struct(addresses)
	if err != nil {
		validationErrors := err.(validator.ValidationErrors)

		for _, fieldError := range validationErrors {
			os.Stdout.WriteString("Error " + fieldError.Field() + " on tag " + fieldError.Tag() + " with error \n" + fieldError.Error())
		}
	}

}

func TestCollectionValidator(t *testing.T) {
	type Address struct {
		Country string   `validate:"required,alpha"`
		City    []string `validate:"dive,required,alpha"`
	}

	addresses := []Address{
		{
			Country: "Indonesia",
			City:    []string{"ea"},
		},
		{
			Country: "Indonesia",
			City:    []string{"ea"},
		},
	}

	validate := validator.New()
	err := validate.Var(addresses, "required,dive")
	if err != nil {
		validationErrors := err.(validator.ValidationErrors)

		for _, fieldError := range validationErrors {
			os.Stdout.WriteString("Error " + fieldError.Field() + " on tag " + fieldError.Tag() + " with error \n" + fieldError.Error())
		}
	}

}
