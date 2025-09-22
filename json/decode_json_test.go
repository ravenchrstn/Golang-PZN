package json

import (
	"encoding/json"
	"fmt"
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

func logDecodeJson(data []byte) {
	customer := &Customer{}
	err := json.Unmarshal(data, customer)
	if err != nil {
		panic(err)
	}

	// os.Stdout.Write(customer)
	fmt.Println(*customer)
}

func decodeJsonArray() {
	addressesJSON := `[{"Street": "Jalan Belum Ada", "Country": "Indonesia", "PostalCode": "30122"}, {"Street": "Jalan Belum Dibuat", "Country": "Indonesia", "PostalCode": "9999"}]`

	addresses := &[]Address{}
	err := json.Unmarshal([]byte(addressesJSON), addresses)
	if err != nil {
		panic(err)
	}

	fmt.Println(*addresses)
}

func TestDecodeJSON(t *testing.T) {
	json1 := logJsonObject("Eko", "Kurniawan", "Cahyadi")
	json2 := logJsonObject("Raven", "Christian", "Gaming")

	logDecodeJson(json1)
	logDecodeJson(json2)
}

func TestDecodeJSONArray(t *testing.T) {
	decodeJsonArray()
}
