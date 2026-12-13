package service

import (
	"context"
	"errors"
	"fmt"

	"resepku/internal/model"
	"resepku/internal/repository"
)

// LayananFavorit mendefinisikan operasi bisnis untuk fitur resep favorit pengguna.
type LayananFavorit interface {
	AmbilDaftar(ctx context.Context, idPengguna int64) ([]model.Resep, error)
	Tambah(ctx context.Context, idPengguna int64, idResep int64) (*model.Favorit, error)
	Hapus(ctx context.Context, idPengguna int64, idResep int64) error
}

type layananFavorit struct {
	repoFavorit repository.RepositoriFavorit
	repoResep   repository.RepositoriResep
}

// BaruLayananFavorit membuat LayananFavorit dengan repositori favorit dan repositori resep.
func BaruLayananFavorit(repoFavorit repository.RepositoriFavorit, repoResep repository.RepositoriResep) LayananFavorit {
	return &layananFavorit{
		repoFavorit: repoFavorit,
		repoResep:   repoResep,
	}
}

// AmbilDaftar mengembalikan seluruh resep yang ada di daftar favorit pengguna saat ini.
func (s *layananFavorit) AmbilDaftar(ctx context.Context, idPengguna int64) ([]model.Resep, error) {
	if idPengguna <= 0 {
		return nil, ErrorTidakTerautentikasi("pengguna tidak terautentikasi")
	}

	daftarResep, err := s.repoFavorit.AmbilBerdasarkanIDPengguna(ctx, idPengguna)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar favorit: %w", err)
	}
	if daftarResep == nil {
		daftarResep = make([]model.Resep, 0)
	}

	return daftarResep, nil
}

// Tambah menambahkan resep ke daftar favorit pengguna setelah memvalidasi keberadaan resep dan duplikasi.
func (s *layananFavorit) Tambah(ctx context.Context, idPengguna int64, idResep int64) (*model.Favorit, error) {
	if err := s.validasiAksesResepFavorit(ctx, idPengguna, idResep); err != nil {
		return nil, err
	}

	favorit := &model.Favorit{
		IDPengguna: idPengguna,
		IDResep:    idResep,
	}
	if err := s.repoFavorit.Buat(ctx, favorit); err != nil {
		if errors.Is(err, repository.ErrDuplikat) {
			return nil, ErrorKonflik("resep sudah ada di daftar favorit")
		}
		if errors.Is(err, repository.ErrRelasiForeignKey) {
			if _, errResep := cariResepAtau404(ctx, s.repoResep, idResep); errResep != nil {
				return nil, errResep
			}
			return nil, ErrorTidakTerautentikasi("pengguna tidak terautentikasi")
		}
		return nil, fmt.Errorf("gagal menambahkan resep ke favorit: %w", err)
	}

	return favorit, nil
}

// Hapus menghapus resep dari daftar favorit pengguna dan mengembalikan 404 jika resep atau favorit tidak ada.
func (s *layananFavorit) Hapus(ctx context.Context, idPengguna int64, idResep int64) error {
	if err := s.validasiAksesResepFavorit(ctx, idPengguna, idResep); err != nil {
		return err
	}

	if err := s.repoFavorit.Hapus(ctx, idPengguna, idResep); err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return ErrorTidakDitemukan("resep tidak ditemukan di daftar favorit")
		}
		return fmt.Errorf("gagal menghapus resep dari favorit: %w", err)
	}

	return nil
}

func (s *layananFavorit) validasiAksesResepFavorit(ctx context.Context, idPengguna int64, idResep int64) error {
	if idPengguna <= 0 {
		return ErrorTidakTerautentikasi("pengguna tidak terautentikasi")
	}
	if idResep <= 0 {
		return ErrorValidasi("id resep harus berupa bilangan bulat positif")
	}
	if _, err := cariResepAtau404(ctx, s.repoResep, idResep); err != nil {
		return err
	}
	return nil
}
