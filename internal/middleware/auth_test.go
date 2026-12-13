package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"resepku/internal/model"
	"resepku/internal/response"
)

func buatTokenUji(t *testing.T, secret string, klaim model.KlaimJWT) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, klaim)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("gagal menandatangani token uji: %v", err)
	}
	return signed
}

func TestMiddlewareAutentikasi(t *testing.T) {
	const secret = "kunci-middleware-uji"

	handlerTerproteksi := Autentikasi(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idPengguna, ok := AmbilIDPenggunaDariContext(r.Context())
		if !ok {
			t.Fatal("mengharapkan user_id tersedia di context")
		}
		response.Sukses(w, http.StatusOK, "ok", map[string]int64{"user_id": idPengguna})
	}))

	tokenValid := buatTokenUji(t, secret, model.KlaimJWT{
		IDPengguna: 42,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})

	tokenKedaluwarsa := buatTokenUji(t, secret, model.KlaimJWT{
		IDPengguna: 42,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	})

	tokenTanpaExp := buatTokenUji(t, secret, model.KlaimJWT{
		IDPengguna: 42,
	})

	tokenSecretSalah := buatTokenUji(t, "secret-berbeda", model.KlaimJWT{
		IDPengguna: 42,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})

	tokenIDNol := buatTokenUji(t, secret, model.KlaimJWT{
		IDPengguna: 0,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})

	daftarKasus := []struct {
		nama               string
		headerAuth         string
		kodeStatusHarapan  int
		idPenggunaHarapan  int64
	}{
		{
			nama:              "tanpa header authorization",
			headerAuth:        "",
			kodeStatusHarapan: http.StatusUnauthorized,
		},
		{
			nama:              "bukan skema bearer",
			headerAuth:        "Basic dXNlcjpwYXNz",
			kodeStatusHarapan: http.StatusUnauthorized,
		},
		{
			nama:              "token bearer kosong",
			headerAuth:        "Bearer   ",
			kodeStatusHarapan: http.StatusUnauthorized,
		},
		{
			nama:              "format token rusak",
			headerAuth:        "Bearer bukan.token.jwt",
			kodeStatusHarapan: http.StatusUnauthorized,
		},
		{
			nama:              "token sudah kedaluwarsa",
			headerAuth:        "Bearer " + tokenKedaluwarsa,
			kodeStatusHarapan: http.StatusUnauthorized,
		},
		{
			nama:              "token tanpa klaim exp",
			headerAuth:        "Bearer " + tokenTanpaExp,
			kodeStatusHarapan: http.StatusUnauthorized,
		},
		{
			nama:              "token dengan secret berbeda",
			headerAuth:        "Bearer " + tokenSecretSalah,
			kodeStatusHarapan: http.StatusUnauthorized,
		},
		{
			nama:              "token dengan user_id tidak valid",
			headerAuth:        "Bearer " + tokenIDNol,
			kodeStatusHarapan: http.StatusUnauthorized,
		},
		{
			nama:              "token bearer valid",
			headerAuth:        "Bearer " + tokenValid,
			kodeStatusHarapan: http.StatusOK,
			idPenggunaHarapan: 42,
		},
	}

	for _, kasus := range daftarKasus {
		t.Run(kasus.nama, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/terproteksi", nil)
			if kasus.headerAuth != "" {
				req.Header.Set("Authorization", kasus.headerAuth)
			}
			rec := httptest.NewRecorder()

			handlerTerproteksi.ServeHTTP(rec, req)

			if rec.Code != kasus.kodeStatusHarapan {
				t.Fatalf("mengharapkan status %d, dapat %d (body: %s)", kasus.kodeStatusHarapan, rec.Code, rec.Body.String())
			}

			if kasus.kodeStatusHarapan == http.StatusOK {
				var payload struct {
					Sukses bool             `json:"success"`
					Data   map[string]int64 `json:"data"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
					t.Fatalf("gagal membaca respons JSON: %v", err)
				}
				if !payload.Sukses || payload.Data["user_id"] != kasus.idPenggunaHarapan {
					t.Fatalf("payload tidak sesuai: %+v", payload)
				}
			} else {
				var payload response.PayloadGagal
				if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
					t.Fatalf("gagal membaca respons error: %v", err)
				}
				if payload.Sukses {
					t.Fatal("mengharapkan success=false pada respons 401")
				}
			}
		})
	}
}
