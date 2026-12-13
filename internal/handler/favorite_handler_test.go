package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"resepku/internal/middleware"
	"resepku/internal/model"
	"resepku/internal/service"
)

type mockLayananFavorit struct {
	fnAmbilDaftar func(ctx context.Context, idPengguna int64) ([]model.Resep, error)
	fnTambah      func(ctx context.Context, idPengguna int64, idResep int64) (*model.Favorit, error)
	fnHapus       func(ctx context.Context, idPengguna int64, idResep int64) error
}

func (m *mockLayananFavorit) AmbilDaftar(ctx context.Context, idPengguna int64) ([]model.Resep, error) {
	return m.fnAmbilDaftar(ctx, idPengguna)
}

func (m *mockLayananFavorit) Tambah(ctx context.Context, idPengguna int64, idResep int64) (*model.Favorit, error) {
	return m.fnTambah(ctx, idPengguna, idResep)
}

func (m *mockLayananFavorit) Hapus(ctx context.Context, idPengguna int64, idResep int64) error {
	return m.fnHapus(ctx, idPengguna, idResep)
}

func siapkanRouterUjiFavorit(h *HandlerFavorit) http.Handler {
	r := chi.NewRouter()
	r.Get("/favorites", h.AmbilSemua)
	r.Post("/recipes/{id}/favorite", h.Tambah)
	r.Delete("/recipes/{id}/favorite", h.Hapus)
	return r
}

func TestHandlerFavorit(t *testing.T) {
	t.Run("GET /favorites tanpa user_id mengembalikan 401 dan sukses mengembalikan 200", func(t *testing.T) {
		r := siapkanRouterUjiFavorit(BaruHandlerFavorit(&mockLayananFavorit{
			fnAmbilDaftar: func(_ context.Context, idPengguna int64) ([]model.Resep, error) {
				return []model.Resep{
					{ID: 5, IDPengguna: idPengguna, Judul: "Rendang"},
				}, nil
			},
		}))

		req401 := httptest.NewRequest(http.MethodGet, "/favorites", nil)
		rec401 := httptest.NewRecorder()
		r.ServeHTTP(rec401, req401)
		if rec401.Code != http.StatusUnauthorized {
			t.Fatalf("mengharapkan 401, dapat %d", rec401.Code)
		}

		req200 := httptest.NewRequest(http.MethodGet, "/favorites", nil)
		req200 = req200.WithContext(middleware.SimpanIDPenggunaKeContext(req200.Context(), 7))
		rec200 := httptest.NewRecorder()
		r.ServeHTTP(rec200, req200)
		if rec200.Code != http.StatusOK {
			t.Fatalf("mengharapkan 200, dapat %d (%s)", rec200.Code, rec200.Body.String())
		}

		var body struct {
			Sukses bool          `json:"success"`
			Data   []model.Resep `json:"data"`
		}
		if err := json.Unmarshal(rec200.Body.Bytes(), &body); err != nil {
			t.Fatalf("gagal membaca respons: %v", err)
		}
		if !body.Sukses || len(body.Data) != 1 || body.Data[0].Judul != "Rendang" {
			t.Fatalf("respons daftar favorit tidak sesuai: %+v", body)
		}
	})

	t.Run("POST /recipes/{id}/favorite memetakan 201, 400, 401, 404, dan 409", func(t *testing.T) {
		r := siapkanRouterUjiFavorit(BaruHandlerFavorit(&mockLayananFavorit{
			fnTambah: func(_ context.Context, idPengguna int64, idResep int64) (*model.Favorit, error) {
				switch idResep {
				case 999:
					return nil, service.ErrorTidakDitemukan("resep tidak ditemukan")
				case 2:
					return nil, service.ErrorKonflik("resep sudah ada di daftar favorit")
				default:
					return &model.Favorit{IDPengguna: idPengguna, IDResep: idResep}, nil
				}
			},
		}))

		req401 := httptest.NewRequest(http.MethodPost, "/recipes/1/favorite", nil)
		rec401 := httptest.NewRecorder()
		r.ServeHTTP(rec401, req401)
		if rec401.Code != http.StatusUnauthorized {
			t.Fatalf("mengharapkan 401, dapat %d", rec401.Code)
		}

		for _, tc := range []struct {
			path       string
			kodeStatus int
		}{
			{path: "/recipes/abc/favorite", kodeStatus: http.StatusBadRequest},
			{path: "/recipes/999/favorite", kodeStatus: http.StatusNotFound},
			{path: "/recipes/2/favorite", kodeStatus: http.StatusConflict},
			{path: "/recipes/1/favorite", kodeStatus: http.StatusCreated},
		} {
			req := httptest.NewRequest(http.MethodPost, tc.path, nil)
			req = req.WithContext(middleware.SimpanIDPenggunaKeContext(req.Context(), 7))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != tc.kodeStatus {
				t.Fatalf("untuk %s mengharapkan %d, dapat %d (%s)", tc.path, tc.kodeStatus, rec.Code, rec.Body.String())
			}

			if tc.kodeStatus == http.StatusCreated {
				var body struct {
					Sukses bool          `json:"success"`
					Data   model.Favorit `json:"data"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("gagal membaca respons tambah favorit: %v", err)
				}
				if !body.Sukses || body.Data.IDPengguna != 7 || body.Data.IDResep != 1 {
					t.Fatalf("respons tambah favorit tidak sesuai: %+v", body)
				}
			}
		}
	})

	t.Run("DELETE /recipes/{id}/favorite memetakan 200, 400, 401, 404, dan 500 generik", func(t *testing.T) {
		r := siapkanRouterUjiFavorit(BaruHandlerFavorit(&mockLayananFavorit{
			fnHapus: func(_ context.Context, _ int64, idResep int64) error {
				switch idResep {
				case 999:
					return service.ErrorTidakDitemukan("resep tidak ditemukan di daftar favorit")
				case 3:
					return errors.New("error sql rahasia")
				default:
					return nil
				}
			},
		}))

		req401 := httptest.NewRequest(http.MethodDelete, "/recipes/1/favorite", nil)
		rec401 := httptest.NewRecorder()
		r.ServeHTTP(rec401, req401)
		if rec401.Code != http.StatusUnauthorized {
			t.Fatalf("mengharapkan 401, dapat %d", rec401.Code)
		}

		for _, tc := range []struct {
			path       string
			kodeStatus int
		}{
			{path: "/recipes/abc/favorite", kodeStatus: http.StatusBadRequest},
			{path: "/recipes/999/favorite", kodeStatus: http.StatusNotFound},
			{path: "/recipes/3/favorite", kodeStatus: http.StatusInternalServerError},
			{path: "/recipes/1/favorite", kodeStatus: http.StatusOK},
		} {
			req := httptest.NewRequest(http.MethodDelete, tc.path, nil)
			req = req.WithContext(middleware.SimpanIDPenggunaKeContext(req.Context(), 7))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != tc.kodeStatus {
				t.Fatalf("untuk %s mengharapkan %d, dapat %d", tc.path, tc.kodeStatus, rec.Code)
			}
			if tc.kodeStatus == http.StatusInternalServerError && strings.Contains(rec.Body.String(), "rahasia") {
				t.Fatalf("respons 500 membocorkan error internal: %s", rec.Body.String())
			}
		}
	})
}
