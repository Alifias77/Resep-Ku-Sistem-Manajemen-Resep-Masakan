package handler

import (
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"resepku/internal/model"
	"resepku/internal/response"
	"resepku/internal/service"
)

// HandlerResep menangani permintaan HTTP CRUD untuk resep masakan.
type HandlerResep struct {
	layananResep service.LayananResep
}

// BaruHandlerResep membuat HandlerResep dengan LayananResep yang diberikan.
func BaruHandlerResep(layananResep service.LayananResep) *HandlerResep {
	return &HandlerResep{layananResep: layananResep}
}

// AmbilSemua menangani GET /api/v1/recipes dengan filter opsional ?category_id= dan paginasi ?page=&limit=.
func (h *HandlerResep) AmbilSemua(w http.ResponseWriter, r *http.Request) {
	filter, ok := parseFilterResep(w, r)
	if !ok {
		return
	}

	hasil, err := h.layananResep.AmbilSemua(r.Context(), filter)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "daftar resep berhasil diambil", hasil)
}

// AmbilBerdasarkanID menangani GET /api/v1/recipes/{id}.
func (h *HandlerResep) AmbilBerdasarkanID(w http.ResponseWriter, r *http.Request) {
	id, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	resep, err := h.layananResep.AmbilBerdasarkanID(r.Context(), id)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "detail resep berhasil diambil", resep)
}

// Buat menangani POST /api/v1/recipes.
func (h *HandlerResep) Buat(w http.ResponseWriter, r *http.Request) {
	idPengguna, ok := ambilIDPengguna(w, r)
	if !ok {
		return
	}

	var req model.PermintaanBuatResep
	if !bacaJSON(w, r, &req) {
		return
	}

	resep, err := h.layananResep.Buat(r.Context(), idPengguna, req)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusCreated, "resep berhasil dibuat", resep)
}

// Perbarui menangani PUT /api/v1/recipes/{id}.
func (h *HandlerResep) Perbarui(w http.ResponseWriter, r *http.Request) {
	idPengguna, ok := ambilIDPengguna(w, r)
	if !ok {
		return
	}

	id, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	var req model.PermintaanPerbaruiResep
	if !bacaJSON(w, r, &req) {
		return
	}

	resep, err := h.layananResep.Perbarui(r.Context(), id, idPengguna, req)
	if err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "resep berhasil diperbarui", resep)
}

// Hapus menangani DELETE /api/v1/recipes/{id}.
func (h *HandlerResep) Hapus(w http.ResponseWriter, r *http.Request) {
	idPengguna, ok := ambilIDPengguna(w, r)
	if !ok {
		return
	}

	id, ok := ambilParameterID(w, r, "id")
	if !ok {
		return
	}

	if err := h.layananResep.Hapus(r.Context(), id, idPengguna); err != nil {
		tanganiErrorLayanan(w, err)
		return
	}

	response.Sukses(w, http.StatusOK, "resep berhasil dihapus", nil)
}

func parseFilterResep(w http.ResponseWriter, r *http.Request) (model.FilterResep, bool) {
	query := r.URL.Query()
	var filter model.FilterResep
	var daftarError []string

	if idKategori, ada := parseQueryInt64Positif(query, "category_id", &daftarError); ada {
		filter.IDKategori = &idKategori
	}
	if halaman, ada := parseQueryIntPositif(query, "page", &daftarError); ada {
		filter.Halaman = halaman
	}
	if batas, ada := parseQueryIntPositif(query, "limit", &daftarError); ada {
		filter.Batas = batas
	}

	if len(daftarError) > 0 {
		response.Gagal(w, http.StatusBadRequest, "validasi gagal", daftarError...)
		return model.FilterResep{}, false
	}

	return filter, true
}

func parseQueryInt64Positif(query url.Values, nama string, daftarError *[]string) (int64, bool) {
	mentah := strings.TrimSpace(query.Get(nama))
	if mentah == "" {
		return 0, false
	}
	nilai, err := strconv.ParseInt(mentah, 10, 64)
	if err != nil || nilai <= 0 {
		*daftarError = append(*daftarError, fmt.Sprintf("%s harus berupa bilangan bulat positif", nama))
		return 0, false
	}
	return nilai, true
}

func parseQueryIntPositif(query url.Values, nama string, daftarError *[]string) (int, bool) {
	nilai, ada := parseQueryInt64Positif(query, nama, daftarError)
	if !ada {
		return 0, false
	}
	if nilai > int64(math.MaxInt) {
		*daftarError = append(*daftarError, fmt.Sprintf("%s harus berupa bilangan bulat positif", nama))
		return 0, false
	}
	return int(nilai), true
}
