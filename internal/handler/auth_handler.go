package handler

import (
	"net/http"

	"resepku/internal/model"
	"resepku/internal/response"
	"resepku/internal/service"
)

// HandlerAutentikasi menangani permintaan HTTP untuk registrasi dan login pengguna.
type HandlerAutentikasi struct {
	layananAuth service.LayananAutentikasi
}

// BaruHandlerAutentikasi membuat HandlerAutentikasi dengan LayananAutentikasi yang diberikan.
func BaruHandlerAutentikasi(layananAuth service.LayananAutentikasi) *HandlerAutentikasi {
	return &HandlerAutentikasi{layananAuth: layananAuth}
}

// Daftar menangani POST /api/v1/auth/register.
func (h *HandlerAutentikasi) Daftar(w http.ResponseWriter, r *http.Request) {
	var req model.PermintaanDaftar
	if !bacaJSON(w, r, &req) {
		return
	}

	pengguna, err := h.layananAuth.Daftar(r.Context(), req)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusCreated, "registrasi berhasil", pengguna)
}

// Masuk menangani POST /api/v1/auth/login.
func (h *HandlerAutentikasi) Masuk(w http.ResponseWriter, r *http.Request) {
	var req model.PermintaanMasuk
	if !bacaJSON(w, r, &req) {
		return
	}

	hasil, err := h.layananAuth.Masuk(r.Context(), req)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "login berhasil", hasil)
}
