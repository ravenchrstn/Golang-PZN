package validation

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/go-playground/validator"
)

func MustValidUsername(field validator.FieldLevel) bool {
	value := field.Field().String()

	if value != "" {
		if value != strings.ToUpper(value) {
			return false
		}

		if len(value) < 5 {
			return false
		}

		return true
	}

	return false
}

func TestCustomValidation(t *testing.T) {
	validate := validator.New()
	validate.RegisterValidation("validUsername", MustValidUsername)

	type User struct {
		Id        string `validate:"validUsername"`
		Name      string `validate:"validUsername"`
		Addresses string `validate:"validUsername"`
	}

	user := &User{
		Id:        "21232",
		Name:      "RAVEN CHRISTIAN",
		Addresses: "SUKABUMI",
	}

	err := validate.Struct(user)

	if err != nil {
		// fmt.Println(err)
		validationErrors := err.(validator.ValidationErrors)

		for _, fieldError := range validationErrors {
			os.Stdout.WriteString("Error " + fieldError.Field() + " on tag " + fieldError.Tag() + " with error \n")
		}
	}
}

func MustValidPin(field validator.FieldLevel) bool {
	regexNumber := regexp.MustCompile("^[0-9]+$")
	length, err := strconv.Atoi(field.Param())
	if err != nil {
		panic(err)
	}

	value := field.Field().String()
	if !regexNumber.MatchString(value) {
		return false
	}

	return len(value) == length
}

func TestCustomValidationParameter(t *testing.T) {
	validate := validator.New()
	validate.RegisterValidation("validUsername", MustValidPin)

	type User struct {
		Id        string `validate:"validUsername=5"`
		Name      string `validate:"validUsername=5"`
		Addresses string `validate:"validUsername=4"`
	}

	user := &User{
		Id:        "21232",
		Name:      "12312",
		Addresses: "1231",
	}

	err := validate.Struct(user)

	if err != nil {
		// fmt.Println(err)
		validationErrors := err.(validator.ValidationErrors)

		for _, fieldError := range validationErrors {
			os.Stdout.WriteString("Error " + fieldError.Field() + " on tag " + fieldError.Tag() + " with error \n")
		}
	}
}

func MustEqualsIgnoreCase(field validator.FieldLevel) bool {
	value, _, _, ok := field.GetStructFieldOK2()
	// fmt.Println("Field", field.StructFieldName(), ":", value.String(), ok)
	if !ok {
		panic("field not ok")
	}

	firstValue := strings.ToUpper(field.Field().String())
	secondValue := strings.ToUpper(value.String())

	return firstValue == secondValue
}

func TestCustomValidationCrossField(t *testing.T) {
	validate := validator.New()
	validate.RegisterValidation("mustequal", MustEqualsIgnoreCase)

	type User struct {
		Id      string `validate:"mustequal=Address|mustequal=Name"`
		Name    string `validate:"mustequal=Id"`
		Address string `validate:"mustequal"`
	}

	user := &User{
		Id:      "21232",
		Name:    "21232",
		Address: "1231",
	}

	err := validate.Struct(user)

	if err != nil {
		validationErrors := err.(validator.ValidationErrors)

		for _, fieldError := range validationErrors {
			os.Stdout.WriteString("Error " + fieldError.Field() + " on tag " + fieldError.Tag() + " with error \n")
		}
	}
}

type RegisterRequest struct {
	Username string `validate:"required"`
	Email    string `validate:"required,email"`
	Phone    string `validate:"required,numeric"`
	Password string `validate:"required"`
}

func StructLevelValidation(level validator.StructLevel) {
	registerRequest := level.Current().Interface().(RegisterRequest)

	if registerRequest.Username == registerRequest.Email || registerRequest.Username == registerRequest.Phone {
		//
	} else {
		level.ReportError(registerRequest.Username, "Username", "Username", "register_request", "")
	}
}

func TestStructLevelValidation(t *testing.T) {
	validate := validator.New()
	validate.RegisterStructValidation(StructLevelValidation, RegisterRequest{})

	registerRequest := &RegisterRequest{
		Username: "anyaforger",
		Email:    "anya@gmail.com",
		Phone:    "1231",
		Password: "kurangajar",
	}

	err := validate.Struct(registerRequest)

	if err != nil {
		validationErrors := err.(validator.ValidationErrors)

		for _, fieldError := range validationErrors {
			os.Stdout.WriteString("Error " + fieldError.Field() + " on tag " + fieldError.Tag() + " with error \n")
		}
	}
}
