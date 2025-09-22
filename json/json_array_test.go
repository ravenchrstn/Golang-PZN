package json

import (
	"encoding/json"
	"os"
	"testing"
)

// type Customer struct {
// 	FirstName  string
// 	LastName   string
// 	MiddleName string
// 	Age        int  // default 0
// 	Married    bool // default false
// 	Hobbies    []string
// 	Addresses  []Address
// }

type Address struct {
	Street     string
	Country    string
	PostalCode string
}

func PrintObject(FirstName, MiddleName, LastName string, Hobbies []string) {
	customer := &Customer{
		FirstName:  FirstName,
		MiddleName: MiddleName,
		LastName:   LastName,
		Hobbies:    Hobbies,
	}
	bytes, err := json.Marshal(customer)
	if err != nil {
		panic(err)
	}

	os.Stdout.Write(bytes)
	os.Stdout.WriteString("\n")
}

func PrintComplexObject(FirstName, MiddleName, LastName string, Addresses []Address) {
	customer := &Customer{
		FirstName:  FirstName,
		MiddleName: MiddleName,
		LastName:   LastName,
		Addresses:  Addresses,
	}

	bytes, err := json.Marshal(customer)
	if err != nil {
		panic(err)
	}

	os.Stdout.Write(bytes)
	os.Stdout.WriteString("\n")
}

func TestJSONArray(t *testing.T) {
	addresses := []Address{
		{
			Street:     "Kemayoran",
			Country:    "Indonesia",
			PostalCode: "30124",
		},
		{
			Street:     "Kebon Jeruk",
			Country:    "Indonesia",
			PostalCode: "30129",
		},
	}
	PrintComplexObject("Eko", "Kurniawan", "Cahyadi", addresses)
	PrintComplexObject("Raven", "Christian", "Gaming", addresses)
}
