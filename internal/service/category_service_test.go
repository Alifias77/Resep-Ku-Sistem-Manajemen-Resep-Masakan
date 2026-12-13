package service

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"resepku/internal/model"
	"resepku/internal/repository"
)

type mockRepoKategori struct {
	data      map[int64]model.Kategori
	urutan    []int64
	idBerikut int64
	errHapus  error
}

func baruMockRepoKategori() *mockRepoKategori {
	return &mockRepoKategori{
		data:      make(map[int64]model.Kategori),
		idBerikut: 1,
	}
}

func (m *mockRepoKategori) AmbilSemua(_ context.Context) ([]model.Kategori, error) {
	hasil := make([]model.Kategori, 0, len(m.urutan))
	for _, id := range m.urutan {
		if k, ada := m.data[id]; ada {
			hasil = append(hasil, k)
		}
	}
	return hasil, nil
}

func (m *mockRepoKategori) AmbilBerdasarkanID(_ context.Context, id int64) (*model.Kategori, error) {
	k, ada := m.data[id]
	if !ada {
		return nil, repository.ErrTidakDitemukan
	}
	salinan := k
	return &salinan, nil
}

func (m *mockRepoKategori) Buat(_ context.Context, kategori *model.Kategori) error {
	for _, ada := range m.data {
		if strings.EqualFold(ada.Nama, kategori.Nama) {
			return repository.ErrDuplikat
		}
	}
	kategori.ID = m.idBerikut
	m.idBerikut++
	kategori.DibuatPada = time.Now().UTC()
	m.data[kategori.ID] = *kategori
	m.urutan = append(m.urutan, kategori.ID)
	return nil
}

func (m *mockRepoKategori) Perbarui(_ context.Context, kategori *model.Kategori) error {
	ada, ok := m.data[kategori.ID]
	if !ok {
		return repository.ErrTidakDitemukan
	}
	for id, lain := range m.data {
		if id != kategori.ID && strings.EqualFold(lain.Nama, kategori.Nama) {
			return repository.ErrDuplikat
		}
	}
	ada.Nama = kategori.Nama
	m.data[kategori.ID] = ada
	*kategori = ada
	return nil
}

func (m *mockRepoKategori) Hapus(_ context.Context, id int64) error {
	if m.errHapus != nil {
		return m.errHapus
	}
	if _, ok := m.data[id]; !ok {
		return repository.ErrTidakDitemukan
	}
	delete(m.data, id)
	return nil
}

func TestLayananKategori_BuatDanDuplikat(t *testing.T) {
	repo := baruMockRepoKategori()
	layanan := BaruLayananKategori(repo)

	dibuat, err := layanan.Buat(context.Background(), model.PermintaanBuatKategori{Nama: "  Sarapan  "})
	if err != nil {
		t.Fatalf("tidak mengharapkan error, dapat %v", err)
	}
	if dibuat.ID != 1 || dibuat.Nama != "Sarapan" {
		t.Fatalf("kategori tidak sesuai: %+v", dibuat)
	}

	_, err = layanan.Buat(context.Background(), model.PermintaanBuatKategori{Nama: "sarapan"})
	var errAplikasi *ErrorAplikasi
	if !errors.As(err, &errAplikasi) || errAplikasi.KodeStatus != http.StatusConflict {
		t.Fatalf("mengharapkan 409 Conflict, dapat %v", err)
	}
}

func TestLayananKategori_ValidasiBuat(t *testing.T) {
	daftarKasus := []struct {
		nama string
		req  model.PermintaanBuatKategori
	}{
		{nama: "nama kosong", req: model.PermintaanBuatKategori{Nama: ""}},
		{nama: "hanya spasi", req: model.PermintaanBuatKategori{Nama: "   "}},
		{nama: "melebihi batas panjang", req: model.PermintaanBuatKategori{Nama: strings.Repeat("a", 101)}},
	}

	for _, kasus := range daftarKasus {
		t.Run(kasus.nama, func(t *testing.T) {
			layanan := BaruLayananKategori(baruMockRepoKategori())
			_, err := layanan.Buat(context.Background(), kasus.req)
			var errAplikasi *ErrorAplikasi
			if !errors.As(err, &errAplikasi) || errAplikasi.KodeStatus != http.StatusBadRequest {
				t.Fatalf("mengharapkan 400 Bad Request, dapat %v", err)
			}
		})
	}
}

func TestLayananKategori_AmbilSemuaDanByID(t *testing.T) {
	repo := baruMockRepoKategori()
	layanan := BaruLayananKategori(repo)

	daftar, err := layanan.AmbilSemua(context.Background())
	if err != nil {
		t.Fatalf("mengharapkan daftar kosong tanpa error, dapat %v", err)
	}
	if len(daftar) != 0 {
		t.Fatalf("mengharapkan 0 kategori, dapat %d", len(daftar))
	}

	_, err = layanan.Buat(context.Background(), model.PermintaanBuatKategori{Nama: "Dessert"})
	if err != nil {
		t.Fatalf("buat kategori gagal: %v", err)
	}

	didapat, err := layanan.AmbilBerdasarkanID(context.Background(), 1)
	if err != nil || didapat.Nama != "Dessert" {
		t.Fatalf("mengharapkan Dessert, dapat %+v, err=%v", didapat, err)
	}

	_, err = layanan.AmbilBerdasarkanID(context.Background(), 999)
	var errAplikasi *ErrorAplikasi
	if !errors.As(err, &errAplikasi) || errAplikasi.KodeStatus != http.StatusNotFound {
		t.Fatalf("mengharapkan 404 Not Found, dapat %v", err)
	}
}

func TestLayananKategori_Perbarui(t *testing.T) {
	repo := baruMockRepoKategori()
	layanan := BaruLayananKategori(repo)

	_, _ = layanan.Buat(context.Background(), model.PermintaanBuatKategori{Nama: "Sarapan"})
	_, _ = layanan.Buat(context.Background(), model.PermintaanBuatKategori{Nama: "Minuman"})

	diperbarui, err := layanan.Perbarui(context.Background(), 1, model.PermintaanPerbaruiKategori{Nama: "Sarapan Pagi"})
	if err != nil || diperbarui.Nama != "Sarapan Pagi" {
		t.Fatalf("mengharapkan nama diperbarui, dapat %+v, err=%v", diperbarui, err)
	}

	// Memperbarui dengan nama yang sama tetap harus berhasil.
	sama, err := layanan.Perbarui(context.Background(), 1, model.PermintaanPerbaruiKategori{Nama: "Sarapan Pagi"})
	if err != nil || sama.Nama != "Sarapan Pagi" {
		t.Fatalf("mengharapkan pembaruan nama sama berhasil, dapat %+v, err=%v", sama, err)
	}

	// Mengubah ke nama kategori lain harus mengembalikan 409.
	_, err = layanan.Perbarui(context.Background(), 1, model.PermintaanPerbaruiKategori{Nama: "minuman"})
	var errAplikasi *ErrorAplikasi
	if !errors.As(err, &errAplikasi) || errAplikasi.KodeStatus != http.StatusConflict {
		t.Fatalf("mengharapkan 409 Conflict, dapat %v", err)
	}

	// Kategori tidak ditemukan harus mengembalikan 404.
	_, err = layanan.Perbarui(context.Background(), 99, model.PermintaanPerbaruiKategori{Nama: "Makan Malam"})
	if !errors.As(err, &errAplikasi) || errAplikasi.KodeStatus != http.StatusNotFound {
		t.Fatalf("mengharapkan 404 Not Found, dapat %v", err)
	}
}

func TestLayananKategori_Hapus(t *testing.T) {
	repo := baruMockRepoKategori()
	layanan := BaruLayananKategori(repo)

	_, _ = layanan.Buat(context.Background(), model.PermintaanBuatKategori{Nama: "Dessert"})

	if err := layanan.Hapus(context.Background(), 1); err != nil {
		t.Fatalf("mengharapkan hapus berhasil, dapat %v", err)
	}

	err := layanan.Hapus(context.Background(), 1)
	var errAplikasi *ErrorAplikasi
	if !errors.As(err, &errAplikasi) || errAplikasi.KodeStatus != http.StatusNotFound {
		t.Fatalf("mengharapkan 404 setelah dihapus, dapat %v", err)
	}

	repo.errHapus = repository.ErrRelasiForeignKey
	err = layanan.Hapus(context.Background(), 2)
	if !errors.As(err, &errAplikasi) || errAplikasi.KodeStatus != http.StatusConflict {
		t.Fatalf("mengharapkan 409 Conflict saat masih terkait FK, dapat %v", err)
	}
}
