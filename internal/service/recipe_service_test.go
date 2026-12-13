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

type mockRepoResep struct {
	data      map[int64]model.Resep
	urutan    []int64
	idBerikut int64
	errBuat   error
}

func baruMockRepoResep() *mockRepoResep {
	return &mockRepoResep{
		data:      make(map[int64]model.Resep),
		idBerikut: 1,
	}
}

func (m *mockRepoResep) AmbilSemua(_ context.Context, filter model.FilterResep) ([]model.Resep, int64, error) {
	terfilter := make([]model.Resep, 0)
	for i := len(m.urutan) - 1; i >= 0; i-- {
		id := m.urutan[i]
		r, ada := m.data[id]
		if !ada {
			continue
		}
		if filter.IDKategori != nil && r.IDKategori != *filter.IDKategori {
			continue
		}
		terfilter = append(terfilter, r)
	}

	total := int64(len(terfilter))
	mulai := (filter.Halaman - 1) * filter.Batas
	if mulai >= len(terfilter) {
		return []model.Resep{}, total, nil
	}
	akhir := mulai + filter.Batas
	if akhir > len(terfilter) {
		akhir = len(terfilter)
	}
	return terfilter[mulai:akhir], total, nil
}

func (m *mockRepoResep) AmbilBerdasarkanID(_ context.Context, id int64) (*model.Resep, error) {
	r, ada := m.data[id]
	if !ada {
		return nil, repository.ErrTidakDitemukan
	}
	salinan := r
	return &salinan, nil
}

func (m *mockRepoResep) Buat(_ context.Context, resep *model.Resep) error {
	if m.errBuat != nil {
		return m.errBuat
	}
	sekarang := time.Now().UTC()
	resep.ID = m.idBerikut
	m.idBerikut++
	resep.DibuatPada = sekarang
	resep.DiubahPada = sekarang
	m.data[resep.ID] = *resep
	m.urutan = append(m.urutan, resep.ID)
	return nil
}

func (m *mockRepoResep) Perbarui(_ context.Context, resep *model.Resep) error {
	ada, ok := m.data[resep.ID]
	if !ok {
		return repository.ErrTidakDitemukan
	}
	ada.IDKategori = resep.IDKategori
	ada.Judul = resep.Judul
	ada.Deskripsi = resep.Deskripsi
	ada.Porsi = resep.Porsi
	ada.LamaMasak = resep.LamaMasak
	ada.DiubahPada = time.Now().UTC()
	m.data[resep.ID] = ada
	*resep = ada
	return nil
}

func (m *mockRepoResep) Hapus(_ context.Context, id int64) error {
	if _, ok := m.data[id]; !ok {
		return repository.ErrTidakDitemukan
	}
	delete(m.data, id)
	return nil
}

func ptrInt(v int) *int {
	return &v
}

func siapkanLayananResepUji(t *testing.T) (LayananResep, *mockRepoResep, *mockRepoKategori, *mockRepoBahan, *mockRepoLangkah) {
	t.Helper()
	repoResep := baruMockRepoResep()
	repoKategori := baruMockRepoKategori()
	repoBahan := baruMockRepoBahan()
	repoLangkah := baruMockRepoLangkah()
	_ = repoKategori.Buat(context.Background(), &model.Kategori{Nama: "Sarapan"})
	_ = repoKategori.Buat(context.Background(), &model.Kategori{Nama: "Minuman"})
	return BaruLayananResep(repoResep, repoKategori, repoBahan, repoLangkah), repoResep, repoKategori, repoBahan, repoLangkah
}

func periksaKodeErrorAplikasi(t *testing.T, err error, kodeHarapan int) {
	t.Helper()
	var errAplikasi *ErrorAplikasi
	if !errors.As(err, &errAplikasi) || errAplikasi.KodeStatus != kodeHarapan {
		t.Fatalf("mengharapkan kode status %d, dapat %v", kodeHarapan, err)
	}
}

func TestLayananResep_Buat(t *testing.T) {
	layanan, repoResep, _, _, _ := siapkanLayananResepUji(t)

	dibuat, err := layanan.Buat(context.Background(), 10, model.PermintaanBuatResep{
		IDKategori: 1,
		Judul:      "  Nasi Goreng Sederhana  ",
		Deskripsi:  "  Nasi goreng bumbu dapur  ",
		Porsi:      2,
		LamaMasak:  ptrInt(15),
	})
	if err != nil {
		t.Fatalf("tidak mengharapkan error, dapat %v", err)
	}
	if dibuat.ID != 1 || dibuat.IDPengguna != 10 || dibuat.Judul != "Nasi Goreng Sederhana" || dibuat.Deskripsi != "Nasi goreng bumbu dapur" {
		t.Fatalf("data resep tidak sesuai: %+v", dibuat)
	}

	// cook_time = 0 tetap valid (misalnya resep minuman/salad tanpa masak).
	minuman, err := layanan.Buat(context.Background(), 10, model.PermintaanBuatResep{
		IDKategori: 2,
		Judul:      "Es Jeruk",
		Porsi:      1,
		LamaMasak:  ptrInt(0),
	})
	if err != nil || minuman.LamaMasak != 0 {
		t.Fatalf("mengharapkan cook_time=0 valid, dapat %+v, err=%v", minuman, err)
	}

	// user_id <= 0 -> 401.
	_, err = layanan.Buat(context.Background(), 0, model.PermintaanBuatResep{
		IDKategori: 1,
		Judul:      "Resep Tanpa User",
		Porsi:      1,
		LamaMasak:  ptrInt(10),
	})
	periksaKodeErrorAplikasi(t, err, http.StatusUnauthorized)

	// Kategori tidak ada -> 404.
	_, err = layanan.Buat(context.Background(), 10, model.PermintaanBuatResep{
		IDKategori: 999,
		Judul:      "Resep Gagal",
		Porsi:      1,
		LamaMasak:  ptrInt(10),
	})
	periksaKodeErrorAplikasi(t, err, http.StatusNotFound)

	// Jika FK gagal padahal kategori ada (misalnya akun user sudah terhapus) -> 401.
	repoResep.errBuat = repository.ErrRelasiForeignKey
	_, err = layanan.Buat(context.Background(), 10, model.PermintaanBuatResep{
		IDKategori: 1,
		Judul:      "Resep FK User",
		Porsi:      1,
		LamaMasak:  ptrInt(10),
	})
	periksaKodeErrorAplikasi(t, err, http.StatusUnauthorized)
}

func TestLayananResep_Buat_ValidasiInput(t *testing.T) {
	layanan, _, _, _, _ := siapkanLayananResepUji(t)

	daftarKasus := []struct {
		nama string
		req  model.PermintaanBuatResep
	}{
		{
			nama: "judul kosong",
			req: model.PermintaanBuatResep{
				IDKategori: 1,
				Judul:      "   ",
				Porsi:      1,
				LamaMasak:  ptrInt(10),
			},
		},
		{
			nama: "judul melebihi 200 karakter",
			req: model.PermintaanBuatResep{
				IDKategori: 1,
				Judul:      strings.Repeat("a", 201),
				Porsi:      1,
				LamaMasak:  ptrInt(10),
			},
		},
		{
			nama: "category_id tidak valid",
			req: model.PermintaanBuatResep{
				IDKategori: 0,
				Judul:      "Soto",
				Porsi:      1,
				LamaMasak:  ptrInt(10),
			},
		},
		{
			nama: "porsi kurang dari 1",
			req: model.PermintaanBuatResep{
				IDKategori: 1,
				Judul:      "Soto",
				Porsi:      0,
				LamaMasak:  ptrInt(10),
			},
		},
		{
			nama: "waktu memasak tidak diisi",
			req: model.PermintaanBuatResep{
				IDKategori: 1,
				Judul:      "Soto",
				Porsi:      1,
				LamaMasak:  nil,
			},
		},
		{
			nama: "waktu memasak negatif",
			req: model.PermintaanBuatResep{
				IDKategori: 1,
				Judul:      "Soto",
				Porsi:      1,
				LamaMasak:  ptrInt(-1),
			},
		},
	}

	for _, kasus := range daftarKasus {
		t.Run(kasus.nama, func(t *testing.T) {
			_, err := layanan.Buat(context.Background(), 1, kasus.req)
			periksaKodeErrorAplikasi(t, err, http.StatusBadRequest)
		})
	}
}

func TestLayananResep_AmbilBerdasarkanID(t *testing.T) {
	layanan, _, _, repoBahan, repoLangkah := siapkanLayananResepUji(t)

	dibuat, err := layanan.Buat(context.Background(), 1, model.PermintaanBuatResep{
		IDKategori: 1,
		Judul:      "Soto Ayam",
		Porsi:      2,
		LamaMasak:  ptrInt(30),
	})
	if err != nil {
		t.Fatalf("buat resep gagal: %v", err)
	}

	// Resep tanpa bahan dan langkah tetap mengembalikan slice kosong (bukan nil).
	detailKosong, err := layanan.AmbilBerdasarkanID(context.Background(), dibuat.ID)
	if err != nil || detailKosong.Judul != "Soto Ayam" {
		t.Fatalf("detail resep tidak sesuai: %+v, err=%v", detailKosong, err)
	}
	if detailKosong.DaftarBahan == nil || len(detailKosong.DaftarBahan) != 0 {
		t.Fatalf("mengharapkan daftar bahan slice kosong, dapat %#v", detailKosong.DaftarBahan)
	}
	if detailKosong.DaftarLangkah == nil || len(detailKosong.DaftarLangkah) != 0 {
		t.Fatalf("mengharapkan daftar langkah slice kosong, dapat %#v", detailKosong.DaftarLangkah)
	}

	// Tambahkan bahan dan langkah dengan nomor tidak berurutan untuk menguji penggabungan terurut.
	_ = repoBahan.Buat(context.Background(), &model.Bahan{IDResep: dibuat.ID, Nama: "Ayam", Jumlah: 500, Satuan: "gram"})
	_ = repoBahan.Buat(context.Background(), &model.Bahan{IDResep: dibuat.ID, Nama: "Kunyit", Jumlah: 2, Satuan: "cm"})
	_ = repoLangkah.Buat(context.Background(), &model.Langkah{IDResep: dibuat.ID, NomorLangkah: 2, Instruksi: "Masukkan ayam"})
	_ = repoLangkah.Buat(context.Background(), &model.Langkah{IDResep: dibuat.ID, NomorLangkah: 1, Instruksi: "Tumis bumbu"})

	didapat, err := layanan.AmbilBerdasarkanID(context.Background(), dibuat.ID)
	if err != nil {
		t.Fatalf("ambil detail gabungan gagal: %v", err)
	}
	if len(didapat.DaftarBahan) != 2 || didapat.DaftarBahan[0].Nama != "Ayam" || didapat.DaftarBahan[1].Nama != "Kunyit" {
		t.Fatalf("daftar bahan tidak sesuai: %+v", didapat.DaftarBahan)
	}
	if len(didapat.DaftarLangkah) != 2 || didapat.DaftarLangkah[0].NomorLangkah != 1 || didapat.DaftarLangkah[1].NomorLangkah != 2 {
		t.Fatalf("urutan langkah tidak sesuai: %+v", didapat.DaftarLangkah)
	}

	_, err = layanan.AmbilBerdasarkanID(context.Background(), 0)
	periksaKodeErrorAplikasi(t, err, http.StatusBadRequest)

	_, err = layanan.AmbilBerdasarkanID(context.Background(), 999)
	periksaKodeErrorAplikasi(t, err, http.StatusNotFound)
}

func TestLayananResep_AmbilSemua_FilterDanPaginasi(t *testing.T) {
	layanan, _, _, _, _ := siapkanLayananResepUji(t)

	for i := 1; i <= 3; i++ {
		_, _ = layanan.Buat(context.Background(), 1, model.PermintaanBuatResep{
			IDKategori: 1,
			Judul:      "Resep Sarapan",
			Porsi:      2,
			LamaMasak:  ptrInt(10),
		})
	}
	_, _ = layanan.Buat(context.Background(), 1, model.PermintaanBuatResep{
		IDKategori: 2,
		Judul:      "Resep Minuman",
		Porsi:      1,
		LamaMasak:  ptrInt(0),
	})

	// Tanpa parameter -> default page=1, limit=10.
	semua, err := layanan.AmbilSemua(context.Background(), model.FilterResep{})
	if err != nil {
		t.Fatalf("ambil semua gagal: %v", err)
	}
	if len(semua.DaftarResep) != 4 || semua.Paginasi.Halaman != 1 || semua.Paginasi.Batas != 10 || semua.Paginasi.TotalHalaman != 1 {
		t.Fatalf("paginasi default tidak sesuai: %+v", semua)
	}

	// Filter kategori 1 + paginasi page=1&limit=2.
	idKat1 := int64(1)
	hasil, err := layanan.AmbilSemua(context.Background(), model.FilterResep{
		IDKategori: &idKat1,
		Halaman:    1,
		Batas:      2,
	})
	if err != nil {
		t.Fatalf("ambil daftar terfilter gagal: %v", err)
	}
	if len(hasil.DaftarResep) != 2 || hasil.Paginasi.TotalData != 3 || hasil.Paginasi.TotalHalaman != 2 {
		t.Fatalf("hasil paginasi tidak sesuai: %+v", hasil)
	}

	// Halaman di luar jangkauan -> slice kosong, bukan error.
	kosong, err := layanan.AmbilSemua(context.Background(), model.FilterResep{
		IDKategori: &idKat1,
		Halaman:    5,
		Batas:      2,
	})
	if err != nil || len(kosong.DaftarResep) != 0 || kosong.Paginasi.TotalData != 3 {
		t.Fatalf("halaman kosong tidak sesuai: %+v, err=%v", kosong, err)
	}

	// Limit > 100 -> 400.
	_, err = layanan.AmbilSemua(context.Background(), model.FilterResep{Batas: 101})
	periksaKodeErrorAplikasi(t, err, http.StatusBadRequest)
}

func TestLayananResep_PerbaruiDanHapus_Kepemilikan(t *testing.T) {
	layanan, _, _, _, _ := siapkanLayananResepUji(t)

	dibuat, err := layanan.Buat(context.Background(), 1, model.PermintaanBuatResep{
		IDKategori: 1,
		Judul:      "Bubur Ayam",
		Deskripsi:  "Bubur hangat",
		Porsi:      2,
		LamaMasak:  ptrInt(20),
	})
	if err != nil {
		t.Fatalf("buat resep gagal: %v", err)
	}

	// Pengguna lain (ID 2) tidak boleh mengubah resep milik ID 1 -> 403.
	_, err = layanan.Perbarui(context.Background(), dibuat.ID, 2, model.PermintaanPerbaruiResep{
		IDKategori: 1,
		Judul:      "Bubur Bajakan",
		Porsi:      1,
		LamaMasak:  ptrInt(5),
	})
	periksaKodeErrorAplikasi(t, err, http.StatusForbidden)

	// Pengguna lain (ID 2) tidak boleh menghapus resep milik ID 1 -> 403.
	err = layanan.Hapus(context.Background(), dibuat.ID, 2)
	periksaKodeErrorAplikasi(t, err, http.StatusForbidden)

	// Mengubah resep dengan kategori yang tidak ada -> 404.
	_, err = layanan.Perbarui(context.Background(), dibuat.ID, 1, model.PermintaanPerbaruiResep{
		IDKategori: 999,
		Judul:      "Bubur Spesial",
		Porsi:      3,
		LamaMasak:  ptrInt(25),
	})
	periksaKodeErrorAplikasi(t, err, http.StatusNotFound)

	// Mengubah resep yang tidak ada -> 404.
	_, err = layanan.Perbarui(context.Background(), 999, 1, model.PermintaanPerbaruiResep{
		IDKategori: 1,
		Judul:      "Bubur Gaib",
		Porsi:      1,
		LamaMasak:  ptrInt(10),
	})
	periksaKodeErrorAplikasi(t, err, http.StatusNotFound)

	// Pemilik (ID 1) berhasil memperbarui resep.
	diperbarui, err := layanan.Perbarui(context.Background(), dibuat.ID, 1, model.PermintaanPerbaruiResep{
		IDKategori: 2,
		Judul:      "Bubur Spesial",
		Deskripsi:  "Dengan topping ayam",
		Porsi:      3,
		LamaMasak:  ptrInt(25),
	})
	if err != nil || diperbarui.Judul != "Bubur Spesial" || diperbarui.IDKategori != 2 {
		t.Fatalf("pemilik gagal memperbarui resep: %+v, err=%v", diperbarui, err)
	}

	// Pemilik (ID 1) berhasil menghapus resep.
	if err := layanan.Hapus(context.Background(), dibuat.ID, 1); err != nil {
		t.Fatalf("pemilik gagal menghapus resep: %v", err)
	}

	// Menghapus ulang atau mengambil resep yang sudah terhapus -> 404.
	err = layanan.Hapus(context.Background(), dibuat.ID, 1)
	periksaKodeErrorAplikasi(t, err, http.StatusNotFound)

	_, err = layanan.AmbilBerdasarkanID(context.Background(), dibuat.ID)
	periksaKodeErrorAplikasi(t, err, http.StatusNotFound)
}
