package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"resepku/internal/model"
	"resepku/internal/response"
)

type kunciContext string

const kunciIDPengguna kunciContext = "user_id"

// Autentikasi memvalidasi token JWT Bearer dan menyimpan user_id terautentikasi ke context permintaan.
func Autentikasi(secretJWT string) func(http.Handler) http.Handler {
	bytesSecret := []byte(secretJWT)

	return func(berikutnya http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			headerAuth := strings.TrimSpace(r.Header.Get("Authorization"))
			if headerAuth == "" {
				response.Gagal(w, http.StatusUnauthorized, "header Authorization tidak ditemukan")
				return
			}

			bagian := strings.SplitN(headerAuth, " ", 2)
			if len(bagian) != 2 || !strings.EqualFold(bagian[0], "Bearer") {
				response.Gagal(w, http.StatusUnauthorized, "format header Authorization tidak valid")
				return
			}

			teksToken := strings.TrimSpace(bagian[1])
			if teksToken == "" {
				response.Gagal(w, http.StatusUnauthorized, "token bearer tidak ditemukan")
				return
			}

			klaim := &model.KlaimJWT{}
			token, err := jwt.ParseWithClaims(
				teksToken,
				klaim,
				func(token *jwt.Token) (any, error) {
					if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
						return nil, fmt.Errorf("metode tanda tangan token tidak sesuai: %v", token.Header["alg"])
					}
					return bytesSecret, nil
				},
				jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
				jwt.WithExpirationRequired(),
			)
			if err != nil || !token.Valid || klaim.IDPengguna <= 0 {
				response.Gagal(w, http.StatusUnauthorized, "token tidak valid atau sudah kedaluwarsa")
				return
			}

			ctx := SimpanIDPenggunaKeContext(r.Context(), klaim.IDPengguna)
			berikutnya.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// SimpanIDPenggunaKeContext menyimpan ID pengguna yang terautentikasi ke dalam ctx.
func SimpanIDPenggunaKeContext(ctx context.Context, idPengguna int64) context.Context {
	return context.WithValue(ctx, kunciIDPengguna, idPengguna)
}

// AmbilIDPenggunaDariContext mengambil ID pengguna yang terautentikasi dari ctx.
func AmbilIDPenggunaDariContext(ctx context.Context) (int64, bool) {
	idPengguna, ok := ctx.Value(kunciIDPengguna).(int64)
	if !ok || idPengguna <= 0 {
		return 0, false
	}
	return idPengguna, true
}
