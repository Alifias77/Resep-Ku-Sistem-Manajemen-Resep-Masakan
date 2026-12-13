package handler

import (
	"net/http"

	"resepku/internal/model"
	"resepku/internal/response"
	"resepku/internal/service"
)

// HandlerLangkah menangani permintaan HTTP CRUD untuk langkah memasak dalam resep.
type HandlerLangkah struct {
	layananLangkah service.LayananLangkah
}

// BaruHandlerLangkah membuat HandlerLangkah dengan LayananLangkah yang diberikan.
func BaruHandlerLangkah(layananLangkah service.LayananLangkah) *HandlerLangkah {
	return &HandlerLangkah{layananLangkah: layananLangkah}
}

// AmbilBerdasarkanResep menangani GET /api/v1/recipes/{id}/steps.
func (h *HandlerLangkah) AmbilBerdasarkanResep(w http.ResponseWriter, r *http.Request) {
	idResep, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	daftarLangkah, err := h.layananLangkah.AmbilBerdasarkanIDResep(r.Context(), idResep)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "daftar langkah berhasil diambil", daftarLangkah)
}

// Buat menangani POST /api/v1/recipes/{id}/steps.
func (h *HandlerLangkah) Buat(w http.ResponseWriter, r *http.Request) {
	idPengguna, ok := ambilIDPengguna(w, r)
	if !ok {
		return
	}

	idResep, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	var req model.PermintaanBuatLangkah
	if !bacaJSON(w, r, &req) {
		return
	}

	langkah, err := h.layananLangkah.Buat(r.Context(), idResep, idPengguna, req)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusCreated, "langkah berhasil ditambahkan", langkah)
}

// Perbarui menangani PUT /api/v1/steps/{id}.
func (h *HandlerLangkah) Perbarui(w http.ResponseWriter, r *http.Request) {
	idPengguna, ok := ambilIDPengguna(w, r)
	if !ok {
		return
	}

	id, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	var req model.PermintaanPerbaruiLangkah
	if !bacaJSON(w, r, &req) {
		return
	}

	langkah, err := h.layananLangkah.Perbarui(r.Context(), id, idPengguna, req)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "langkah berhasil diperbarui", langkah)
}

// Hapus menangani DELETE /api/v1/steps/{id}.
func (h *HandlerLangkah) Hapus(w http.ResponseWriter, r *http.Request) {
	idPengguna, ok := ambilIDPengguna(w, r)
	if !ok {
		return
	}

	id, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	if err := h.layananLangkah.Hapus(r.Context(), id, idPengguna); err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "langkah berhasil dihapus", nil)
}
