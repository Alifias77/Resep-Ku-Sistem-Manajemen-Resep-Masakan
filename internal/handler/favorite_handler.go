package handler

import (
	"net/http"

	"resepku/internal/response"
	"resepku/internal/service"
)

// HandlerFavorit menangani permintaan HTTP untuk fitur resep favorit pengguna.
type HandlerFavorit struct {
	layananFavorit service.LayananFavorit
}

// BaruHandlerFavorit membuat HandlerFavorit dengan LayananFavorit yang diberikan.
func BaruHandlerFavorit(layananFavorit service.LayananFavorit) *HandlerFavorit {
	return &HandlerFavorit{layananFavorit: layananFavorit}
}

// AmbilSemua menangani GET /api/v1/favorites.
func (h *HandlerFavorit) AmbilSemua(w http.ResponseWriter, r *http.Request) {
	idPengguna, ok := ambilIDPengguna(w, r)
	if !ok {
		return
	}

	daftarResep, err := h.layananFavorit.AmbilDaftar(r.Context(), idPengguna)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "daftar resep favorit berhasil diambil", daftarResep)
}

// Tambah menangani POST /api/v1/recipes/{id}/favorite.
func (h *HandlerFavorit) Tambah(w http.ResponseWriter, r *http.Request) {
	idPengguna, ok := ambilIDPengguna(w, r)
	if !ok {
		return
	}

	idResep, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	favorit, err := h.layananFavorit.Tambah(r.Context(), idPengguna, idResep)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusCreated, "resep berhasil ditambahkan ke favorit", favorit)
}

// Hapus menangani DELETE /api/v1/recipes/{id}/favorite.
func (h *HandlerFavorit) Hapus(w http.ResponseWriter, r *http.Request) {
	idPengguna, ok := ambilIDPengguna(w, r)
	if !ok {
		return
	}

	idResep, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	if err := h.layananFavorit.Hapus(r.Context(), idPengguna, idResep); err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "resep berhasil dihapus dari favorit", nil)
}
