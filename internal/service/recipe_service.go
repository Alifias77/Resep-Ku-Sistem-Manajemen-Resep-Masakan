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

const (
	halamanDefault        = 1
	batasDefault          = 10
	batasMaksimal         = 100
	maksPanjangJudulResep = 200
)

// LayananResep mendefinisikan operasi bisnis untuk resep masakan.
type LayananResep interface {
	AmbilSemua(ctx context.Context, filter model.FilterResep) (*model.ResponsDaftarResep, error)
	AmbilBerdasarkanID(ctx context.Context, id int64) (*model.DetailResep, error)
	Buat(ctx context.Context, idPengguna int64, req model.PermintaanBuatResep) (*model.Resep, error)
	Perbarui(ctx context.Context, id int64, idPengguna int64, req model.PermintaanPerbaruiResep) (*model.Resep, error)
	Hapus(ctx context.Context, id int64, idPengguna int64) error
}

type layananResep struct {
	repoResep    repository.RepositoriResep
	repoKategori repository.RepositoriKategori
	repoBahan    repository.RepositoriBahan
	repoLangkah  repository.RepositoriLangkah
}

// BaruLayananResep membuat LayananResep dengan repositori resep, kategori, bahan, dan langkah.
func BaruLayananResep(
	repoResep repository.RepositoriResep,
	repoKategori repository.RepositoriKategori,
	repoBahan repository.RepositoriBahan,
	repoLangkah repository.RepositoriLangkah,
) LayananResep {
	return &layananResep{
		repoResep:    repoResep,
		repoKategori: repoKategori,
		repoBahan:    repoBahan,
		repoLangkah:  repoLangkah,
	}
}

// AmbilSemua mengembalikan daftar resep dengan filter opsional category_id serta metadata paginasi.
func (s *layananResep) AmbilSemua(ctx context.Context, filter model.FilterResep) (*model.ResponsDaftarResep, error) {
	filterSiap, daftarError := validasiDanNormalisasiFilterResep(filter)
	if len(daftarError) > 0 {
		return nil, ErrorValidasi(daftarError...)
	}

	daftarResep, total, err := s.repoResep.AmbilSemua(ctx, filterSiap)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar resep: %w", err)
	}
	if daftarResep == nil {
		daftarResep = make([]model.Resep, 0)
	}

	totalHalaman := 0
	if total > 0 {
		totalHalaman = int((total + int64(filterSiap.Batas) - 1) / int64(filterSiap.Batas))
	}

	return &model.ResponsDaftarResep{
		DaftarResep: daftarResep,
		Paginasi: model.InfoPaginasi{
			Halaman:      filterSiap.Halaman,
			Batas:        filterSiap.Batas,
			TotalData:    total,
			TotalHalaman: totalHalaman,
		},
	}, nil
}

// AmbilBerdasarkanID mengembalikan detail gabungan resep beserta daftar bahan dan langkah memasak.
func (s *layananResep) AmbilBerdasarkanID(ctx context.Context, id int64) (*model.DetailResep, error) {
	if id <= 0 {
		return nil, ErrorValidasi("id harus berupa bilangan bulat positif")
	}

	resep, err := cariResepAtau404(ctx, s.repoResep, id)
	if err != nil {
		return nil, err
	}

	daftarBahan, err := s.repoBahan.AmbilBerdasarkanIDResep(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar bahan resep: %w", err)
	}
	if daftarBahan == nil {
		daftarBahan = make([]model.Bahan, 0)
	}

	daftarLangkah, err := s.repoLangkah.AmbilBerdasarkanIDResep(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar langkah resep: %w", err)
	}
	if daftarLangkah == nil {
		daftarLangkah = make([]model.Langkah, 0)
	}

	return &model.DetailResep{
		Resep:         *resep,
		DaftarBahan:   daftarBahan,
		DaftarLangkah: daftarLangkah,
	}, nil
}

// Buat memvalidasi input, memeriksa keberadaan kategori, mengisi user_id dari JWT, lalu menyimpan resep.
func (s *layananResep) Buat(ctx context.Context, idPengguna int64, req model.PermintaanBuatResep) (*model.Resep, error) {
	if idPengguna <= 0 {
		return nil, ErrorTidakTerautentikasi("pengguna tidak terautentikasi")
	}

	judul, deskripsi, lamaMasak, daftarError := validasiInputResep(req)
	if len(daftarError) > 0 {
		return nil, ErrorValidasi(daftarError...)
	}

	if err := s.pastikanKategoriAda(ctx, req.IDKategori); err != nil {
		return nil, err
	}

	resep := &model.Resep{
		IDPengguna: idPengguna,
		IDKategori: req.IDKategori,
		Judul:      judul,
		Deskripsi:  deskripsi,
		Porsi:      req.Porsi,
		LamaMasak:  lamaMasak,
	}
	if err := s.repoResep.Buat(ctx, resep); err != nil {
		if errors.Is(err, repository.ErrRelasiForeignKey) {
			if errKat := s.pastikanKategoriAda(ctx, req.IDKategori); errKat != nil {
				return nil, errKat
			}
			return nil, ErrorTidakTerautentikasi("pengguna tidak terautentikasi")
		}
		return nil, fmt.Errorf("gagal membuat resep: %w", err)
	}

	return resep, nil
}

// Perbarui memvalidasi input, kepemilikan resep (403), keberadaan kategori, lalu memperbarui resep.
func (s *layananResep) Perbarui(ctx context.Context, id int64, idPengguna int64, req model.PermintaanPerbaruiResep) (*model.Resep, error) {
	if idPengguna <= 0 {
		return nil, ErrorTidakTerautentikasi("pengguna tidak terautentikasi")
	}
	if id <= 0 {
		return nil, ErrorValidasi("id harus berupa bilangan bulat positif")
	}

	judul, deskripsi, lamaMasak, daftarError := validasiInputResep(req)
	if len(daftarError) > 0 {
		return nil, ErrorValidasi(daftarError...)
	}

	resepAda, err := s.cariResepMilikPengguna(ctx, id, idPengguna, "anda tidak memiliki izin untuk mengubah resep ini")
	if err != nil {
		return nil, err
	}

	if err := s.pastikanKategoriAda(ctx, req.IDKategori); err != nil {
		return nil, err
	}

	resepAda.IDKategori = req.IDKategori
	resepAda.Judul = judul
	resepAda.Deskripsi = deskripsi
	resepAda.Porsi = req.Porsi
	resepAda.LamaMasak = lamaMasak

	if err := s.repoResep.Perbarui(ctx, resepAda); err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return nil, ErrorTidakDitemukan("resep tidak ditemukan")
		}
		if errors.Is(err, repository.ErrRelasiForeignKey) {
			return nil, ErrorTidakDitemukan("kategori tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal memperbarui resep: %w", err)
	}

	return resepAda, nil
}

// Hapus memastikan resep ada dan dimiliki pengguna saat ini (403 jika bukan pemilik) sebelum menghapus.
func (s *layananResep) Hapus(ctx context.Context, id int64, idPengguna int64) error {
	if idPengguna <= 0 {
		return ErrorTidakTerautentikasi("pengguna tidak terautentikasi")
	}
	if id <= 0 {
		return ErrorValidasi("id harus berupa bilangan bulat positif")
	}

	if _, err := s.cariResepMilikPengguna(ctx, id, idPengguna, "anda tidak memiliki izin untuk menghapus resep ini"); err != nil {
		return err
	}

	if err := s.repoResep.Hapus(ctx, id); err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return ErrorTidakDitemukan("resep tidak ditemukan")
		}
		return fmt.Errorf("gagal menghapus resep: %w", err)
	}

	return nil
}

func (s *layananResep) cariResepMilikPengguna(ctx context.Context, id int64, idPengguna int64, pesanDilarang string) (*model.Resep, error) {
	return cariResepMilikPenggunaDenganRepo(ctx, s.repoResep, id, idPengguna, pesanDilarang)
}

func cariResepAtau404(ctx context.Context, repoResep repository.RepositoriResep, id int64) (*model.Resep, error) {
	resepAda, err := repoResep.AmbilBerdasarkanID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return nil, ErrorTidakDitemukan("resep tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal mencari resep: %w", err)
	}
	return resepAda, nil
}

func cariResepMilikPenggunaDenganRepo(
	ctx context.Context,
	repoResep repository.RepositoriResep,
	id int64,
	idPengguna int64,
	pesanDilarang string,
) (*model.Resep, error) {
	resepAda, err := cariResepAtau404(ctx, repoResep, id)
	if err != nil {
		return nil, err
	}

	if resepAda.IDPengguna != idPengguna {
		return nil, ErrorDilarang(pesanDilarang)
	}

	return resepAda, nil
}

func (s *layananResep) pastikanKategoriAda(ctx context.Context, idKategori int64) error {
	if _, err := s.repoKategori.AmbilBerdasarkanID(ctx, idKategori); err != nil {
		if errors.Is(err, repository.ErrTidakDitemukan) {
			return ErrorTidakDitemukan("kategori tidak ditemukan")
		}
		return fmt.Errorf("gagal memeriksa kategori resep: %w", err)
	}
	return nil
}

func validasiDanNormalisasiFilterResep(filter model.FilterResep) (model.FilterResep, []string) {
	var daftarError []string

	if filter.IDKategori != nil && *filter.IDKategori <= 0 {
		daftarError = append(daftarError, "category_id harus berupa bilangan bulat positif")
	}

	if filter.Halaman == 0 {
		filter.Halaman = halamanDefault
	} else if filter.Halaman < 0 {
		daftarError = append(daftarError, "page harus berupa bilangan bulat positif")
	}

	if filter.Batas == 0 {
		filter.Batas = batasDefault
	} else if filter.Batas < 0 || filter.Batas > batasMaksimal {
		daftarError = append(daftarError, fmt.Sprintf("limit harus berupa bilangan bulat antara 1 dan %d", batasMaksimal))
	}

	return filter, daftarError
}

func validasiInputResep(req model.PermintaanResep) (string, string, int, []string) {
	var daftarError []string

	if req.IDKategori <= 0 {
		daftarError = append(daftarError, "category_id harus berupa bilangan bulat positif")
	}

	judul := strings.TrimSpace(req.Judul)
	if judul == "" {
		daftarError = append(daftarError, "judul resep wajib diisi")
	} else if utf8.RuneCountInString(judul) > maksPanjangJudulResep {
		daftarError = append(daftarError, fmt.Sprintf("judul resep maksimal %d karakter", maksPanjangJudulResep))
	}

	if req.Porsi <= 0 {
		daftarError = append(daftarError, "porsi minimal 1")
	}

	lamaMasak := 0
	if req.LamaMasak == nil {
		daftarError = append(daftarError, "waktu memasak wajib diisi")
	} else if *req.LamaMasak < 0 {
		daftarError = append(daftarError, "waktu memasak tidak boleh negatif")
	} else {
		lamaMasak = *req.LamaMasak
	}

	return judul, strings.TrimSpace(req.Deskripsi), lamaMasak, daftarError
}
