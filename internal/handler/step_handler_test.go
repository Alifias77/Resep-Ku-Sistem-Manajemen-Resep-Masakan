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

type mockLayananLangkah struct {
	fnAmbilBerdasarkanIDResep func(ctx context.Context, idResep int64) ([]model.Langkah, error)
	fnBuat                    func(ctx context.Context, idResep int64, idPengguna int64, req model.PermintaanBuatLangkah) (*model.Langkah, error)
	fnPerbarui                func(ctx context.Context, id int64, idPengguna int64, req model.PermintaanPerbaruiLangkah) (*model.Langkah, error)
	fnHapus                   func(ctx context.Context, id int64, idPengguna int64) error
}

func (m *mockLayananLangkah) AmbilBerdasarkanIDResep(ctx context.Context, idResep int64) ([]model.Langkah, error) {
	return m.fnAmbilBerdasarkanIDResep(ctx, idResep)
}

func (m *mockLayananLangkah) Buat(ctx context.Context, idResep int64, idPengguna int64, req model.PermintaanBuatLangkah) (*model.Langkah, error) {
	return m.fnBuat(ctx, idResep, idPengguna, req)
}

func (m *mockLayananLangkah) Perbarui(ctx context.Context, id int64, idPengguna int64, req model.PermintaanPerbaruiLangkah) (*model.Langkah, error) {
	return m.fnPerbarui(ctx, id, idPengguna, req)
}

func (m *mockLayananLangkah) Hapus(ctx context.Context, id int64, idPengguna int64) error {
	return m.fnHapus(ctx, id, idPengguna)
}

func siapkanRouterUjiLangkah(h *HandlerLangkah) http.Handler {
	r := chi.NewRouter()
	r.Get("/recipes/{id}/steps", h.AmbilBerdasarkanResep)
	r.Post("/recipes/{id}/steps", h.Buat)
	r.Put("/steps/{id}", h.Perbarui)
	r.Delete("/steps/{id}", h.Hapus)
	return r
}

func TestHandlerLangkah(t *testing.T) {
	t.Run("GET /recipes/{id}/steps memetakan 200, 400, dan 404", func(t *testing.T) {
		r := siapkanRouterUjiLangkah(BaruHandlerLangkah(&mockLayananLangkah{
			fnAmbilBerdasarkanIDResep: func(_ context.Context, idResep int64) ([]model.Langkah, error) {
				if idResep == 999 {
					return nil, service.ErrorTidakDitemukan("resep tidak ditemukan")
				}
				return []model.Langkah{{ID: 1, IDResep: idResep, NomorLangkah: 1, Instruksi: "Tumis bumbu"}}, nil
			},
		}))

		for _, tc := range []struct {
			path       string
			kodeStatus int
		}{
			{path: "/recipes/abc/steps", kodeStatus: http.StatusBadRequest},
			{path: "/recipes/999/steps", kodeStatus: http.StatusNotFound},
			{path: "/recipes/1/steps", kodeStatus: http.StatusOK},
		} {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != tc.kodeStatus {
				t.Fatalf("untuk %s mengharapkan %d, dapat %d", tc.path, tc.kodeStatus, rec.Code)
			}
		}
	})

	t.Run("POST /recipes/{id}/steps tanpa user_id mengembalikan 401", func(t *testing.T) {
		r := siapkanRouterUjiLangkah(BaruHandlerLangkah(&mockLayananLangkah{}))

		req := httptest.NewRequest(http.MethodPost, "/recipes/1/steps", strings.NewReader(`{"step_number":1,"instruction":"Tumis"}`))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("mengharapkan 401, dapat %d", rec.Code)
		}
	})

	t.Run("POST /recipes/{id}/steps memetakan 201, 403, dan 409 duplikat", func(t *testing.T) {
		r := siapkanRouterUjiLangkah(BaruHandlerLangkah(&mockLayananLangkah{
			fnBuat: func(_ context.Context, idResep int64, idPengguna int64, req model.PermintaanBuatLangkah) (*model.Langkah, error) {
				if idPengguna == 99 {
					return nil, service.ErrorDilarang("anda tidak memiliki izin untuk menambah langkah pada resep ini")
				}
				if req.NomorLangkah == 2 {
					return nil, service.ErrorKonflik("nomor langkah sudah digunakan pada resep ini")
				}
				return &model.Langkah{
					ID:           10,
					IDResep:      idResep,
					NomorLangkah: req.NomorLangkah,
					Instruksi:    req.Instruksi,
				}, nil
			},
		}))

		req403 := httptest.NewRequest(http.MethodPost, "/recipes/1/steps", strings.NewReader(`{"step_number":1,"instruction":"Tumis"}`))
		req403 = req403.WithContext(middleware.SimpanIDPenggunaKeContext(req403.Context(), 99))
		rec403 := httptest.NewRecorder()
		r.ServeHTTP(rec403, req403)
		if rec403.Code != http.StatusForbidden {
			t.Fatalf("mengharapkan 403, dapat %d", rec403.Code)
		}

		req409 := httptest.NewRequest(http.MethodPost, "/recipes/1/steps", strings.NewReader(`{"step_number":2,"instruction":"Duplikat"}`))
		req409 = req409.WithContext(middleware.SimpanIDPenggunaKeContext(req409.Context(), 7))
		rec409 := httptest.NewRecorder()
		r.ServeHTTP(rec409, req409)
		if rec409.Code != http.StatusConflict {
			t.Fatalf("mengharapkan 409, dapat %d", rec409.Code)
		}

		req201 := httptest.NewRequest(http.MethodPost, "/recipes/1/steps", strings.NewReader(`{"step_number":1,"instruction":"Panaskan wajan"}`))
		req201 = req201.WithContext(middleware.SimpanIDPenggunaKeContext(req201.Context(), 7))
		rec201 := httptest.NewRecorder()
		r.ServeHTTP(rec201, req201)
		if rec201.Code != http.StatusCreated {
			t.Fatalf("mengharapkan 201, dapat %d (%s)", rec201.Code, rec201.Body.String())
		}

		var body struct {
			Sukses bool          `json:"success"`
			Data   model.Langkah `json:"data"`
		}
		if err := json.Unmarshal(rec201.Body.Bytes(), &body); err != nil {
			t.Fatalf("gagal membaca respons: %v", err)
		}
		if !body.Sukses || body.Data.ID != 10 || body.Data.NomorLangkah != 1 {
			t.Fatalf("respons tidak sesuai: %+v", body)
		}
	})

	t.Run("PUT /steps/{id} memetakan 200, 403, dan 409", func(t *testing.T) {
		r := siapkanRouterUjiLangkah(BaruHandlerLangkah(&mockLayananLangkah{
			fnPerbarui: func(_ context.Context, id int64, idPengguna int64, req model.PermintaanPerbaruiLangkah) (*model.Langkah, error) {
				if idPengguna == 99 {
					return nil, service.ErrorDilarang("anda tidak memiliki izin untuk mengubah langkah pada resep ini")
				}
				if req.NomorLangkah == 1 {
					return nil, service.ErrorKonflik("nomor langkah sudah digunakan pada resep ini")
				}
				return &model.Langkah{ID: id, IDResep: 1, NomorLangkah: req.NomorLangkah, Instruksi: req.Instruksi}, nil
			},
		}))

		for _, tc := range []struct {
			idPengguna int64
			payload    string
			kodeStatus int
		}{
			{idPengguna: 99, payload: `{"step_number":2,"instruction":"Ubah"}`, kodeStatus: http.StatusForbidden},
			{idPengguna: 7, payload: `{"step_number":1,"instruction":"Tabrak"}`, kodeStatus: http.StatusConflict},
			{idPengguna: 7, payload: `{"step_number":2,"instruction":"Aduk pelan"}`, kodeStatus: http.StatusOK},
		} {
			req := httptest.NewRequest(http.MethodPut, "/steps/1", strings.NewReader(tc.payload))
			req = req.WithContext(middleware.SimpanIDPenggunaKeContext(req.Context(), tc.idPengguna))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != tc.kodeStatus {
				t.Fatalf("untuk payload %s mengharapkan %d, dapat %d", tc.payload, tc.kodeStatus, rec.Code)
			}
		}
	})

	t.Run("DELETE /steps/{id} memetakan 200, 403, dan 500 generik", func(t *testing.T) {
		r := siapkanRouterUjiLangkah(BaruHandlerLangkah(&mockLayananLangkah{
			fnHapus: func(_ context.Context, id int64, _ int64) error {
				switch id {
				case 2:
					return service.ErrorDilarang("anda tidak memiliki izin untuk menghapus langkah pada resep ini")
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
			req := httptest.NewRequest(http.MethodDelete, "/steps/"+tc.id, nil)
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
