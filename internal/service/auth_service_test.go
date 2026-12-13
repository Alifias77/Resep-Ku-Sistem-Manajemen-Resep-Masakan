package service

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"resepku/internal/model"
	"resepku/internal/repository"
)

type mockRepoPengguna struct {
	dataByEmail map[string]*model.Pengguna
	idBerikut   int64
	errBuat     error
	errCari     error
}

func baruMockRepoPengguna() *mockRepoPengguna {
	return &mockRepoPengguna{
		dataByEmail: make(map[string]*model.Pengguna),
		idBerikut:   1,
	}
}

func (m *mockRepoPengguna) Buat(_ context.Context, pengguna *model.Pengguna) error {
	if m.errBuat != nil {
		return m.errBuat
	}
	if _, ada := m.dataByEmail[pengguna.Email]; ada {
		return repository.ErrDuplikat
	}
	pengguna.ID = m.idBerikut
	m.idBerikut++
	pengguna.DibuatPada = time.Now().UTC()
	salinan := *pengguna
	m.dataByEmail[pengguna.Email] = &salinan
	return nil
}

func (m *mockRepoPengguna) CariBerdasarkanEmail(_ context.Context, email string) (*model.Pengguna, error) {
	if m.errCari != nil {
		return nil, m.errCari
	}
	p, ada := m.dataByEmail[email]
	if !ada {
		return nil, repository.ErrTidakDitemukan
	}
	salinan := *p
	return &salinan, nil
}

func TestLayananAutentikasi_Daftar_Sukses(t *testing.T) {
	repo := baruMockRepoPengguna()
	layanan := BaruLayananAutentikasi(repo, "rahasia-uji", 24)

	res, err := layanan.Daftar(context.Background(), model.PermintaanDaftar{
		Nama:     "  Budi Santoso  ",
		Email:    "  Budi@Mail.COM ",
		Password: "rahasia123",
	})
	if err != nil {
		t.Fatalf("tidak mengharapkan error, dapat %v", err)
	}
	if res.ID != 1 {
		t.Fatalf("mengharapkan ID 1, dapat %d", res.ID)
	}
	if res.Nama != "Budi Santoso" {
		t.Fatalf("mengharapkan nama rapi, dapat %q", res.Nama)
	}
	if res.Email != "budi@mail.com" {
		t.Fatalf("mengharapkan email ternormalisasi, dapat %q", res.Email)
	}

	tersimpan, err := repo.CariBerdasarkanEmail(context.Background(), "budi@mail.com")
	if err != nil {
		t.Fatalf("mengharapkan pengguna tersimpan di repo, dapat %v", err)
	}
	if tersimpan.Password == "rahasia123" {
		t.Fatal("password harus di-hash, bukan plaintext")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(tersimpan.Password), []byte("rahasia123")); err != nil {
		t.Fatalf("hash tersimpan tidak cocok dengan password asli: %v", err)
	}
}

func TestLayananAutentikasi_Daftar_ErrorValidasi(t *testing.T) {
	daftarKasus := []struct {
		nama string
		req  model.PermintaanDaftar
	}{
		{
			nama: "semua kosong",
			req:  model.PermintaanDaftar{},
		},
		{
			nama: "email tanpa titik",
			req: model.PermintaanDaftar{
				Nama:     "Budi",
				Email:    "budi@invalid",
				Password: "rahasia123",
			},
		},
		{
			nama: "email dengan nama tampilan",
			req: model.PermintaanDaftar{
				Nama:     "Budi",
				Email:    "Budi <budi@mail.com>",
				Password: "rahasia123",
			},
		},
		{
			nama: "password terlalu pendek",
			req: model.PermintaanDaftar{
				Nama:     "Budi",
				Email:    "budi@mail.com",
				Password: "12345",
			},
		},
		{
			nama: "password melebihi 72 byte",
			req: model.PermintaanDaftar{
				Nama:     "Budi",
				Email:    "budi@mail.com",
				Password: strings.Repeat("a", 73),
			},
		},
	}

	for _, kasus := range daftarKasus {
		t.Run(kasus.nama, func(t *testing.T) {
			layanan := BaruLayananAutentikasi(baruMockRepoPengguna(), "rahasia-uji", 24)
			_, err := layanan.Daftar(context.Background(), kasus.req)
			var errAplikasi *ErrorAplikasi
			if !errors.As(err, &errAplikasi) {
				t.Fatalf("mengharapkan *ErrorAplikasi, dapat %T (%v)", err, err)
			}
			if errAplikasi.KodeStatus != http.StatusBadRequest {
				t.Fatalf("mengharapkan 400, dapat %d", errAplikasi.KodeStatus)
			}
			if len(errAplikasi.DaftarError) == 0 {
				t.Fatal("mengharapkan daftar error validasi tidak kosong")
			}
		})
	}
}

func TestLayananAutentikasi_Daftar_EmailDuplikat(t *testing.T) {
	repo := baruMockRepoPengguna()
	layanan := BaruLayananAutentikasi(repo, "rahasia-uji", 24)

	_, err := layanan.Daftar(context.Background(), model.PermintaanDaftar{
		Nama:     "Budi",
		Email:    "budi@mail.com",
		Password: "rahasia123",
	})
	if err != nil {
		t.Fatalf("persiapan daftar gagal: %v", err)
	}

	_, err = layanan.Daftar(context.Background(), model.PermintaanDaftar{
		Nama:     "Budi 2",
		Email:    "BUDI@mail.com",
		Password: "rahasia123",
	})
	var errAplikasi *ErrorAplikasi
	if !errors.As(err, &errAplikasi) {
		t.Fatalf("mengharapkan *ErrorAplikasi, dapat %T (%v)", err, err)
	}
	if errAplikasi.KodeStatus != http.StatusConflict {
		t.Fatalf("mengharapkan 409 Conflict, dapat %d", errAplikasi.KodeStatus)
	}
}

func TestLayananAutentikasi_Masuk_SuksesDanKlaimJWT(t *testing.T) {
	repo := baruMockRepoPengguna()
	const secret = "kunci-rahasia-jwt-uji"
	layanan := BaruLayananAutentikasi(repo, secret, 24)

	terdaftar, err := layanan.Daftar(context.Background(), model.PermintaanDaftar{
		Nama:     "Budi",
		Email:    "budi@mail.com",
		Password: "rahasia123",
	})
	if err != nil {
		t.Fatalf("daftar gagal: %v", err)
	}

	hasilMasuk, err := layanan.Masuk(context.Background(), model.PermintaanMasuk{
		Email:    "BUDI@mail.com",
		Password: "rahasia123",
	})
	if err != nil {
		t.Fatalf("masuk gagal: %v", err)
	}
	if hasilMasuk.Token == "" {
		t.Fatal("mengharapkan token JWT tidak kosong")
	}
	if hasilMasuk.Pengguna.ID != terdaftar.ID || hasilMasuk.Pengguna.Email != terdaftar.Email {
		t.Fatalf("data pengguna tidak sesuai: %+v", hasilMasuk.Pengguna)
	}

	klaim := &model.KlaimJWT{}
	token, err := jwt.ParseWithClaims(hasilMasuk.Token, klaim, func(token *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		t.Fatalf("mengharapkan JWT valid, dapat err=%v", err)
	}
	if klaim.IDPengguna != terdaftar.ID {
		t.Fatalf("mengharapkan user_id %d, dapat %d", terdaftar.ID, klaim.IDPengguna)
	}
	if klaim.ExpiresAt == nil || klaim.IssuedAt == nil {
		t.Fatal("mengharapkan klaim IssuedAt dan ExpiresAt tersedia")
	}
	durasi := klaim.ExpiresAt.Time.Sub(klaim.IssuedAt.Time)
	if durasi != 24*time.Hour {
		t.Fatalf("mengharapkan masa berlaku 24 jam, dapat %v", durasi)
	}
}

func TestLayananAutentikasi_Masuk_KredensialSalah(t *testing.T) {
	repo := baruMockRepoPengguna()
	layanan := BaruLayananAutentikasi(repo, "rahasia", 24)

	_, err := layanan.Daftar(context.Background(), model.PermintaanDaftar{
		Nama:     "Budi",
		Email:    "budi@mail.com",
		Password: "rahasia123",
	})
	if err != nil {
		t.Fatalf("daftar gagal: %v", err)
	}

	daftarKasus := []struct {
		nama string
		req  model.PermintaanMasuk
	}{
		{
			nama: "email tidak terdaftar",
			req: model.PermintaanMasuk{
				Email:    "lain@mail.com",
				Password: "rahasia123",
			},
		},
		{
			nama: "password salah",
			req: model.PermintaanMasuk{
				Email:    "budi@mail.com",
				Password: "password-salah",
			},
		},
		{
			nama: "password terlalu panjang",
			req: model.PermintaanMasuk{
				Email:    "budi@mail.com",
				Password: strings.Repeat("x", 80),
			},
		},
	}

	for _, kasus := range daftarKasus {
		t.Run(kasus.nama, func(t *testing.T) {
			_, err := layanan.Masuk(context.Background(), kasus.req)
			var errAplikasi *ErrorAplikasi
			if !errors.As(err, &errAplikasi) {
				t.Fatalf("mengharapkan *ErrorAplikasi, dapat %T (%v)", err, err)
			}
			if errAplikasi.KodeStatus != http.StatusUnauthorized {
				t.Fatalf("mengharapkan 401 Unauthorized, dapat %d", errAplikasi.KodeStatus)
			}
		})
	}
}
