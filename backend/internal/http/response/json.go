// Package response writes the API's JSON envelope.
package response

import (
	"encoding/json"
	"net/http"
)

// ErrorBody is the client-facing error. It never includes internals.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Envelope is the response shape for every JSON endpoint.
type Envelope struct {
	Data  any        `json:"data"`
	Error *ErrorBody `json:"error"`
}

// JSON writes a successful envelope. data may be nil.
func JSON(w http.ResponseWriter, status int, data any) {
	write(w, status, Envelope{Data: data, Error: nil})
}

// Error writes a failed envelope with no data payload.
func Error(w http.ResponseWriter, status int, code, message string) {
	write(w, status, Envelope{
		Data: nil,
		Error: &ErrorBody{
			Code:    code,
			Message: message,
		},
	})
}

func write(w http.ResponseWriter, status int, body Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(true)
	_ = encoder.Encode(body)
}
