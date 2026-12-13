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
	"resepku/internal/middleware"
	"resepku/internal/model"
	"resepku/internal/service"
)

type mockLayananResep struct {
	fnAmbilSemua         func(ctx context.Context, filter model.FilterResep) (*model.ResponsDaftarResep, error)
	fnAmbilBerdasarkanID func(ctx context.Context, id int64) (*model.DetailResep, error)
	fnBuat               func(ctx context.Context, idPengguna int64, req model.PermintaanBuatResep) (*model.Resep, error)
	fnPerbarui           func(ctx context.Context, id int64, idPengguna int64, req model.PermintaanPerbaruiResep) (*model.Resep, error)
	fnHapus              func(ctx context.Context, id int64, idPengguna int64) error
}

func (m *mockLayananResep) AmbilSemua(ctx context.Context, filter model.FilterResep) (*model.ResponsDaftarResep, error) {
	return m.fnAmbilSemua(ctx, filter)
}

func (m *mockLayananResep) AmbilBerdasarkanID(ctx context.Context, id int64) (*model.DetailResep, error) {
	return m.fnAmbilBerdasarkanID(ctx, id)
}

func (m *mockLayananResep) Buat(ctx context.Context, idPengguna int64, req model.PermintaanBuatResep) (*model.Resep, error) {
	return m.fnBuat(ctx, idPengguna, req)
}

func (m *mockLayananResep) Perbarui(ctx context.Context, id int64, idPengguna int64, req model.PermintaanPerbaruiResep) (*model.Resep, error) {
	return m.fnPerbarui(ctx, id, idPengguna, req)
}

func (m *mockLayananResep) Hapus(ctx context.Context, id int64, idPengguna int64) error {
	return m.fnHapus(ctx, id, idPengguna)
}

func siapkanRouterUjiResep(h *HandlerResep) http.Handler {
	r := chi.NewRouter()
	r.Route("/recipes", func(resep chi.Router) {
		resep.Get("/", h.AmbilSemua)
		resep.Post("/", h.Buat)
		resep.Get("/{id}", h.AmbilBerdasarkanID)
		resep.Put("/{id}", h.Perbarui)
		resep.Delete("/{id}", h.Hapus)
	})
	return r
}

func TestHandlerResep(t *testing.T) {
	t.Run("GET /recipes membaca query filter dan paginasi", func(t *testing.T) {
		var filterDiterima model.FilterResep
		r := siapkanRouterUjiResep(BaruHandlerResep(&mockLayananResep{
			fnAmbilSemua: func(_ context.Context, filter model.FilterResep) (*model.ResponsDaftarResep, error) {
				filterDiterima = filter
				return &model.ResponsDaftarResep{
					DaftarResep: []model.Resep{},
					Paginasi: model.InfoPaginasi{
						Halaman: filter.Halaman,
						Batas:   filter.Batas,
					},
				}, nil
			},
		}))

		req := httptest.NewRequest(http.MethodGet, "/recipes?category_id=3&page=2&limit=5", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("mengharapkan 200, dapat %d (%s)", rec.Code, rec.Body.String())
		}
		if filterDiterima.IDKategori == nil || *filterDiterima.IDKategori != 3 || filterDiterima.Halaman != 2 || filterDiterima.Batas != 5 {
			t.Fatalf("filter tidak diteruskan dengan benar: %+v", filterDiterima)
		}
	})

	t.Run("GET /recipes dengan query parameter tidak valid mengembalikan 400", func(t *testing.T) {
		r := siapkanRouterUjiResep(BaruHandlerResep(&mockLayananResep{}))

		for _, query := range []string{
			"/recipes?category_id=abc&page=0",
			"/recipes?limit=-5",
			"/recipes?limit=999999999999999999999",
		} {
			req := httptest.NewRequest(http.MethodGet, query, nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("untuk %s mengharapkan 400, dapat %d", query, rec.Code)
			}
		}
	})

	t.Run("GET /recipes/{id} memetakan 200 dengan ingredients dan steps, 400, dan 404", func(t *testing.T) {
		r := siapkanRouterUjiResep(BaruHandlerResep(&mockLayananResep{
			fnAmbilBerdasarkanID: func(_ context.Context, id int64) (*model.DetailResep, error) {
				if id == 999 {
					return nil, service.ErrorTidakDitemukan("resep tidak ditemukan")
				}
				return &model.DetailResep{
					Resep: model.Resep{ID: id, Judul: "Soto Ayam"},
					DaftarBahan: []model.Bahan{
						{ID: 1, IDResep: id, Nama: "Ayam", Jumlah: 500, Satuan: "gram"},
					},
					DaftarLangkah: []model.Langkah{
						{ID: 1, IDResep: id, NomorLangkah: 1, Instruksi: "Rebus ayam"},
					},
				}, nil
			},
		}))

		for _, tc := range []struct {
			path       string
			kodeStatus int
		}{
			{path: "/recipes/abc", kodeStatus: http.StatusBadRequest},
			{path: "/recipes/999", kodeStatus: http.StatusNotFound},
			{path: "/recipes/1", kodeStatus: http.StatusOK},
		} {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != tc.kodeStatus {
				t.Fatalf("untuk %s mengharapkan %d, dapat %d", tc.path, tc.kodeStatus, rec.Code)
			}

			if tc.kodeStatus == http.StatusOK {
				var body struct {
					Sukses bool              `json:"success"`
					Data   model.DetailResep `json:"data"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("gagal membaca respons detail resep: %v", err)
				}
				if !body.Sukses || body.Data.Judul != "Soto Ayam" || len(body.Data.DaftarBahan) != 1 || len(body.Data.DaftarLangkah) != 1 {
					t.Fatalf("respons detail resep tidak sesuai: %+v", body)
				}

				var mentah struct {
					Data map[string]any `json:"data"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &mentah); err != nil {
					t.Fatalf("gagal membaca JSON mentah detail resep: %v", err)
				}
				for _, kunci := range []string{"id", "title", "ingredients", "steps"} {
					if _, ada := mentah.Data[kunci]; !ada {
						t.Fatalf("field %q tidak ditemukan pada respons detail resep: %v", kunci, mentah.Data)
					}
				}
			}
		}
	})

	t.Run("POST /recipes tanpa user_id di context mengembalikan 401", func(t *testing.T) {
		r := siapkanRouterUjiResep(BaruHandlerResep(&mockLayananResep{}))

		req := httptest.NewRequest(http.MethodPost, "/recipes", strings.NewReader(`{"category_id":1,"title":"Soto","servings":2,"cook_time":15}`))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("mengharapkan 401, dapat %d", rec.Code)
		}
	})

	t.Run("POST /recipes sukses mengembalikan 201", func(t *testing.T) {
		r := siapkanRouterUjiResep(BaruHandlerResep(&mockLayananResep{
			fnBuat: func(_ context.Context, idPengguna int64, req model.PermintaanBuatResep) (*model.Resep, error) {
				sekarang := time.Unix(1700000000, 0).UTC()
				return &model.Resep{
					ID:         1,
					IDPengguna: idPengguna,
					IDKategori: req.IDKategori,
					Judul:      req.Judul,
					Deskripsi:  req.Deskripsi,
					Porsi:      req.Porsi,
					LamaMasak:  *req.LamaMasak,
					DibuatPada: sekarang,
					DiubahPada: sekarang,
				}, nil
			},
		}))

		req := httptest.NewRequest(http.MethodPost, "/recipes", strings.NewReader(`{"category_id":1,"title":"Nasi Goreng","description":"Enak","servings":2,"cook_time":15}`))
		req = req.WithContext(middleware.SimpanIDPenggunaKeContext(req.Context(), 7))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("mengharapkan 201, dapat %d (%s)", rec.Code, rec.Body.String())
		}

		var body struct {
			Sukses bool        `json:"success"`
			Data   model.Resep `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("gagal membaca respons: %v", err)
		}
		if !body.Sukses || body.Data.IDPengguna != 7 || body.Data.Judul != "Nasi Goreng" {
			t.Fatalf("respons tidak sesuai: %+v", body)
		}
	})

	t.Run("PUT /recipes/{id} bukan pemilik mengembalikan 403 dan sukses mengembalikan 200", func(t *testing.T) {
		r := siapkanRouterUjiResep(BaruHandlerResep(&mockLayananResep{
			fnPerbarui: func(_ context.Context, id int64, idPengguna int64, req model.PermintaanPerbaruiResep) (*model.Resep, error) {
				if idPengguna == 99 {
					return nil, service.ErrorDilarang("anda tidak memiliki izin untuk mengubah resep ini")
				}
				return &model.Resep{
					ID:         id,
					IDPengguna: idPengguna,
					IDKategori: req.IDKategori,
					Judul:      req.Judul,
					Porsi:      req.Porsi,
					LamaMasak:  *req.LamaMasak,
				}, nil
			},
		}))

		req403 := httptest.NewRequest(http.MethodPut, "/recipes/1", strings.NewReader(`{"category_id":1,"title":"Ubah","servings":1,"cook_time":10}`))
		req403 = req403.WithContext(middleware.SimpanIDPenggunaKeContext(req403.Context(), 99))
		rec403 := httptest.NewRecorder()
		r.ServeHTTP(rec403, req403)
		if rec403.Code != http.StatusForbidden {
			t.Fatalf("mengharapkan 403, dapat %d", rec403.Code)
		}

		req200 := httptest.NewRequest(http.MethodPut, "/recipes/1", strings.NewReader(`{"category_id":1,"title":"Ubah Sukses","servings":2,"cook_time":12}`))
		req200 = req200.WithContext(middleware.SimpanIDPenggunaKeContext(req200.Context(), 7))
		rec200 := httptest.NewRecorder()
		r.ServeHTTP(rec200, req200)
		if rec200.Code != http.StatusOK {
			t.Fatalf("mengharapkan 200, dapat %d (%s)", rec200.Code, rec200.Body.String())
		}
	})

	t.Run("DELETE /recipes/{id} mengembalikan 200, 403, dan 500 generik", func(t *testing.T) {
		r := siapkanRouterUjiResep(BaruHandlerResep(&mockLayananResep{
			fnHapus: func(_ context.Context, id int64, _ int64) error {
				switch id {
				case 2:
					return service.ErrorDilarang("anda tidak memiliki izin untuk menghapus resep ini")
				case 3:
					return errors.New("error sql internal sensitif")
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
			req := httptest.NewRequest(http.MethodDelete, "/recipes/"+tc.id, nil)
			req = req.WithContext(middleware.SimpanIDPenggunaKeContext(req.Context(), 5))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != tc.kodeStatus {
				t.Fatalf("untuk id=%s mengharapkan %d, dapat %d", tc.id, tc.kodeStatus, rec.Code)
			}
			if tc.kodeStatus == http.StatusInternalServerError && strings.Contains(rec.Body.String(), "sensitif") {
				t.Fatalf("respons 500 membocorkan error internal: %s", rec.Body.String())
			}
		}
	})
}
