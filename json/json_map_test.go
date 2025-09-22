package json

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func DecodeJsonMap() {
	jsonRequest := `{"id":12345, "name":"Apple Macbook", "price":4000}`

	var product map[string]any
	err := json.Unmarshal([]byte(jsonRequest), &product)
	if err != nil {
		panic(err)
	}

	fmt.Println(product)
}

func EncodeJsonMap() {
	product := map[string]any{
		"Nama":  "Kacamata",
		"Harga": 200000,
	}

	bytes, err := json.Marshal(product)
	if err != nil {
		panic(err)
	}

	os.Stdout.Write(bytes)
	os.Stdout.WriteString("\n")
}

func TestJsonMap(t *testing.T) {
	EncodeJsonMap()
}
