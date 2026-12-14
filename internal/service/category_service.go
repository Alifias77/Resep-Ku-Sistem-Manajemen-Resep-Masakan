package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"resepku/internal/model"
	"resepku/internal/repository"
)

const maksPanjangNamaKategori = 100

// LayananKategori mendefinisikan operasi bisnis untuk kategori resep.
type LayananKategori interface {
	AmbilSemua(ctx context.Context) ([]model.Kategori, error)
	AmbilBerdasarkanID(ctx context.Context, id int64) (*model.Kategori, error)
	Buat(ctx context.Context, req model.PermintaanBuatKategori) (*model.Kategori, error)
	Perbarui(ctx context.Context, id int64, req model.PermintaanPerbaruiKategori) (*model.Kategori, error)
	Hapus(ctx context.Context, id int64) error
}

type layananKategori struct {
	repoKategori repository.RepositoriKategori
}

// BaruLayananKategori membuat LayananKategori dengan repositori kategori.
func BaruLayananKategori(repoKategori repository.RepositoriKategori) LayananKategori {
	return &layananKategori{repoKategori: repoKategori}
}

// AmbilSemua mengembalikan seluruh kategori yang tersedia.
func (s *layananKategori) AmbilSemua(ctx context.Context) ([]model.Kategori, error) {
	daftarKategori, err := s.repoKategori.AmbilSemua(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar kategori: %w", err)
	}
	if daftarKategori == nil {
		daftarKategori = make([]model.Kategori, 0)
	}
	return daftarKategori, nil
}

// AmbilBerdasarkanID mengembalikan satu kategori atau error 404 jika tidak ditemukan.
func (s *layananKategori) AmbilBerdasarkanID(ctx context.Context, id int64) (*model.Kategori, error) {
	if id <= 0 {
		return nil, ErrorValidasi("id harus berupa bilangan bulat positif")
	}

	kategori, err := s.repoKategori.AmbilBerdasarkanID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return nil, ErrorTidakDitemukan("kategori tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal mengambil kategori berdasarkan id: %w", err)
	}
	return kategori, nil
}

// Buat memvalidasi dan menyimpan kategori baru yang namanya unik.
func (s *layananKategori) Buat(ctx context.Context, req model.PermintaanBuatKategori) (*model.Kategori, error) {
	nama, daftarError := normalisasiDanValidasiNamaKategori(req.Nama)
	if len(daftarError) > 0 {
		return nil, ErrorValidasi(daftarError...)
	}

	kategori := &model.Kategori{Nama: nama}
	if err := s.repoKategori.Buat(ctx, kategori); err != nil {
		if errors.Is(err, repository.ErrDuplikat) {
			return nil, ErrorKonflik("nama kategori sudah digunakan")
		}
		return nil, fmt.Errorf("gagal membuat kategori: %w", err)
	}

	return kategori, nil
}

// Perbarui memvalidasi dan memperbarui data kategori berdasarkan ID.
func (s *layananKategori) Perbarui(ctx context.Context, id int64, req model.PermintaanPerbaruiKategori) (*model.Kategori, error) {
	if id <= 0 {
		return nil, ErrorValidasi("id harus berupa bilangan bulat positif")
	}

	nama, daftarError := normalisasiDanValidasiNamaKategori(req.Nama)
	if len(daftarError) > 0 {
		return nil, ErrorValidasi(daftarError...)
	}

	kategoriAda, err := s.repoKategori.AmbilBerdasarkanID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return nil, ErrorTidakDitemukan("kategori tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal mencari kategori untuk diperbarui: %w", err)
	}

	kategoriAda.Nama = nama
	if err := s.repoKategori.Perbarui(ctx, kategoriAda); err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return nil, ErrorTidakDitemukan("kategori tidak ditemukan")
		}
		if errors.Is(err, repository.ErrDuplikat) {
			return nil, ErrorKonflik("nama kategori sudah digunakan")
		}
		return nil, fmt.Errorf("gagal memperbarui kategori: %w", err)
	}

	return kategoriAda, nil
}

// Hapus menghapus kategori berdasarkan ID dan memetakan error FK menjadi 409 Conflict.
func (s *layananKategori) Hapus(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrorValidasi("id harus berupa bilangan bulat positif")
	}

	if err := s.repoKategori.Hapus(ctx, id); err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return ErrorTidakDitemukan("kategori tidak ditemukan")
		}
		if errors.Is(err, repository.ErrRelasiForeignKey) {
			return ErrorKonflik("kategori masih digunakan oleh resep yang ada")
		}
		return fmt.Errorf("gagal menghapus kategori: %w", err)
	}

	return nil
}

func normalisasiDanValidasiNamaKategori(mentah string) (string, []string) {
	nama := strings.TrimSpace(mentah)
	if nama == "" {
		return "", []string{"nama kategori wajib diisi"}
	}
	if utf8.RuneCountInString(nama) > maksPanjangNamaKategori {
		return "", []string{fmt.Sprintf("nama kategori maksimal %d karakter", maksPanjangNamaKategori)}
	}
	return nama, nil
}
