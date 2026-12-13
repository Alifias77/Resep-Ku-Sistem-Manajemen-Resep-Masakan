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

	"resepku/internal/model"
	"resepku/internal/service"
)

type mockLayananAuth struct {
	fnDaftar func(ctx context.Context, req model.PermintaanDaftar) (*model.ResponsPengguna, error)
	fnMasuk  func(ctx context.Context, req model.PermintaanMasuk) (*model.ResponsMasuk, error)
}

func (m *mockLayananAuth) Daftar(ctx context.Context, req model.PermintaanDaftar) (*model.ResponsPengguna, error) {
	return m.fnDaftar(ctx, req)
}

func (m *mockLayananAuth) Masuk(ctx context.Context, req model.PermintaanMasuk) (*model.ResponsMasuk, error) {
	return m.fnMasuk(ctx, req)
}

func TestHandlerAutentikasi_Daftar(t *testing.T) {
	t.Run("sukses mengembalikan 201 tanpa password", func(t *testing.T) {
		h := BaruHandlerAutentikasi(&mockLayananAuth{
			fnDaftar: func(_ context.Context, req model.PermintaanDaftar) (*model.ResponsPengguna, error) {
				return &model.ResponsPengguna{
					ID:         1,
					Nama:       req.Nama,
					Email:      req.Email,
					DibuatPada: time.Unix(1700000000, 0).UTC(),
				}, nil
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"name":"Budi","email":"budi@mail.com","password":"rahasia123"}`))
		rec := httptest.NewRecorder()
		h.Daftar(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("mengharapkan 201, dapat %d (%s)", rec.Code, rec.Body.String())
		}

		if strings.Contains(rec.Body.String(), `"password"`) {
			t.Fatalf("respons tidak boleh menampilkan password: %s", rec.Body.String())
		}

		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("gagal membaca respons: %v", err)
		}
		if body["success"] != true {
			t.Fatalf("mengharapkan success=true, dapat %v", body["success"])
		}
	})

	t.Run("json tidak valid mengembalikan 400", func(t *testing.T) {
		h := BaruHandlerAutentikasi(&mockLayananAuth{})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"name":`))
		rec := httptest.NewRecorder()

		h.Daftar(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("mengharapkan 400, dapat %d", rec.Code)
		}
	})

	t.Run("duplikat mengembalikan 409", func(t *testing.T) {
		h := BaruHandlerAutentikasi(&mockLayananAuth{
			fnDaftar: func(_ context.Context, _ model.PermintaanDaftar) (*model.ResponsPengguna, error) {
				return nil, service.ErrorKonflik("email sudah terdaftar")
			},
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"name":"Budi","email":"budi@mail.com","password":"rahasia123"}`))
		rec := httptest.NewRecorder()

		h.Daftar(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("mengharapkan 409, dapat %d", rec.Code)
		}
	})

	t.Run("error tak terduga menyembunyikan detail internal", func(t *testing.T) {
		h := BaruHandlerAutentikasi(&mockLayananAuth{
			fnDaftar: func(_ context.Context, _ model.PermintaanDaftar) (*model.ResponsPengguna, error) {
				return nil, errors.New("mysql dial tcp 127.0.0.1:3306 connection refused")
			},
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"name":"Budi","email":"budi@mail.com","password":"rahasia123"}`))
		rec := httptest.NewRecorder()

		h.Daftar(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("mengharapkan 500, dapat %d", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "mysql") {
			t.Fatalf("respons 500 membocorkan detail internal: %s", rec.Body.String())
		}
	})
}

func TestHandlerAutentikasi_Masuk(t *testing.T) {
	t.Run("sukses mengembalikan 200 beserta token", func(t *testing.T) {
		h := BaruHandlerAutentikasi(&mockLayananAuth{
			fnMasuk: func(_ context.Context, req model.PermintaanMasuk) (*model.ResponsMasuk, error) {
				return &model.ResponsMasuk{
					Token: "nilai-token-jwt",
					Pengguna: model.ResponsPengguna{
						ID:    1,
						Nama:  "Budi",
						Email: req.Email,
					},
				}, nil
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"budi@mail.com","password":"rahasia123"}`))
		rec := httptest.NewRecorder()
		h.Masuk(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("mengharapkan 200, dapat %d", rec.Code)
		}

		var body struct {
			Sukses bool `json:"success"`
			Data   struct {
				Token string `json:"token"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("gagal membaca respons: %v", err)
		}
		if !body.Sukses || body.Data.Token != "nilai-token-jwt" {
			t.Fatalf("payload respons tidak sesuai: %+v", body)
		}
	})

	t.Run("gagal autentikasi mengembalikan 401", func(t *testing.T) {
		h := BaruHandlerAutentikasi(&mockLayananAuth{
			fnMasuk: func(_ context.Context, _ model.PermintaanMasuk) (*model.ResponsMasuk, error) {
				return nil, service.ErrorTidakTerautentikasi("email atau password salah")
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"budi@mail.com","password":"salah"}`))
		rec := httptest.NewRecorder()
		h.Masuk(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("mengharapkan 401, dapat %d", rec.Code)
		}
	})
}
