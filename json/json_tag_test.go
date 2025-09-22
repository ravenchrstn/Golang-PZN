package json

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"
)

type Product struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	ImageURL string `json:"image_url"`
}

func JSONTagEncode(Id, Name, ImageURL string, Price int64) {
	product := Product{
		Id:       Id,
		Name:     Name,
		Price:    Price,
		ImageURL: ImageURL,
	}

	bytes, err := json.Marshal(product)
	if err != nil {
		panic(err)
	}

	io.WriteString(os.Stdout, string(bytes)+"\n")
}

func JSONTagDecode() {
	productJson := `{"id":"2", "name":"macbook", "price":200, "image_url":"google.com"}`
	product := &Product{}

	err := json.Unmarshal([]byte(productJson), product)
	if err != nil {
		panic(err)
	}

	fmt.Println(*product)
}

func TestJSONTag(t *testing.T) {
	// JSONTagEncode("1", "Nutrisari", "google.com", 1000)
	// JSONTagEncode("2", "Sariroti", "google.com", 5000)
	// JSONTagEncode("3", "Indomie", "google.com", 3000)
	// JSONTagEncode("4", "Larutan", "google.com", 8000)

	JSONTagDecode()
}
