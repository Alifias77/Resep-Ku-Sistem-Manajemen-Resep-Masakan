package router

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"resepku/internal/config"
	"resepku/internal/model"
)

func buatTokenRouterUji(t *testing.T, secret string, idPengguna int64) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, model.KlaimJWT{
		IDPengguna: idPengguna,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("gagal membuat token uji: %v", err)
	}
	return signed
}

func TestRouter_ProteksiDanRegistrasiRuteFavorit(t *testing.T) {
	cfg := &config.Konfigurasi{
		SecretJWT:         "secret-router-uji",
		MasaBerlakuJWTJam: 24,
	}
	handlerRouter := Baru(nil, cfg)

	// Rute terproteksi menolak request tanpa token (401).
	ruteTerproteksi := []struct {
		metode string
		path   string
	}{
		{metode: http.MethodGet, path: "/api/v1/favorites"},
		{metode: http.MethodGet, path: "/api/v1/favorites/"},
		{metode: http.MethodPost, path: "/api/v1/recipes/1/favorite"},
		{metode: http.MethodDelete, path: "/api/v1/recipes/1/favorite"},
		{metode: http.MethodGet, path: "/api/v1/recipes/1"},
	}

	for _, tc := range ruteTerproteksi {
		req := httptest.NewRequest(tc.metode, tc.path, nil)
		rec := httptest.NewRecorder()
		handlerRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s tanpa token mengharapkan 401, dapat %d", tc.metode, tc.path, rec.Code)
		}
	}

	// Dengan token valid, rute favorites terdaftar dan memvalidasi parameter (400, bukan 404/405).
	token := buatTokenRouterUji(t, cfg.SecretJWT, 1)
	ruteParameterTidakValid := []struct {
		metode string
		path   string
	}{
		{metode: http.MethodPost, path: "/api/v1/recipes/abc/favorite"},
		{metode: http.MethodDelete, path: "/api/v1/recipes/abc/favorite"},
		{metode: http.MethodGet, path: "/api/v1/recipes/abc"},
	}

	for _, tc := range ruteParameterTidakValid {
		req := httptest.NewRequest(tc.metode, tc.path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		handlerRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s %s dengan token valid mengharapkan 400, dapat %d (%s)", tc.metode, tc.path, rec.Code, rec.Body.String())
		}
	}
}
