package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Konfigurasi menyimpan seluruh pengaturan aplikasi dari variabel environment.
type Konfigurasi struct {
	PortAplikasi      string
	HostDB            string
	PortDB            string
	UserDB            string
	PasswordDB        string
	NamaDB            string
	SecretJWT         string
	MasaBerlakuJWTJam int
}

// Muat membaca variabel environment (opsional dari .env) dan memvalidasi nilai wajib.
func Muat() (*Konfigurasi, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("gagal memuat file .env: %w", err)
	}

	masaBerlakuJam, err := ambilEnvIntPositif("JWT_EXPIRES_HOURS", 24)
	if err != nil {
		return nil, err
	}

	cfg := &Konfigurasi{
		PortAplikasi:      ambilEnvAtauDefault("APP_PORT", "8080"),
		HostDB:            ambilEnvAtauDefault("DB_HOST", "127.0.0.1"),
		PortDB:            ambilEnvAtauDefault("DB_PORT", "3306"),
		UserDB:            strings.TrimSpace(os.Getenv("DB_USER")),
		PasswordDB:        os.Getenv("DB_PASSWORD"),
		NamaDB:            strings.TrimSpace(os.Getenv("DB_NAME")),
		SecretJWT:         strings.TrimSpace(os.Getenv("JWT_SECRET")),
		MasaBerlakuJWTJam: masaBerlakuJam,
	}

	if err := cfg.validasi(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (k *Konfigurasi) validasi() error {
	var kurang []string
	if k.UserDB == "" {
		kurang = append(kurang, "DB_USER")
	}
	if k.NamaDB == "" {
		kurang = append(kurang, "DB_NAME")
	}
	if k.SecretJWT == "" {
		kurang = append(kurang, "JWT_SECRET")
	}
	if len(kurang) > 0 {
		return fmt.Errorf("variabel environment wajib belum diisi: %s", strings.Join(kurang, ", "))
	}
	return nil
}

func ambilEnvAtauDefault(kunci, bawaan string) string {
	if nilai := strings.TrimSpace(os.Getenv(kunci)); nilai != "" {
		return nilai
	}
	return bawaan
}

func ambilEnvIntPositif(kunci string, bawaan int) (int, error) {
	mentah := strings.TrimSpace(os.Getenv(kunci))
	if mentah == "" {
		return bawaan, nil
	}
	nilai, err := strconv.Atoi(mentah)
	if err != nil || nilai <= 0 {
		return 0, fmt.Errorf("nilai %s tidak valid: harus berupa bilangan bulat positif", kunci)
	}
	return nilai, nil
}
