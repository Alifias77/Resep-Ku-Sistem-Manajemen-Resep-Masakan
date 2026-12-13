package model

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Pengguna merepresentasikan entitas pengguna terdaftar di database.
type Pengguna struct {
	ID         int64     `json:"id"`
	Nama       string    `json:"name"`
	Email      string    `json:"email"`
	Password   string    `json:"-"`
	DibuatPada time.Time `json:"created_at"`
}

// PermintaanDaftar merepresentasikan payload JSON untuk POST /api/v1/auth/register.
type PermintaanDaftar struct {
	Nama     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// PermintaanMasuk merepresentasikan payload JSON untuk POST /api/v1/auth/login.
type PermintaanMasuk struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// ResponsPengguna merepresentasikan data publik pengguna pada respons API tanpa field password.
type ResponsPengguna struct {
	ID         int64     `json:"id"`
	Nama       string    `json:"name"`
	Email      string    `json:"email"`
	DibuatPada time.Time `json:"created_at"`
}

// KeRespons mengubah entitas Pengguna menjadi DTO ResponsPengguna yang aman.
func (p Pengguna) KeRespons() ResponsPengguna {
	return ResponsPengguna{
		ID:         p.ID,
		Nama:       p.Nama,
		Email:      p.Email,
		DibuatPada: p.DibuatPada,
	}
}

// ResponsMasuk merepresentasikan payload respons untuk POST /api/v1/auth/login.
type ResponsMasuk struct {
	Token    string          `json:"token"`
	Pengguna ResponsPengguna `json:"user"`
}

// KlaimJWT menyimpan klaim khusus yang disematkan di dalam token JWT ResepKu.
type KlaimJWT struct {
	IDPengguna int64 `json:"user_id"`
	jwt.RegisteredClaims
}
