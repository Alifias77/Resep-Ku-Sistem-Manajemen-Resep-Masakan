package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"resepku/internal/model"
	"resepku/internal/repository"
)

const (
	masaBerlakuJWTDefaultJam = 24
	panjangPasswordMinimal   = 6
	maksBytePassword         = 72
	maksPanjangNamaPengguna  = 100
	maksPanjangEmailPengguna = 150
)

// LayananAutentikasi mendefinisikan operasi bisnis untuk registrasi dan login.
type LayananAutentikasi interface {
	Daftar(ctx context.Context, req model.PermintaanDaftar) (*model.ResponsPengguna, error)
	Masuk(ctx context.Context, req model.PermintaanMasuk) (*model.ResponsMasuk, error)
}

type layananAutentikasi struct {
	repoPengguna repository.RepositoriPengguna
	secretJWT    string
	masaBerlaku  time.Duration
}

// BaruLayananAutentikasi membuat LayananAutentikasi dengan repositori dan pengaturan JWT.
func BaruLayananAutentikasi(repoPengguna repository.RepositoriPengguna, secretJWT string, masaBerlakuJam int) LayananAutentikasi {
	if masaBerlakuJam <= 0 {
		masaBerlakuJam = masaBerlakuJWTDefaultJam
	}
	return &layananAutentikasi{
		repoPengguna: repoPengguna,
		secretJWT:    secretJWT,
		masaBerlaku:  time.Duration(masaBerlakuJam) * time.Hour,
	}
}

// Daftar memvalidasi input, memeriksa keunikan email, mengenkripsi password dengan bcrypt, dan menyimpan pengguna.
func (s *layananAutentikasi) Daftar(ctx context.Context, req model.PermintaanDaftar) (*model.ResponsPengguna, error) {
	nama := strings.TrimSpace(req.Nama)
	email := normalisasiEmail(req.Email)

	if daftarError := validasiInputDaftar(nama, email, req.Password); len(daftarError) > 0 {
		return nil, ErrorValidasi(daftarError...)
	}

	penggunaAda, err := s.repoPengguna.CariBerdasarkanEmail(ctx, email)
	if err == nil && penggunaAda != nil {
		return nil, ErrorKonflik("email sudah terdaftar")
	}
	if err != nil && !errors.Is(err, repository.ErrTidakDitemukan) {
		return nil, fmt.Errorf("gagal memeriksa email terdaftar: %w", err)
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("gagal meng-hash password: %w", err)
	}

	pengguna := &model.Pengguna{
		Nama:     nama,
		Email:    email,
		Password: string(passwordHash),
	}
	if err := s.repoPengguna.Buat(ctx, pengguna); err != nil {
		if errors.Is(err, repository.ErrDuplikat) {
			return nil, ErrorKonflik("email sudah terdaftar")
		}
		return nil, fmt.Errorf("gagal menyimpan pengguna: %w", err)
	}

	respons := pengguna.KeRespons()
	return &respons, nil
}

// Masuk memverifikasi kredensial dengan bcrypt dan menerbitkan token JWT sesuai masa berlaku konfigurasi.
func (s *layananAutentikasi) Masuk(ctx context.Context, req model.PermintaanMasuk) (*model.ResponsMasuk, error) {
	email := normalisasiEmail(req.Email)

	if daftarError := validasiInputMasuk(email, req.Password); len(daftarError) > 0 {
		return nil, ErrorValidasi(daftarError...)
	}

	pengguna, err := s.repoPengguna.CariBerdasarkanEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return nil, ErrorTidakTerautentikasi("email atau password salah")
		}
		return nil, fmt.Errorf("gagal mencari pengguna untuk login: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(pengguna.Password), []byte(req.Password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) ||
			errors.Is(err, bcrypt.ErrHashTooShort) ||
			errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return nil, ErrorTidakTerautentikasi("email atau password salah")
		}
		return nil, fmt.Errorf("gagal memverifikasi password: %w", err)
	}

	token, err := s.buatToken(pengguna.ID)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat token jwt: %w", err)
	}

	return &model.ResponsMasuk{
		Token:    token,
		Pengguna: pengguna.KeRespons(),
	}, nil
}

func (s *layananAutentikasi) buatToken(idPengguna int64) (string, error) {
	sekarang := time.Now()
	klaim := model.KlaimJWT{
		IDPengguna: idPengguna,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(idPengguna, 10),
			IssuedAt:  jwt.NewNumericDate(sekarang),
			ExpiresAt: jwt.NewNumericDate(sekarang.Add(s.masaBerlaku)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, klaim)
	return token.SignedString([]byte(s.secretJWT))
}

func normalisasiEmail(email string) string {
	return strings.TrimSpace(strings.ToLower(email))
}

func validasiInputDaftar(nama, email, password string) []string {
	var daftarError []string

	if nama == "" {
		daftarError = append(daftarError, "nama wajib diisi")
	} else if utf8.RuneCountInString(nama) > maksPanjangNamaPengguna {
		daftarError = append(daftarError, fmt.Sprintf("nama maksimal %d karakter", maksPanjangNamaPengguna))
	}

	daftarError = append(daftarError, validasiFieldEmail(email)...)

	if strings.TrimSpace(password) == "" {
		daftarError = append(daftarError, "password wajib diisi")
	} else {
		if utf8.RuneCountInString(password) < panjangPasswordMinimal {
			daftarError = append(daftarError, fmt.Sprintf("password minimal %d karakter", panjangPasswordMinimal))
		}
		if len([]byte(password)) > maksBytePassword {
			daftarError = append(daftarError, fmt.Sprintf("password maksimal %d byte", maksBytePassword))
		}
	}

	return daftarError
}

func validasiInputMasuk(email, password string) []string {
	var daftarError []string

	daftarError = append(daftarError, validasiFieldEmail(email)...)

	if password == "" {
		daftarError = append(daftarError, "password wajib diisi")
	}

	return daftarError
}

func validasiFieldEmail(email string) []string {
	if email == "" {
		return []string{"email wajib diisi"}
	}
	if utf8.RuneCountInString(email) > maksPanjangEmailPengguna {
		return []string{fmt.Sprintf("email maksimal %d karakter", maksPanjangEmailPengguna)}
	}
	if !adalahEmailValid(email) {
		return []string{"format email tidak valid"}
	}
	return nil
}

func adalahEmailValid(email string) bool {
	if strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	alamat, err := mail.ParseAddress(email)
	if err != nil || alamat.Address != email {
		return false
	}
	posisiAt := strings.LastIndex(email, "@")
	if posisiAt <= 0 || posisiAt == len(email)-1 {
		return false
	}
	domain := email[posisiAt+1:]
	return strings.Contains(domain, ".") && !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}
