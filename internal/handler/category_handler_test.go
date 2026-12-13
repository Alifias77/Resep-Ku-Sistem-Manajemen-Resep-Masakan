package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"resepku/internal/model"
	"resepku/internal/service"
)

type mockLayananKategori struct {
	fnAmbilSemua         func(ctx context.Context) ([]model.Kategori, error)
	fnAmbilBerdasarkanID func(ctx context.Context, id int64) (*model.Kategori, error)
	fnBuat               func(ctx context.Context, req model.PermintaanBuatKategori) (*model.Kategori, error)
	fnPerbarui           func(ctx context.Context, id int64, req model.PermintaanPerbaruiKategori) (*model.Kategori, error)
	fnHapus              func(ctx context.Context, id int64) error
}

func (m *mockLayananKategori) AmbilSemua(ctx context.Context) ([]model.Kategori, error) {
	return m.fnAmbilSemua(ctx)
}

func (m *mockLayananKategori) AmbilBerdasarkanID(ctx context.Context, id int64) (*model.Kategori, error) {
	return m.fnAmbilBerdasarkanID(ctx, id)
}

func (m *mockLayananKategori) Buat(ctx context.Context, req model.PermintaanBuatKategori) (*model.Kategori, error) {
	return m.fnBuat(ctx, req)
}

func (m *mockLayananKategori) Perbarui(ctx context.Context, id int64, req model.PermintaanPerbaruiKategori) (*model.Kategori, error) {
	return m.fnPerbarui(ctx, id, req)
}

func (m *mockLayananKategori) Hapus(ctx context.Context, id int64) error {
	return m.fnHapus(ctx, id)
}

func siapkanRouterUjiKategori(h *HandlerKategori) http.Handler {
	r := chi.NewRouter()
	r.Route("/categories", func(kategori chi.Router) {
		kategori.Get("/", h.AmbilSemua)
		kategori.Post("/", h.Buat)
		kategori.Get("/{id}", h.AmbilBerdasarkanID)
		kategori.Put("/{id}", h.Perbarui)
		kategori.Delete("/{id}", h.Hapus)
	})
	return r
}

func TestHandlerKategori(t *testing.T) {
	t.Run("GET /categories mengembalikan array kosong", func(t *testing.T) {
		r := siapkanRouterUjiKategori(BaruHandlerKategori(&mockLayananKategori{
			fnAmbilSemua: func(_ context.Context) ([]model.Kategori, error) {
				return []model.Kategori{}, nil
			},
		}))

		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("mengharapkan 200, dapat %d", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `"data":[]`) {
			t.Fatalf("mengharapkan array JSON kosong pada data, dapat %s", rec.Body.String())
		}
	})

	t.Run("GET /categories/{id} id tidak valid mengembalikan 400", func(t *testing.T) {
		r := siapkanRouterUjiKategori(BaruHandlerKategori(&mockLayananKategori{}))

		req := httptest.NewRequest(http.MethodGet, "/categories/abc", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("mengharapkan 400, dapat %d", rec.Code)
		}
	})

	t.Run("GET /categories/{id} tidak ditemukan mengembalikan 404", func(t *testing.T) {
		r := siapkanRouterUjiKategori(BaruHandlerKategori(&mockLayananKategori{
			fnAmbilBerdasarkanID: func(_ context.Context, _ int64) (*model.Kategori, error) {
				return nil, service.ErrorTidakDitemukan("kategori tidak ditemukan")
			},
		}))

		req := httptest.NewRequest(http.MethodGet, "/categories/999", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("mengharapkan 404, dapat %d", rec.Code)
		}
	})

	t.Run("POST /categories mengembalikan 201", func(t *testing.T) {
		r := siapkanRouterUjiKategori(BaruHandlerKategori(&mockLayananKategori{
			fnBuat: func(_ context.Context, req model.PermintaanBuatKategori) (*model.Kategori, error) {
				return &model.Kategori{
					ID:         1,
					Nama:       req.Nama,
					DibuatPada: time.Unix(1700000000, 0).UTC(),
				}, nil
			},
		}))

		req := httptest.NewRequest(http.MethodPost, "/categories", strings.NewReader(`{"name":"Sarapan"}`))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("mengharapkan 201, dapat %d (%s)", rec.Code, rec.Body.String())
		}

		var body struct {
			Sukses bool           `json:"success"`
			Data   model.Kategori `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("gagal membaca respons: %v", err)
		}
		if !body.Sukses || body.Data.ID != 1 || body.Data.Nama != "Sarapan" {
			t.Fatalf("respons tidak sesuai: %+v", body)
		}
	})

	t.Run("POST /categories duplikat mengembalikan 409", func(t *testing.T) {
		r := siapkanRouterUjiKategori(BaruHandlerKategori(&mockLayananKategori{
			fnBuat: func(_ context.Context, _ model.PermintaanBuatKategori) (*model.Kategori, error) {
				return nil, service.ErrorKonflik("nama kategori sudah digunakan")
			},
		}))

		req := httptest.NewRequest(http.MethodPost, "/categories", strings.NewReader(`{"name":"Sarapan"}`))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("mengharapkan 409, dapat %d", rec.Code)
		}
	})

	t.Run("PUT /categories/{id} mengembalikan 200", func(t *testing.T) {
		r := siapkanRouterUjiKategori(BaruHandlerKategori(&mockLayananKategori{
			fnPerbarui: func(_ context.Context, id int64, req model.PermintaanPerbaruiKategori) (*model.Kategori, error) {
				return &model.Kategori{ID: id, Nama: req.Nama}, nil
			},
		}))

		req := httptest.NewRequest(http.MethodPut, "/categories/1", strings.NewReader(`{"name":"Dessert"}`))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("mengharapkan 200, dapat %d", rec.Code)
		}
	})

	t.Run("DELETE /categories/{id} memetakan 200, 409 FK, dan 500 generik", func(t *testing.T) {
		r := siapkanRouterUjiKategori(BaruHandlerKategori(&mockLayananKategori{
			fnHapus: func(_ context.Context, id int64) error {
				if id == 2 {
					return service.ErrorKonflik("kategori masih digunakan oleh resep yang ada")
				}
				if id == 3 {
					return errors.New("koneksi database terputus")
				}
				return nil
			},
		}))

		reqOK := httptest.NewRequest(http.MethodDelete, "/categories/1", nil)
		recOK := httptest.NewRecorder()
		r.ServeHTTP(recOK, reqOK)
		if recOK.Code != http.StatusOK {
			t.Fatalf("mengharapkan 200, dapat %d", recOK.Code)
		}

		reqKonflik := httptest.NewRequest(http.MethodDelete, "/categories/2", nil)
		recKonflik := httptest.NewRecorder()
		r.ServeHTTP(recKonflik, reqKonflik)
		if recKonflik.Code != http.StatusConflict {
			t.Fatalf("mengharapkan 409, dapat %d", recKonflik.Code)
		}

		reqError := httptest.NewRequest(http.MethodDelete, "/categories/3", nil)
		recError := httptest.NewRecorder()
		r.ServeHTTP(recError, reqError)
		if recError.Code != http.StatusInternalServerError {
			t.Fatalf("mengharapkan 500, dapat %d", recError.Code)
		}
		if strings.Contains(recError.Body.String(), "koneksi database terputus") {
			t.Fatalf("respons 500 membocorkan detail error internal: %s", recError.Body.String())
		}
	})
}
