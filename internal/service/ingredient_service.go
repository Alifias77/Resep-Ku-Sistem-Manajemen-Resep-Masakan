package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"resepku/internal/model"
	"resepku/internal/repository"
)

const (
	maksPanjangNamaBahan   = 150
	maksPanjangSatuanBahan = 30
	maksJumlahBahan        = 99999999.99
)

// LayananBahan mendefinisikan operasi bisnis untuk bahan makanan dalam suatu resep.
type LayananBahan interface {
	AmbilBerdasarkanIDResep(ctx context.Context, idResep int64) ([]model.Bahan, error)
	Buat(ctx context.Context, idResep int64, idPengguna int64, req model.PermintaanBuatBahan) (*model.Bahan, error)
	Perbarui(ctx context.Context, id int64, idPengguna int64, req model.PermintaanPerbaruiBahan) (*model.Bahan, error)
	Hapus(ctx context.Context, id int64, idPengguna int64) error
}

type layananBahan struct {
	repoBahan repository.RepositoriBahan
	repoResep repository.RepositoriResep
}

// BaruLayananBahan membuat LayananBahan dengan repositori bahan dan repositori resep.
func BaruLayananBahan(repoBahan repository.RepositoriBahan, repoResep repository.RepositoriResep) LayananBahan {
	return &layananBahan{
		repoBahan: repoBahan,
		repoResep: repoResep,
	}
}

// AmbilBerdasarkanIDResep memvalidasi keberadaan resep lalu mengembalikan daftar bahannya.
func (s *layananBahan) AmbilBerdasarkanIDResep(ctx context.Context, idResep int64) ([]model.Bahan, error) {
	if idResep <= 0 {
		return nil, ErrorValidasi("id resep harus berupa bilangan bulat positif")
	}

	if _, err := cariResepAtau404(ctx, s.repoResep, idResep); err != nil {
		return nil, err
	}

	daftarBahan, err := s.repoBahan.AmbilBerdasarkanIDResep(ctx, idResep)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar bahan: %w", err)
	}
	if daftarBahan == nil {
		daftarBahan = make([]model.Bahan, 0)
	}

	return daftarBahan, nil
}

// Buat memvalidasi input dan kepemilikan resep (403) sebelum menambahkan bahan baru.
func (s *layananBahan) Buat(ctx context.Context, idResep int64, idPengguna int64, req model.PermintaanBuatBahan) (*model.Bahan, error) {
	if idPengguna <= 0 {
		return nil, ErrorTidakTerautentikasi("pengguna tidak terautentikasi")
	}
	if idResep <= 0 {
		return nil, ErrorValidasi("id resep harus berupa bilangan bulat positif")
	}

	nama, jumlah, satuan, daftarError := validasiInputBahan(req)
	if len(daftarError) > 0 {
		return nil, ErrorValidasi(daftarError...)
	}

	if _, err := cariResepMilikPenggunaDenganRepo(
		ctx,
		s.repoResep,
		idResep,
		idPengguna,
		"anda tidak memiliki izin untuk menambah bahan pada resep ini",
	); err != nil {
		return nil, err
	}

	bahan := &model.Bahan{
		IDResep: idResep,
		Nama:    nama,
		Jumlah:  jumlah,
		Satuan:  satuan,
	}
	if err := s.repoBahan.Buat(ctx, bahan); err != nil {
		if errors.Is(err, repository.ErrRelasiForeignKey) {
			return nil, ErrorTidakDitemukan("resep tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal menambah bahan: %w", err)
	}

	return bahan, nil
}

// Perbarui memvalidasi input, keberadaan bahan (404), dan kepemilikan resep (403) sebelum memperbarui bahan.
func (s *layananBahan) Perbarui(ctx context.Context, id int64, idPengguna int64, req model.PermintaanPerbaruiBahan) (*model.Bahan, error) {
	if idPengguna <= 0 {
		return nil, ErrorTidakTerautentikasi("pengguna tidak terautentikasi")
	}
	if id <= 0 {
		return nil, ErrorValidasi("id harus berupa bilangan bulat positif")
	}

	nama, jumlah, satuan, daftarError := validasiInputBahan(req)
	if len(daftarError) > 0 {
		return nil, ErrorValidasi(daftarError...)
	}

	bahanAda, err := s.cariBahanMilikPengguna(ctx, id, idPengguna, "anda tidak memiliki izin untuk mengubah bahan pada resep ini")
	if err != nil {
		return nil, err
	}

	bahanAda.Nama = nama
	bahanAda.Jumlah = jumlah
	bahanAda.Satuan = satuan

	if err := s.repoBahan.Perbarui(ctx, bahanAda); err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return nil, ErrorTidakDitemukan("bahan tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal memperbarui bahan: %w", err)
	}

	return bahanAda, nil
}

// Hapus memastikan bahan ada (404) dan resepnya dimiliki pengguna saat ini (403) sebelum menghapus.
func (s *layananBahan) Hapus(ctx context.Context, id int64, idPengguna int64) error {
	if idPengguna <= 0 {
		return ErrorTidakTerautentikasi("pengguna tidak terautentikasi")
	}
	if id <= 0 {
		return ErrorValidasi("id harus berupa bilangan bulat positif")
	}

	if _, err := s.cariBahanMilikPengguna(ctx, id, idPengguna, "anda tidak memiliki izin untuk menghapus bahan pada resep ini"); err != nil {
		return err
	}

	if err := s.repoBahan.Hapus(ctx, id); err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return ErrorTidakDitemukan("bahan tidak ditemukan")
		}
		return fmt.Errorf("gagal menghapus bahan: %w", err)
	}

	return nil
}

func (s *layananBahan) cariBahanMilikPengguna(ctx context.Context, id int64, idPengguna int64, pesanDilarang string) (*model.Bahan, error) {
	bahanAda, err := s.repoBahan.AmbilBerdasarkanID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return nil, ErrorTidakDitemukan("bahan tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal mencari bahan: %w", err)
	}

	if _, err := cariResepMilikPenggunaDenganRepo(ctx, s.repoResep, bahanAda.IDResep, idPengguna, pesanDilarang); err != nil {
		return nil, err
	}

	return bahanAda, nil
}

func validasiInputBahan(req model.PermintaanBahan) (string, float64, string, []string) {
	var daftarError []string

	nama := strings.TrimSpace(req.Nama)
	if nama == "" {
		daftarError = append(daftarError, "nama bahan wajib diisi")
	} else if utf8.RuneCountInString(nama) > maksPanjangNamaBahan {
		daftarError = append(daftarError, fmt.Sprintf("nama bahan maksimal %d karakter", maksPanjangNamaBahan))
	}

	jumlah := 0.0
	switch {
	case math.IsNaN(req.Jumlah) || math.IsInf(req.Jumlah, 0) || req.Jumlah <= 0:
		daftarError = append(daftarError, "jumlah bahan harus lebih dari 0")
	case req.Jumlah > maksJumlahBahan:
		daftarError = append(daftarError, fmt.Sprintf("jumlah bahan maksimal %.2f", maksJumlahBahan))
	default:
		jumlah = math.Round(req.Jumlah*100) / 100
		if jumlah < 0.01 {
			daftarError = append(daftarError, "jumlah bahan minimal 0.01")
		}
	}

	satuan := strings.TrimSpace(req.Satuan)
	if satuan == "" {
		daftarError = append(daftarError, "satuan bahan wajib diisi")
	} else if utf8.RuneCountInString(satuan) > maksPanjangSatuanBahan {
		daftarError = append(daftarError, fmt.Sprintf("satuan bahan maksimal %d karakter", maksPanjangSatuanBahan))
	}

	return nama, jumlah, satuan, daftarError
}
