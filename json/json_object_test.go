package json

import (
	"encoding/json"
	"io"
	"os"
	"testing"
)

type Customer struct {
	FirstName  string
	LastName   string
	MiddleName string
	Age        int  // default 0
	Married    bool // default false
	Hobbies    []string
	Addresses  []Address
}

func logJsonObject(FirstName, LastName, MiddleName string) []byte {
	customer := Customer{
		FirstName:  FirstName,
		LastName:   LastName,
		MiddleName: MiddleName,
	}

	bytes, err := json.Marshal(customer)
	if err != nil {
		panic(err)
	}

	io.WriteString(os.Stdout, string(bytes)+"\n")
	return bytes
}

func TestJSONObject(t *testing.T) {
	logJsonObject("Eko", "Kurniawan", "Cahyadi")
	logJsonObject("Raven", "Christian", "Gaming")
	logJsonObject("Anya", "Forger", "Void")
	logJsonObject("Yor", "Forger", "Cahyadi")
}
