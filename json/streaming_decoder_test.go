package json

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func StreamingDecoder() {
	reader, err := os.Open("sample.json")
	if err != nil {
		panic(err)
	}

	var product map[string]any
	decoder := json.NewDecoder(reader)
	err = decoder.Decode(&product)
	if err != nil {
		panic(err)
	}

	fmt.Println(product)
}

func TestStreamingDecoder(t *testing.T) {
	StreamingDecoder()
}
