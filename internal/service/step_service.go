package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"resepku/internal/model"
	"resepku/internal/repository"
)

// LayananLangkah mendefinisikan operasi bisnis untuk langkah memasak dalam suatu resep.
type LayananLangkah interface {
	AmbilBerdasarkanIDResep(ctx context.Context, idResep int64) ([]model.Langkah, error)
	Buat(ctx context.Context, idResep int64, idPengguna int64, req model.PermintaanBuatLangkah) (*model.Langkah, error)
	Perbarui(ctx context.Context, id int64, idPengguna int64, req model.PermintaanPerbaruiLangkah) (*model.Langkah, error)
	Hapus(ctx context.Context, id int64, idPengguna int64) error
}

type layananLangkah struct {
	repoLangkah repository.RepositoriLangkah
	repoResep   repository.RepositoriResep
}

// BaruLayananLangkah membuat LayananLangkah dengan repositori langkah dan repositori resep.
func BaruLayananLangkah(repoLangkah repository.RepositoriLangkah, repoResep repository.RepositoriResep) LayananLangkah {
	return &layananLangkah{
		repoLangkah: repoLangkah,
		repoResep:   repoResep,
	}
}

// AmbilBerdasarkanIDResep memvalidasi keberadaan resep lalu mengembalikan daftar langkah berurutan.
func (s *layananLangkah) AmbilBerdasarkanIDResep(ctx context.Context, idResep int64) ([]model.Langkah, error) {
	if idResep <= 0 {
		return nil, ErrorValidasi("id resep harus berupa bilangan bulat positif")
	}

	if _, err := cariResepAtau404(ctx, s.repoResep, idResep); err != nil {
		return nil, err
	}

	daftarLangkah, err := s.repoLangkah.AmbilBerdasarkanIDResep(ctx, idResep)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar langkah: %w", err)
	}
	if daftarLangkah == nil {
		daftarLangkah = make([]model.Langkah, 0)
	}

	return daftarLangkah, nil
}

// Buat memvalidasi input, kepemilikan resep (403), dan duplikasi nomor langkah (409) sebelum menambah langkah.
func (s *layananLangkah) Buat(ctx context.Context, idResep int64, idPengguna int64, req model.PermintaanBuatLangkah) (*model.Langkah, error) {
	if idPengguna <= 0 {
		return nil, ErrorTidakTerautentikasi("pengguna tidak terautentikasi")
	}
	if idResep <= 0 {
		return nil, ErrorValidasi("id resep harus berupa bilangan bulat positif")
	}

	instruksi, daftarError := validasiInputLangkah(req)
	if len(daftarError) > 0 {
		return nil, ErrorValidasi(daftarError...)
	}

	if _, err := cariResepMilikPenggunaDenganRepo(
		ctx,
		s.repoResep,
		idResep,
		idPengguna,
		"anda tidak memiliki izin untuk menambah langkah pada resep ini",
	); err != nil {
		return nil, err
	}

	langkah := &model.Langkah{
		IDResep:      idResep,
		NomorLangkah: req.NomorLangkah,
		Instruksi:    instruksi,
	}
	if err := s.repoLangkah.Buat(ctx, langkah); err != nil {
		if errors.Is(err, repository.ErrDuplikat) {
			return nil, ErrorKonflik("nomor langkah sudah digunakan pada resep ini")
		}
		if errors.Is(err, repository.ErrRelasiForeignKey) {
			return nil, ErrorTidakDitemukan("resep tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal menambah langkah: %w", err)
	}

	return langkah, nil
}

// Perbarui memvalidasi input, keberadaan langkah (404), kepemilikan resep (403), dan duplikasi nomor langkah (409).
func (s *layananLangkah) Perbarui(ctx context.Context, id int64, idPengguna int64, req model.PermintaanPerbaruiLangkah) (*model.Langkah, error) {
	if idPengguna <= 0 {
		return nil, ErrorTidakTerautentikasi("pengguna tidak terautentikasi")
	}
	if id <= 0 {
		return nil, ErrorValidasi("id harus berupa bilangan bulat positif")
	}

	instruksi, daftarError := validasiInputLangkah(req)
	if len(daftarError) > 0 {
		return nil, ErrorValidasi(daftarError...)
	}

	langkahAda, err := s.cariLangkahMilikPengguna(ctx, id, idPengguna, "anda tidak memiliki izin untuk mengubah langkah pada resep ini")
	if err != nil {
		return nil, err
	}

	langkahAda.NomorLangkah = req.NomorLangkah
	langkahAda.Instruksi = instruksi

	if err := s.repoLangkah.Perbarui(ctx, langkahAda); err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return nil, ErrorTidakDitemukan("langkah tidak ditemukan")
		}
		if errors.Is(err, repository.ErrDuplikat) {
			return nil, ErrorKonflik("nomor langkah sudah digunakan pada resep ini")
		}
		return nil, fmt.Errorf("gagal memperbarui langkah: %w", err)
	}

	return langkahAda, nil
}

// Hapus memastikan langkah ada (404) dan resepnya dimiliki pengguna saat ini (403) sebelum menghapus.
func (s *layananLangkah) Hapus(ctx context.Context, id int64, idPengguna int64) error {
	if idPengguna <= 0 {
		return ErrorTidakTerautentikasi("pengguna tidak terautentikasi")
	}
	if id <= 0 {
		return ErrorValidasi("id harus berupa bilangan bulat positif")
	}

	if _, err := s.cariLangkahMilikPengguna(ctx, id, idPengguna, "anda tidak memiliki izin untuk menghapus langkah pada resep ini"); err != nil {
		return err
	}

	if err := s.repoLangkah.Hapus(ctx, id); err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return ErrorTidakDitemukan("langkah tidak ditemukan")
		}
		return fmt.Errorf("gagal menghapus langkah: %w", err)
	}

	return nil
}

func (s *layananLangkah) cariLangkahMilikPengguna(ctx context.Context, id int64, idPengguna int64, pesanDilarang string) (*model.Langkah, error) {
	langkahAda, err := s.repoLangkah.AmbilBerdasarkanID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return nil, ErrorTidakDitemukan("langkah tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal mencari langkah: %w", err)
	}

	if _, err := cariResepMilikPenggunaDenganRepo(ctx, s.repoResep, langkahAda.IDResep, idPengguna, pesanDilarang); err != nil {
		return nil, err
	}

	return langkahAda, nil
}

func validasiInputLangkah(req model.PermintaanLangkah) (string, []string) {
	var daftarError []string

	if req.NomorLangkah <= 0 {
		daftarError = append(daftarError, "nomor langkah harus berupa bilangan bulat positif")
	}

	instruksi := strings.TrimSpace(req.Instruksi)
	if instruksi == "" {
		daftarError = append(daftarError, "instruksi langkah wajib diisi")
	}

	return instruksi, daftarError
}
