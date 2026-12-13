package service

import (
	"context"
	"math"
	"net/http"
	"strings"
	"testing"

	"resepku/internal/model"
	"resepku/internal/repository"
)

type mockRepoBahan struct {
	data      map[int64]model.Bahan
	urutan    []int64
	idBerikut int64
}

func baruMockRepoBahan() *mockRepoBahan {
	return &mockRepoBahan{
		data:      make(map[int64]model.Bahan),
		idBerikut: 1,
	}
}

func (m *mockRepoBahan) AmbilBerdasarkanIDResep(_ context.Context, idResep int64) ([]model.Bahan, error) {
	hasil := make([]model.Bahan, 0)
	for _, id := range m.urutan {
		if b, ada := m.data[id]; ada && b.IDResep == idResep {
			hasil = append(hasil, b)
		}
	}
	return hasil, nil
}

func (m *mockRepoBahan) AmbilBerdasarkanID(_ context.Context, id int64) (*model.Bahan, error) {
	b, ada := m.data[id]
	if !ada {
		return nil, repository.ErrTidakDitemukan
	}
	salinan := b
	return &salinan, nil
}

func (m *mockRepoBahan) Buat(_ context.Context, bahan *model.Bahan) error {
	bahan.ID = m.idBerikut
	m.idBerikut++
	m.data[bahan.ID] = *bahan
	m.urutan = append(m.urutan, bahan.ID)
	return nil
}

func (m *mockRepoBahan) Perbarui(_ context.Context, bahan *model.Bahan) error {
	ada, ok := m.data[bahan.ID]
	if !ok {
		return repository.ErrTidakDitemukan
	}
	ada.Nama = bahan.Nama
	ada.Jumlah = bahan.Jumlah
	ada.Satuan = bahan.Satuan
	m.data[bahan.ID] = ada
	*bahan = ada
	return nil
}

func (m *mockRepoBahan) Hapus(_ context.Context, id int64) error {
	if _, ok := m.data[id]; !ok {
		return repository.ErrTidakDitemukan
	}
	delete(m.data, id)
	return nil
}

func siapkanLayananBahanUji(t *testing.T) (LayananBahan, *mockRepoResep) {
	t.Helper()
	repoResep := baruMockRepoResep()
	_ = repoResep.Buat(context.Background(), &model.Resep{
		IDPengguna: 1,
		IDKategori: 1,
		Judul:      "Nasi Goreng",
		Porsi:      2,
		LamaMasak:  15,
	})
	return BaruLayananBahan(baruMockRepoBahan(), repoResep), repoResep
}

func TestLayananBahan_BuatDanAmbil(t *testing.T) {
	layanan, _ := siapkanLayananBahanUji(t)

	// Resep belum punya bahan -> slice kosong.
	awal, err := layanan.AmbilBerdasarkanIDResep(context.Background(), 1)
	if err != nil || len(awal) != 0 {
		t.Fatalf("mengharapkan daftar bahan kosong, dapat %+v, err=%v", awal, err)
	}

	// Resep tidak ada -> 404.
	_, err = layanan.AmbilBerdasarkanIDResep(context.Background(), 999)
	periksaKodeErrorAplikasi(t, err, http.StatusNotFound)

	// Bukan pemilik (ID 2) mencoba menambah bahan -> 403.
	_, err = layanan.Buat(context.Background(), 1, 2, model.PermintaanBuatBahan{
		Nama:   "Bawang Putih",
		Jumlah: 2,
		Satuan: "siung",
	})
	periksaKodeErrorAplikasi(t, err, http.StatusForbidden)

	// Pemilik (ID 1) berhasil menambah bahan.
	dibuat, err := layanan.Buat(context.Background(), 1, 1, model.PermintaanBuatBahan{
		Nama:   "  Tepung Terigu  ",
		Jumlah: 250.126,
		Satuan: "  gram  ",
	})
	if err != nil {
		t.Fatalf("gagal menambah bahan: %v", err)
	}
	if dibuat.ID != 1 || dibuat.IDResep != 1 || dibuat.Nama != "Tepung Terigu" || dibuat.Jumlah != 250.13 || dibuat.Satuan != "gram" {
		t.Fatalf("data bahan tidak sesuai: %+v", dibuat)
	}

	daftar, err := layanan.AmbilBerdasarkanIDResep(context.Background(), 1)
	if err != nil || len(daftar) != 1 || daftar[0].Nama != "Tepung Terigu" {
		t.Fatalf("daftar bahan tidak sesuai: %+v, err=%v", daftar, err)
	}
}

func TestLayananBahan_ValidasiInput(t *testing.T) {
	layanan, _ := siapkanLayananBahanUji(t)

	daftarKasus := []struct {
		nama string
		req  model.PermintaanBuatBahan
	}{
		{nama: "nama kosong", req: model.PermintaanBuatBahan{Nama: "  ", Jumlah: 100, Satuan: "gram"}},
		{nama: "nama melebihi 150 karakter", req: model.PermintaanBuatBahan{Nama: strings.Repeat("a", 151), Jumlah: 100, Satuan: "gram"}},
		{nama: "jumlah nol", req: model.PermintaanBuatBahan{Nama: "Garam", Jumlah: 0, Satuan: "gram"}},
		{nama: "jumlah negatif", req: model.PermintaanBuatBahan{Nama: "Garam", Jumlah: -5, Satuan: "gram"}},
		{nama: "jumlah terlalu kecil", req: model.PermintaanBuatBahan{Nama: "Garam", Jumlah: 0.001, Satuan: "gram"}},
		{nama: "jumlah melebihi batas decimal", req: model.PermintaanBuatBahan{Nama: "Garam", Jumlah: 100000000, Satuan: "gram"}},
		{nama: "jumlah NaN", req: model.PermintaanBuatBahan{Nama: "Garam", Jumlah: math.NaN(), Satuan: "gram"}},
		{nama: "satuan kosong", req: model.PermintaanBuatBahan{Nama: "Garam", Jumlah: 1, Satuan: "   "}},
		{nama: "satuan melebihi 30 karakter", req: model.PermintaanBuatBahan{Nama: "Garam", Jumlah: 1, Satuan: strings.Repeat("u", 31)}},
	}

	for _, kasus := range daftarKasus {
		t.Run(kasus.nama, func(t *testing.T) {
			_, err := layanan.Buat(context.Background(), 1, 1, kasus.req)
			periksaKodeErrorAplikasi(t, err, http.StatusBadRequest)
		})
	}
}

func TestLayananBahan_PerbaruiDanHapus_Kepemilikan(t *testing.T) {
	layanan, _ := siapkanLayananBahanUji(t)

	dibuat, err := layanan.Buat(context.Background(), 1, 1, model.PermintaanBuatBahan{
		Nama:   "Gula",
		Jumlah: 1,
		Satuan: "sdm",
	})
	if err != nil {
		t.Fatalf("buat bahan gagal: %v", err)
	}

	// Bukan pemilik -> 403 pada update & delete.
	_, err = layanan.Perbarui(context.Background(), dibuat.ID, 2, model.PermintaanPerbaruiBahan{
		Nama:   "Gula Merah",
		Jumlah: 2,
		Satuan: "sdm",
	})
	periksaKodeErrorAplikasi(t, err, http.StatusForbidden)

	err = layanan.Hapus(context.Background(), dibuat.ID, 2)
	periksaKodeErrorAplikasi(t, err, http.StatusForbidden)

	// Target tidak ada -> 404.
	_, err = layanan.Perbarui(context.Background(), 999, 1, model.PermintaanPerbaruiBahan{
		Nama:   "Gula",
		Jumlah: 1,
		Satuan: "sdm",
	})
	periksaKodeErrorAplikasi(t, err, http.StatusNotFound)

	// Pemilik berhasil memperbarui.
	diperbarui, err := layanan.Perbarui(context.Background(), dibuat.ID, 1, model.PermintaanPerbaruiBahan{
		Nama:   "Gula Pasir",
		Jumlah: 2.5,
		Satuan: "sdt",
	})
	if err != nil || diperbarui.Nama != "Gula Pasir" || diperbarui.Jumlah != 2.5 || diperbarui.Satuan != "sdt" {
		t.Fatalf("pemilik gagal memperbarui bahan: %+v, err=%v", diperbarui, err)
	}

	// Pemilik berhasil menghapus.
	if err := layanan.Hapus(context.Background(), dibuat.ID, 1); err != nil {
		t.Fatalf("pemilik gagal menghapus bahan: %v", err)
	}

	// Hapus ulang -> 404.
	err = layanan.Hapus(context.Background(), dibuat.ID, 1)
	periksaKodeErrorAplikasi(t, err, http.StatusNotFound)
}
