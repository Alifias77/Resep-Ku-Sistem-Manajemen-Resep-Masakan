package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"resepku/internal/middleware"
	"resepku/internal/response"
	"resepku/internal/service"
)

const maksUkuranBodyJSON int64 = 1 << 20 // 1 MiB

func bacaJSON(w http.ResponseWriter, r *http.Request, tujuan any) bool {
	if r.Body == nil {
		response.Gagal(w, http.StatusBadRequest, "body permintaan wajib diisi")
		return false
	}

	r.Body = http.MaxBytesReader(w, r.Body, maksUkuranBodyJSON)
	dekoder := json.NewDecoder(r.Body)

	if err := dekoder.Decode(tujuan); err != nil {
		var errUkuran *http.MaxBytesError
		switch {
		case errors.As(err, &errUkuran):
			response.Gagal(w, http.StatusRequestEntityTooLarge, "ukuran body permintaan terlalu besar")
		case errors.Is(err, io.EOF):
			response.Gagal(w, http.StatusBadRequest, "body permintaan wajib diisi")
		default:
			response.Gagal(w, http.StatusBadRequest, "format JSON tidak valid")
		}
		return false
	}

	if err := dekoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		response.Gagal(w, http.StatusBadRequest, "body permintaan hanya boleh berisi satu objek JSON")
		return false
	}

	return true
}

func tanganiErrorLayanan(w http.ResponseWriter, err error) {
	var errAplikasi *service.ErrorAplikasi
	if errors.As(err, &errAplikasi) {
		if errAplikasi.KodeStatus >= http.StatusInternalServerError {
			response.ErrorInternal(w, errAplikasi)
			return
		}
		response.Gagal(w, errAplikasi.KodeStatus, errAplikasi.Pesan, errAplikasi.DaftarError...)
		return
	}

	response.ErrorInternal(w, err)
}

func ambilParameterID(w http.ResponseWriter, r *http.Request, namaParam string) (int64, bool) {
	mentah := strings.TrimSpace(chi.URLParam(r, namaParam))
	id, err := strconv.ParseInt(mentah, 10, 64)
	if err != nil || id <= 0 {
		response.Gagal(w, http.StatusBadRequest, "validasi gagal", fmt.Sprintf("%s harus berupa bilangan bulat positif", namaParam))
		return 0, false
	}
	return id, true
}

func ambilIDPengguna(w http.ResponseWriter, r *http.Request) (int64, bool) {
	idPengguna, ok := middleware.AmbilIDPenggunaDariContext(r.Context())
	if !ok {
		response.Gagal(w, http.StatusUnauthorized, "pengguna tidak terautentikasi")
		return 0, false
	}
	return idPengguna, true
}
