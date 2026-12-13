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

type mockLayananBahan struct {
	fnAmbilBerdasarkanIDResep func(ctx context.Context, idResep int64) ([]model.Bahan, error)
	fnBuat                    func(ctx context.Context, idResep int64, idPengguna int64, req model.PermintaanBuatBahan) (*model.Bahan, error)
	fnPerbarui                func(ctx context.Context, id int64, idPengguna int64, req model.PermintaanPerbaruiBahan) (*model.Bahan, error)
	fnHapus                   func(ctx context.Context, id int64, idPengguna int64) error
}

func (m *mockLayananBahan) AmbilBerdasarkanIDResep(ctx context.Context, idResep int64) ([]model.Bahan, error) {
	return m.fnAmbilBerdasarkanIDResep(ctx, idResep)
}

func (m *mockLayananBahan) Buat(ctx context.Context, idResep int64, idPengguna int64, req model.PermintaanBuatBahan) (*model.Bahan, error) {
	return m.fnBuat(ctx, idResep, idPengguna, req)
}

func (m *mockLayananBahan) Perbarui(ctx context.Context, id int64, idPengguna int64, req model.PermintaanPerbaruiBahan) (*model.Bahan, error) {
	return m.fnPerbarui(ctx, id, idPengguna, req)
}

func (m *mockLayananBahan) Hapus(ctx context.Context, id int64, idPengguna int64) error {
	return m.fnHapus(ctx, id, idPengguna)
}

func siapkanRouterUjiBahan(h *HandlerBahan) http.Handler {
	r := chi.NewRouter()
	r.Get("/recipes/{id}/ingredients", h.AmbilBerdasarkanResep)
	r.Post("/recipes/{id}/ingredients", h.Buat)
	r.Put("/ingredients/{id}", h.Perbarui)
	r.Delete("/ingredients/{id}", h.Hapus)
	return r
}

func TestHandlerBahan(t *testing.T) {
	t.Run("GET /recipes/{id}/ingredients memetakan 200, 400, dan 404", func(t *testing.T) {
		r := siapkanRouterUjiBahan(BaruHandlerBahan(&mockLayananBahan{
			fnAmbilBerdasarkanIDResep: func(_ context.Context, idResep int64) ([]model.Bahan, error) {
				if idResep == 999 {
					return nil, service.ErrorTidakDitemukan("resep tidak ditemukan")
				}
				return []model.Bahan{{ID: 1, IDResep: idResep, Nama: "Tepung", Jumlah: 250, Satuan: "gram"}}, nil
			},
		}))

		for _, tc := range []struct {
			path       string
			kodeStatus int
		}{
			{path: "/recipes/abc/ingredients", kodeStatus: http.StatusBadRequest},
			{path: "/recipes/999/ingredients", kodeStatus: http.StatusNotFound},
			{path: "/recipes/1/ingredients", kodeStatus: http.StatusOK},
		} {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != tc.kodeStatus {
				t.Fatalf("untuk %s mengharapkan %d, dapat %d", tc.path, tc.kodeStatus, rec.Code)
			}
		}
	})

	t.Run("POST /recipes/{id}/ingredients tanpa user_id mengembalikan 401", func(t *testing.T) {
		r := siapkanRouterUjiBahan(BaruHandlerBahan(&mockLayananBahan{}))

		req := httptest.NewRequest(http.MethodPost, "/recipes/1/ingredients", strings.NewReader(`{"name":"Garam","quantity":1,"unit":"sdt"}`))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("mengharapkan 401, dapat %d", rec.Code)
		}
	})

	t.Run("POST /recipes/{id}/ingredients sukses 201 dan bukan pemilik 403", func(t *testing.T) {
		r := siapkanRouterUjiBahan(BaruHandlerBahan(&mockLayananBahan{
			fnBuat: func(_ context.Context, idResep int64, idPengguna int64, req model.PermintaanBuatBahan) (*model.Bahan, error) {
				if idPengguna == 99 {
					return nil, service.ErrorDilarang("anda tidak memiliki izin untuk menambah bahan pada resep ini")
				}
				return &model.Bahan{
					ID:      10,
					IDResep: idResep,
					Nama:    req.Nama,
					Jumlah:  req.Jumlah,
					Satuan:  req.Satuan,
				}, nil
			},
		}))

		req403 := httptest.NewRequest(http.MethodPost, "/recipes/1/ingredients", strings.NewReader(`{"name":"Garam","quantity":1,"unit":"sdt"}`))
		req403 = req403.WithContext(middleware.SimpanIDPenggunaKeContext(req403.Context(), 99))
		rec403 := httptest.NewRecorder()
		r.ServeHTTP(rec403, req403)
		if rec403.Code != http.StatusForbidden {
			t.Fatalf("mengharapkan 403, dapat %d", rec403.Code)
		}

		req201 := httptest.NewRequest(http.MethodPost, "/recipes/1/ingredients", strings.NewReader(`{"name":"Tepung","quantity":250,"unit":"gram"}`))
		req201 = req201.WithContext(middleware.SimpanIDPenggunaKeContext(req201.Context(), 7))
		rec201 := httptest.NewRecorder()
		r.ServeHTTP(rec201, req201)
		if rec201.Code != http.StatusCreated {
			t.Fatalf("mengharapkan 201, dapat %d (%s)", rec201.Code, rec201.Body.String())
		}

		var body struct {
			Sukses bool        `json:"success"`
			Data   model.Bahan `json:"data"`
		}
		if err := json.Unmarshal(rec201.Body.Bytes(), &body); err != nil {
			t.Fatalf("gagal membaca respons: %v", err)
		}
		if !body.Sukses || body.Data.ID != 10 || body.Data.Nama != "Tepung" {
			t.Fatalf("respons tidak sesuai: %+v", body)
		}
	})

	t.Run("PUT /ingredients/{id} memetakan 200, 400, 403, dan 404", func(t *testing.T) {
		r := siapkanRouterUjiBahan(BaruHandlerBahan(&mockLayananBahan{
			fnPerbarui: func(_ context.Context, id int64, idPengguna int64, req model.PermintaanPerbaruiBahan) (*model.Bahan, error) {
				if idPengguna == 99 {
					return nil, service.ErrorDilarang("anda tidak memiliki izin untuk mengubah bahan pada resep ini")
				}
				if id == 999 {
					return nil, service.ErrorTidakDitemukan("bahan tidak ditemukan")
				}
				return &model.Bahan{ID: id, IDResep: 1, Nama: req.Nama, Jumlah: req.Jumlah, Satuan: req.Satuan}, nil
			},
		}))

		for _, tc := range []struct {
			path       string
			idPengguna int64
			kodeStatus int
		}{
			{path: "/ingredients/abc", idPengguna: 7, kodeStatus: http.StatusBadRequest},
			{path: "/ingredients/1", idPengguna: 99, kodeStatus: http.StatusForbidden},
			{path: "/ingredients/999", idPengguna: 7, kodeStatus: http.StatusNotFound},
			{path: "/ingredients/1", idPengguna: 7, kodeStatus: http.StatusOK},
		} {
			req := httptest.NewRequest(http.MethodPut, tc.path, strings.NewReader(`{"name":"Gula","quantity":2,"unit":"sdm"}`))
			req = req.WithContext(middleware.SimpanIDPenggunaKeContext(req.Context(), tc.idPengguna))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != tc.kodeStatus {
				t.Fatalf("untuk %s mengharapkan %d, dapat %d", tc.path, tc.kodeStatus, rec.Code)
			}
		}
	})

	t.Run("DELETE /ingredients/{id} memetakan 200, 403, dan 500 generik", func(t *testing.T) {
		r := siapkanRouterUjiBahan(BaruHandlerBahan(&mockLayananBahan{
			fnHapus: func(_ context.Context, id int64, _ int64) error {
				switch id {
				case 2:
					return service.ErrorDilarang("anda tidak memiliki izin untuk menghapus bahan pada resep ini")
				case 3:
					return errors.New("detail sql rahasia")
				default:
					return nil
				}
			},
		}))

		for _, tc := range []struct {
			id         string
			kodeStatus int
		}{
			{id: "1", kodeStatus: http.StatusOK},
			{id: "2", kodeStatus: http.StatusForbidden},
			{id: "3", kodeStatus: http.StatusInternalServerError},
		} {
			req := httptest.NewRequest(http.MethodDelete, "/ingredients/"+tc.id, nil)
			req = req.WithContext(middleware.SimpanIDPenggunaKeContext(req.Context(), 5))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != tc.kodeStatus {
				t.Fatalf("untuk id=%s mengharapkan %d, dapat %d", tc.id, tc.kodeStatus, rec.Code)
			}
			if tc.kodeStatus == http.StatusInternalServerError && strings.Contains(rec.Body.String(), "rahasia") {
				t.Fatalf("respons 500 membocorkan error internal: %s", rec.Body.String())
			}
		}
	})
} 
