package response

import (
	"encoding/json"
	"log"
	"net/http"
)

// PayloadSukses merepresentasikan format JSON seragam untuk respons sukses.
type PayloadSukses struct {
	Sukses bool   `json:"success"`
	Pesan  string `json:"message"`
	Data   any    `json:"data"`
}

// PayloadGagal merepresentasikan format JSON seragam untuk respons error.
type PayloadGagal struct {
	Sukses      bool     `json:"success"`
	Pesan       string   `json:"message"`
	DaftarError []string `json:"errors,omitempty"`
}

// Sukses menulis respons JSON sukses dengan kode status yang ditentukan.
func Sukses(w http.ResponseWriter, kodeStatus int, pesan string, data any) {
	tulisJSON(w, kodeStatus, PayloadSukses{
		Sukses: true,
		Pesan:  pesan,
		Data:   data,
	})
}

// Gagal menulis respons JSON error beserta daftar detail error opsional.
func Gagal(w http.ResponseWriter, kodeStatus int, pesan string, detailError ...string) {
	tulisJSON(w, kodeStatus, PayloadGagal{
		Sukses:      false,
		Pesan:       pesan,
		DaftarError: detailError,
	})
}

// ErrorInternal mencatat error di log server dan mengirim respons 500 generik tanpa membocorkan detail internal.
func ErrorInternal(w http.ResponseWriter, err error) {
	if err != nil {
		log.Printf("error internal: %v", err)
	}
	Gagal(w, http.StatusInternalServerError, "terjadi kesalahan internal pada server")
}

func tulisJSON(w http.ResponseWriter, kodeStatus int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(kodeStatus)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("gagal menulis respons json: %v", err)
	}
}
