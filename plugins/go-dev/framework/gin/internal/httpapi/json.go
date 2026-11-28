package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

func readTitle(w http.ResponseWriter, r *http.Request) (string, int, error) {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		return "", 415, errors.New("expected application/json")
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	var v struct {
		Title string `json:"title"`
	}
	if err = d.Decode(&v); err != nil {
		return "", badStatus(err), err
	}
	if err = d.Decode(new(any)); err != io.EOF {
		if err == nil {
			err = errors.New("multiple JSON values")
		}
		return "", badStatus(err), err
	}
	return v.Title, 0, nil
}
func badStatus(err error) int {
	var max *http.MaxBytesError
	if errors.As(err, &max) {
		return 413
	}
	return 400
}
