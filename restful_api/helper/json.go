package helper

import (
	"encoding/json"
	"net/http"
)

func EncodeWrite(w http.ResponseWriter, webResponse any) {
	w.Header().Add("Content-Type", "application-json")
	encoder := json.NewEncoder(w)
	err := encoder.Encode(webResponse)
	PanicError(err)
}

func Decode(r *http.Request, request any) {
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(request)
	PanicError(err)
}
