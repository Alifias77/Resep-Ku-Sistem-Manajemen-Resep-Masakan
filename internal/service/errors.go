package service

import (
	"fmt"
	"net/http"
)

// ErrorAplikasi merepresentasikan error domain atau validasi yang dipetakan ke kode status HTTP.
type ErrorAplikasi struct {
	KodeStatus  int
	Pesan       string
	DaftarError []string
	Err         error
}

// Error mengimplementasikan interface error.
func (e *ErrorAplikasi) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Pesan, e.Err)
	}
	return e.Pesan
}

// Unwrap mengembalikan error asli yang dibungkus, jika ada.
func (e *ErrorAplikasi) Unwrap() error {
	return e.Err
}

// ErrorValidasi membuat error 400 Bad Request dengan detail pesan validasi per field.
func ErrorValidasi(detail ...string) *ErrorAplikasi {
	return &ErrorAplikasi{
		KodeStatus:  http.StatusBadRequest,
		Pesan:       "validasi gagal",
		DaftarError: detail,
	}
}

// ErrorTidakTerautentikasi membuat error 401 Unauthorized.
func ErrorTidakTerautentikasi(pesan string) *ErrorAplikasi {
	return &ErrorAplikasi{
		KodeStatus: http.StatusUnauthorized,
		Pesan:      pesan,
	}
}

// ErrorDilarang membuat error 403 Forbidden.
func ErrorDilarang(pesan string) *ErrorAplikasi {
	return &ErrorAplikasi{
		KodeStatus: http.StatusForbidden,
		Pesan:      pesan,
	}
}

// ErrorTidakDitemukan membuat error 404 Not Found.
func ErrorTidakDitemukan(pesan string) *ErrorAplikasi {
	return &ErrorAplikasi{
		KodeStatus: http.StatusNotFound,
		Pesan:      pesan,
	}
}

// ErrorKonflik membuat error 409 Conflict.
func ErrorKonflik(pesan string) *ErrorAplikasi {
	return &ErrorAplikasi{
		KodeStatus: http.StatusConflict,
		Pesan:      pesan,
	}
}
