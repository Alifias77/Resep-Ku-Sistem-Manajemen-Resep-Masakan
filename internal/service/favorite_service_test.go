package service

import (
	"context"
	"net/http"
	"testing"

	"resepku/internal/model"
	"resepku/internal/repository"
)

type mockRepoFavorit struct {
	data      map[int64]map[int64]bool
	urutan    []model.Favorit
	repoResep *mockRepoResep
	errBuat   error
}

func baruMockRepoFavorit(repoResep *mockRepoResep) *mockRepoFavorit {
	return &mockRepoFavorit{
		data:      make(map[int64]map[int64]bool),
		repoResep: repoResep,
	}
}

func (m *mockRepoFavorit) AmbilBerdasarkanIDPengguna(_ context.Context, idPengguna int64) ([]model.Resep, error) {
	favPengguna := m.data[idPengguna]
	daftar := make([]model.Resep, 0)
	for i := len(m.repoResep.urutan) - 1; i >= 0; i-- {
		idResep := m.repoResep.urutan[i]
		if !favPengguna[idResep] {
			continue
		}
		if resep, ada := m.repoResep.data[idResep]; ada {
			daftar = append(daftar, resep)
		}
	}
	return daftar, nil
}

func (m *mockRepoFavorit) Buat(_ context.Context, favorit *model.Favorit) error {
	if m.errBuat != nil {
		return m.errBuat
	}
	if m.data[favorit.IDPengguna] == nil {
		m.data[favorit.IDPengguna] = make(map[int64]bool)
	}
	if m.data[favorit.IDPengguna][favorit.IDResep] {
		return repository.ErrDuplikat
	}
	m.data[favorit.IDPengguna][favorit.IDResep] = true
	m.urutan = append(m.urutan, *favorit)
	return nil
}

func (m *mockRepoFavorit) Hapus(_ context.Context, idPengguna int64, idResep int64) error {
	favPengguna := m.data[idPengguna]
	if favPengguna == nil || !favPengguna[idResep] {
		return repository.ErrTidakDitemukan
	}
	delete(favPengguna, idResep)
	return nil
}

func siapkanLayananFavoritUji(t *testing.T) (LayananFavorit, *mockRepoFavorit, *mockRepoResep) {
	t.Helper()
	repoResep := baruMockRepoResep()
	_ = repoResep.Buat(context.Background(), &model.Resep{
		IDPengguna: 1,
		IDKategori: 1,
		Judul:      "Nasi Goreng",
		Porsi:      2,
		LamaMasak:  15,
	})
	_ = repoResep.Buat(context.Background(), &model.Resep{
		IDPengguna: 2,
		IDKategori: 1,
		Judul:      "Soto Ayam",
		Porsi:      3,
		LamaMasak:  30,
	})
	repoFavorit := baruMockRepoFavorit(repoResep)
	return BaruLayananFavorit(repoFavorit, repoResep), repoFavorit, repoResep
}

func TestLayananFavorit_AlurLengkap(t *testing.T) {
	layanan, repoFavorit, _ := siapkanLayananFavoritUji(t)

	// Awalnya daftar favorit pengguna kosong (slice kosong, bukan nil).
	awal, err := layanan.AmbilDaftar(context.Background(), 10)
	if err != nil || awal == nil || len(awal) != 0 {
		t.Fatalf("mengharapkan daftar favorit kosong, dapat %#v, err=%v", awal, err)
	}

	// Tambah favorit untuk resep milik pengguna lain diperbolehkan.
	fav, err := layanan.Tambah(context.Background(), 10, 2)
	if err != nil {
		t.Fatalf("gagal menambah favorit: %v", err)
	}
	if fav.IDPengguna != 10 || fav.IDResep != 2 {
		t.Fatalf("data favorit tidak sesuai: %+v", fav)
	}

	// Tambah favorit resep sendiri juga diperbolehkan.
	_, err = layanan.Tambah(context.Background(), 10, 1)
	if err != nil {
		t.Fatalf("gagal menambah favorit resep kedua: %v", err)
	}

	// Daftar favorit hanya menampilkan milik user 10, terurut ID resep menurun.
	daftar, err := layanan.AmbilDaftar(context.Background(), 10)
	if err != nil || len(daftar) != 2 || daftar[0].ID != 2 || daftar[1].ID != 1 {
		t.Fatalf("daftar favorit tidak sesuai: %+v, err=%v", daftar, err)
	}

	// Pengguna lain tetap memiliki daftar favorit terpisah.
	daftarLain, err := layanan.AmbilDaftar(context.Background(), 11)
	if err != nil || len(daftarLain) != 0 {
		t.Fatalf("mengharapkan favorit user lain kosong, dapat %+v, err=%v", daftarLain, err)
	}

	// Duplikasi favorit -> 409 Conflict.
	_, err = layanan.Tambah(context.Background(), 10, 2)
	periksaKodeErrorAplikasi(t, err, http.StatusConflict)

	// Hapus favorit berhasil.
	if err := layanan.Hapus(context.Background(), 10, 2); err != nil {
		t.Fatalf("gagal menghapus favorit: %v", err)
	}

	// Hapus ulang favorit yang sudah tidak ada -> 404 Not Found.
	err = layanan.Hapus(context.Background(), 10, 2)
	periksaKodeErrorAplikasi(t, err, http.StatusNotFound)

	// Daftar favorit sekarang hanya tersisa 1 resep.
	sisa, err := layanan.AmbilDaftar(context.Background(), 10)
	if err != nil || len(sisa) != 1 || sisa[0].ID != 1 {
		t.Fatalf("sisa favorit tidak sesuai: %+v, err=%v", sisa, err)
	}

	// Jika FK gagal padahal resep ada (akun user tidak ada di DB) -> 401.
	repoFavorit.errBuat = repository.ErrRelasiForeignKey
	_, err = layanan.Tambah(context.Background(), 10, 1)
	periksaKodeErrorAplikasi(t, err, http.StatusUnauthorized)
}

func TestLayananFavorit_ValidasiDanError(t *testing.T) {
	layanan, _, _ := siapkanLayananFavoritUji(t)

	// user_id <= 0 -> 401 pada semua operasi.
	_, err := layanan.AmbilDaftar(context.Background(), 0)
	periksaKodeErrorAplikasi(t, err, http.StatusUnauthorized)

	_, err = layanan.Tambah(context.Background(), 0, 1)
	periksaKodeErrorAplikasi(t, err, http.StatusUnauthorized)

	err = layanan.Hapus(context.Background(), 0, 1)
	periksaKodeErrorAplikasi(t, err, http.StatusUnauthorized)

	// idResep <= 0 -> 400 Bad Request.
	_, err = layanan.Tambah(context.Background(), 1, 0)
	periksaKodeErrorAplikasi(t, err, http.StatusBadRequest)

	err = layanan.Hapus(context.Background(), 1, -3)
	periksaKodeErrorAplikasi(t, err, http.StatusBadRequest)

	// Resep tidak ada -> 404 Not Found.
	_, err = layanan.Tambah(context.Background(), 1, 999)
	periksaKodeErrorAplikasi(t, err, http.StatusNotFound)

	err = layanan.Hapus(context.Background(), 1, 999)
	periksaKodeErrorAplikasi(t, err, http.StatusNotFound)
}
