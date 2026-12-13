package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"resepku/internal/response"
	"resepku/internal/service"
)

const maxJSONBodyBytes int64 = 1 << 20 // 1 MiB

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.Body == nil {
		response.Error(w, http.StatusBadRequest, "request body is required")
		return false
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	dec := json.NewDecoder(r.Body)

	if err := dec.Decode(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		switch {
		case errors.As(err, &maxBytesErr):
			response.Error(w, http.StatusRequestEntityTooLarge, "request body too large")
		case errors.Is(err, io.EOF):
			response.Error(w, http.StatusBadRequest, "request body is required")
		default:
			response.Error(w, http.StatusBadRequest, "invalid JSON payload")
		}
		return false
	}

	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		response.Error(w, http.StatusBadRequest, "request body must contain a single JSON object")
		return false
	}

	return true
}

func handleServiceError(w http.ResponseWriter, err error) {
	var appErr *service.AppError
	if errors.As(err, &appErr) {
		if appErr.StatusCode >= http.StatusInternalServerError {
			response.InternalError(w, appErr)
			return
		}
		response.Error(w, appErr.StatusCode, appErr.Message, appErr.Errors...)
		return
	}

	response.InternalError(w, err)
}
