package json

import (
	"encoding/json"
	"io"
	"os"
	"testing"
)

func logEncodeJson(data any) {
	bytes, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}

	io.WriteString(os.Stdout, string(bytes)+"\n")
}

func TestMarshal(t *testing.T) {
	logEncodeJson("Eko")
	logEncodeJson(1)
	logEncodeJson(true)
	logEncodeJson([]string{"Raven", "Anya", "Void"})
}
