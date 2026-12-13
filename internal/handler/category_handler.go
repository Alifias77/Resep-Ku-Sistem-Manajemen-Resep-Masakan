package handler

import (
	"net/http"

	"resepku/internal/model"
	"resepku/internal/response"
	"resepku/internal/service"
)

// HandlerKategori menangani permintaan HTTP CRUD untuk kategori resep.
type HandlerKategori struct {
	layananKategori service.LayananKategori
}

// BaruHandlerKategori membuat HandlerKategori dengan LayananKategori yang diberikan.
func BaruHandlerKategori(layananKategori service.LayananKategori) *HandlerKategori {
	return &HandlerKategori{layananKategori: layananKategori}
}

// AmbilSemua menangani GET /api/v1/categories.
func (h *HandlerKategori) AmbilSemua(w http.ResponseWriter, r *http.Request) {
	daftarKategori, err := h.layananKategori.AmbilSemua(r.Context())
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "daftar kategori berhasil diambil", daftarKategori)
}

// AmbilBerdasarkanID menangani GET /api/v1/categories/{id}.
func (h *HandlerKategori) AmbilBerdasarkanID(w http.ResponseWriter, r *http.Request) {
	id, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	kategori, err := h.layananKategori.AmbilBerdasarkanID(r.Context(), id)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "detail kategori berhasil diambil", kategori)
}

// Buat menangani POST /api/v1/categories.
func (h *HandlerKategori) Buat(w http.ResponseWriter, r *http.Request) {
	var req model.PermintaanBuatKategori
	if !bacaJSON(w, r, &req) {
		return
	}

	kategori, err := h.layananKategori.Buat(r.Context(), req)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusCreated, "kategori berhasil dibuat", kategori)
}

// Perbarui menangani PUT /api/v1/categories/{id}.
func (h *HandlerKategori) Perbarui(w http.ResponseWriter, r *http.Request) {
	id, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	var req model.PermintaanPerbaruiKategori
	if !bacaJSON(w, r, &req) {
		return
	}

	kategori, err := h.layananKategori.Perbarui(r.Context(), id, req)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "kategori berhasil diperbarui", kategori)
}

// Hapus menangani DELETE /api/v1/categories/{id}.
func (h *HandlerKategori) Hapus(w http.ResponseWriter, r *http.Request) {
	id, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	if err := h.layananKategori.Hapus(r.Context(), id); err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "kategori berhasil dihapus", nil)
}
