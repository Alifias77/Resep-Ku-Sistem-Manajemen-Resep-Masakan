package handler

import (
	"net/http"

	"resepku/internal/model"
	"resepku/internal/response"
	"resepku/internal/service"
)

// HandlerBahan menangani permintaan HTTP CRUD untuk bahan makanan dalam resep.
type HandlerBahan struct {
	layananBahan service.LayananBahan
}

// BaruHandlerBahan membuat HandlerBahan dengan LayananBahan yang diberikan.
func BaruHandlerBahan(layananBahan service.LayananBahan) *HandlerBahan {
	return &HandlerBahan{layananBahan: layananBahan}
}

// AmbilBerdasarkanResep menangani GET /api/v1/recipes/{id}/ingredients.
func (h *HandlerBahan) AmbilBerdasarkanResep(w http.ResponseWriter, r *http.Request) {
	idResep, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	daftarBahan, err := h.layananBahan.AmbilBerdasarkanIDResep(r.Context(), idResep)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "daftar bahan berhasil diambil", daftarBahan)
}

// Buat menangani POST /api/v1/recipes/{id}/ingredients.
func (h *HandlerBahan) Buat(w http.ResponseWriter, r *http.Request) {
	idPengguna, ok := ambilIDPengguna(w, r)
	if !ok {
		return
	}

	idResep, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	var req model.PermintaanBuatBahan
	if !bacaJSON(w, r, &req) {
		return
	}

	bahan, err := h.layananBahan.Buat(r.Context(), idResep, idPengguna, req)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusCreated, "bahan berhasil ditambahkan", bahan)
}

// Perbarui menangani PUT /api/v1/ingredients/{id}.
func (h *HandlerBahan) Perbarui(w http.ResponseWriter, r *http.Request) {
	idPengguna, ok := ambilIDPengguna(w, r)
	if !ok {
		return
	}

	id, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	var req model.PermintaanPerbaruiBahan
	if !bacaJSON(w, r, &req) {
		return
	}

	bahan, err := h.layananBahan.Perbarui(r.Context(), id, idPengguna, req)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "bahan berhasil diperbarui", bahan)
}

// Hapus menangani DELETE /api/v1/ingredients/{id}.
func (h *HandlerBahan) Hapus(w http.ResponseWriter, r *http.Request) {
	idPengguna, ok := ambilIDPengguna(w, r)
	if !ok {
		return
	}

	id, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	if err := h.layananBahan.Hapus(r.Context(), id, idPengguna); err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "bahan berhasil dihapus", nil)
}
