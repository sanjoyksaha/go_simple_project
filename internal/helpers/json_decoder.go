package helpers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func ParseJson(w http.ResponseWriter, r *http.Request, v interface{}) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	//fmt.Println("Parsing JSON", r.Body)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	//return decoder.Decode(v)
	if err := decoder.Decode(v); err != nil {
		fmt.Println("err", err)
		return err
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return errors.New("request must contain only one JSON value")
		}
		fmt.Println("err", err)
		return err
	}

	return nil
}
