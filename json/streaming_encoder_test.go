package json

import (
	"encoding/json"
	"os"
	"testing"
)

func StreamingEncoder() {
	customer := &Customer{
		FirstName: "Raven",
		LastName:  "Christian",
		Age:       20,
		Married:   false,
	}

	writer, err := os.Create("customer.json")
	if err != nil {
		panic(err)
	}

	encoder := json.NewEncoder(writer)
	err = encoder.Encode(customer)
	if err != nil {
		panic(err)
	}
}

func TestStreamingEncoder(t *testing.T) {
	StreamingEncoder()
}
