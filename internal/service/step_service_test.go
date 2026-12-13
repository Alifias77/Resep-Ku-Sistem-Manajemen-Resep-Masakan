package service

import (
	"context"
	"net/http"
	"sort"
	"testing"

	"resepku/internal/model"
	"resepku/internal/repository"
)

type mockRepoLangkah struct {
	data      map[int64]model.Langkah
	idBerikut int64
}

func baruMockRepoLangkah() *mockRepoLangkah {
	return &mockRepoLangkah{
		data:      make(map[int64]model.Langkah),
		idBerikut: 1,
	}
}

func (m *mockRepoLangkah) AmbilBerdasarkanIDResep(_ context.Context, idResep int64) ([]model.Langkah, error) {
	hasil := make([]model.Langkah, 0)
	for _, l := range m.data {
		if l.IDResep == idResep {
			hasil = append(hasil, l)
		}
	}
	sort.Slice(hasil, func(i, j int) bool {
		if hasil[i].NomorLangkah == hasil[j].NomorLangkah {
			return hasil[i].ID < hasil[j].ID
		}
		return hasil[i].NomorLangkah < hasil[j].NomorLangkah
	})
	return hasil, nil
}

func (m *mockRepoLangkah) AmbilBerdasarkanID(_ context.Context, id int64) (*model.Langkah, error) {
	l, ada := m.data[id]
	if !ada {
		return nil, repository.ErrTidakDitemukan
	}
	salinan := l
	return &salinan, nil
}

func (m *mockRepoLangkah) Buat(_ context.Context, langkah *model.Langkah) error {
	for _, ada := range m.data {
		if ada.IDResep == langkah.IDResep && ada.NomorLangkah == langkah.NomorLangkah {
			return repository.ErrDuplikat
		}
	}
	langkah.ID = m.idBerikut
	m.idBerikut++
	m.data[langkah.ID] = *langkah
	return nil
}

func (m *mockRepoLangkah) Perbarui(_ context.Context, langkah *model.Langkah) error {
	ada, ok := m.data[langkah.ID]
	if !ok {
		return repository.ErrTidakDitemukan
	}
	for id, lain := range m.data {
		if id != langkah.ID && lain.IDResep == ada.IDResep && lain.NomorLangkah == langkah.NomorLangkah {
			return repository.ErrDuplikat
		}
	}
	ada.NomorLangkah = langkah.NomorLangkah
	ada.Instruksi = langkah.Instruksi
	m.data[langkah.ID] = ada
	*langkah = ada
	return nil
}

func (m *mockRepoLangkah) Hapus(_ context.Context, id int64) error {
	if _, ok := m.data[id]; !ok {
		return repository.ErrTidakDitemukan
	}
	delete(m.data, id)
	return nil
}

func siapkanLayananLangkahUji(t *testing.T) (LayananLangkah, *mockRepoResep) {
	t.Helper()
	repoResep := baruMockRepoResep()
	_ = repoResep.Buat(context.Background(), &model.Resep{
		IDPengguna: 1,
		IDKategori: 1,
		Judul:      "Soto Ayam",
		Porsi:      2,
		LamaMasak:  30,
	})
	_ = repoResep.Buat(context.Background(), &model.Resep{
		IDPengguna: 2,
		IDKategori: 1,
		Judul:      "Bakso",
		Porsi:      2,
		LamaMasak:  25,
	})
	return BaruLayananLangkah(baruMockRepoLangkah(), repoResep), repoResep
}

func TestLayananLangkah_BuatUrutanDanDuplikat(t *testing.T) {
	layanan, _ := siapkanLayananLangkahUji(t)

	// Resep tidak ada -> 404.
	_, err := layanan.AmbilBerdasarkanIDResep(context.Background(), 999)
	periksaKodeErrorAplikasi(t, err, http.StatusNotFound)

	// Bukan pemilik (ID 2) mencoba menambah langkah pada resep ID 1 -> 403.
	_, err = layanan.Buat(context.Background(), 1, 2, model.PermintaanBuatLangkah{
		NomorLangkah: 1,
		Instruksi:    "Panaskan minyak",
	})
	periksaKodeErrorAplikasi(t, err, http.StatusForbidden)

	// Tambah langkah nomor 2 lebih dulu, lalu langkah nomor 1.
	_, err = layanan.Buat(context.Background(), 1, 1, model.PermintaanBuatLangkah{
		NomorLangkah: 2,
		Instruksi:    "  Masukkan nasi dan aduk rata  ",
	})
	if err != nil {
		t.Fatalf("gagal menambah langkah 2: %v", err)
	}
	_, err = layanan.Buat(context.Background(), 1, 1, model.PermintaanBuatLangkah{
		NomorLangkah: 1,
		Instruksi:    "  Tumis bumbu halus  ",
	})
	if err != nil {
		t.Fatalf("gagal menambah langkah 1: %v", err)
	}

	// Daftar langkah harus terurut step_number menaik.
	daftar, err := layanan.AmbilBerdasarkanIDResep(context.Background(), 1)
	if err != nil || len(daftar) != 2 {
		t.Fatalf("daftar langkah tidak sesuai: %+v, err=%v", daftar, err)
	}
	if daftar[0].NomorLangkah != 1 || daftar[0].Instruksi != "Tumis bumbu halus" || daftar[1].NomorLangkah != 2 {
		t.Fatalf("urutan langkah tidak sesuai: %+v", daftar)
	}

	// Duplikasi step_number pada resep yang sama -> 409 Conflict.
	_, err = layanan.Buat(context.Background(), 1, 1, model.PermintaanBuatLangkah{
		NomorLangkah: 1,
		Instruksi:    "Langkah duplikat",
	})
	periksaKodeErrorAplikasi(t, err, http.StatusConflict)

	// step_number sama pada resep berbeda harus diperbolehkan.
	_, err = layanan.Buat(context.Background(), 2, 2, model.PermintaanBuatLangkah{
		NomorLangkah: 1,
		Instruksi:    "Rebus kaldu sapi",
	})
	if err != nil {
		t.Fatalf("step_number sama di resep berbeda seharusnya valid, dapat %v", err)
	}
}

func TestLayananLangkah_ValidasiInput(t *testing.T) {
	layanan, _ := siapkanLayananLangkahUji(t)

	daftarKasus := []struct {
		nama string
		req  model.PermintaanBuatLangkah
	}{
		{nama: "step_number nol", req: model.PermintaanBuatLangkah{NomorLangkah: 0, Instruksi: "Aduk"}},
		{nama: "step_number negatif", req: model.PermintaanBuatLangkah{NomorLangkah: -1, Instruksi: "Aduk"}},
		{nama: "instruksi kosong", req: model.PermintaanBuatLangkah{NomorLangkah: 1, Instruksi: "   "}},
	}

	for _, kasus := range daftarKasus {
		t.Run(kasus.nama, func(t *testing.T) {
			_, err := layanan.Buat(context.Background(), 1, 1, kasus.req)
			periksaKodeErrorAplikasi(t, err, http.StatusBadRequest)
		})
	}
}

func TestLayananLangkah_PerbaruiDanHapus_KepemilikanDanDuplikat(t *testing.T) {
	layanan, _ := siapkanLayananLangkahUji(t)

	l1, err := layanan.Buat(context.Background(), 1, 1, model.PermintaanBuatLangkah{
		NomorLangkah: 1,
		Instruksi:    "Didihkan air",
	})
	if err != nil {
		t.Fatalf("buat langkah 1 gagal: %v", err)
	}
	l2, err := layanan.Buat(context.Background(), 1, 1, model.PermintaanBuatLangkah{
		NomorLangkah: 2,
		Instruksi:    "Masukkan mie",
	})
	if err != nil {
		t.Fatalf("buat langkah 2 gagal: %v", err)
	}

	// Bukan pemilik (ID 2) -> 403 pada update & delete.
	_, err = layanan.Perbarui(context.Background(), l1.ID, 2, model.PermintaanPerbaruiLangkah{
		NomorLangkah: 1,
		Instruksi:    "Dibajak",
	})
	periksaKodeErrorAplikasi(t, err, http.StatusForbidden)

	err = layanan.Hapus(context.Background(), l1.ID, 2)
	periksaKodeErrorAplikasi(t, err, http.StatusForbidden)

	// Langkah tidak ada -> 404.
	_, err = layanan.Perbarui(context.Background(), 999, 1, model.PermintaanPerbaruiLangkah{
		NomorLangkah: 1,
		Instruksi:    "Gaib",
	})
	periksaKodeErrorAplikasi(t, err, http.StatusNotFound)

	// Mengubah langkah 2 menjadi step_number 1 yang sudah dipakai -> 409 Conflict.
	_, err = layanan.Perbarui(context.Background(), l2.ID, 1, model.PermintaanPerbaruiLangkah{
		NomorLangkah: 1,
		Instruksi:    "Tabrakan nomor",
	})
	periksaKodeErrorAplikasi(t, err, http.StatusConflict)

	// Pemilik memperbarui instruksi langkah 2 dengan step_number tetap -> 200.
	diperbarui, err := layanan.Perbarui(context.Background(), l2.ID, 1, model.PermintaanPerbaruiLangkah{
		NomorLangkah: 2,
		Instruksi:    "Masukkan mie dan telur",
	})
	if err != nil || diperbarui.Instruksi != "Masukkan mie dan telur" {
		t.Fatalf("gagal memperbarui langkah: %+v, err=%v", diperbarui, err)
	}

	// Pemilik menghapus langkah 2.
	if err := layanan.Hapus(context.Background(), l2.ID, 1); err != nil {
		t.Fatalf("gagal menghapus langkah: %v", err)
	}

	// Hapus ulang -> 404.
	err = layanan.Hapus(context.Background(), l2.ID, 1)
	periksaKodeErrorAplikasi(t, err, http.StatusNotFound)
}
