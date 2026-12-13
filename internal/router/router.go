package router

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"resepku/internal/config"
	"resepku/internal/handler"
	"resepku/internal/middleware"
	"resepku/internal/repository"
	"resepku/internal/response"
	"resepku/internal/service"
)

// Baru mengonfigurasi router chi, middleware dasar, dan seluruh rute API v1.
func Baru(db *sql.DB, cfg *config.Konfigurasi) http.Handler {
	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		response.Gagal(w, http.StatusNotFound, "rute tidak ditemukan")
	})

	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		response.Gagal(w, http.StatusMethodNotAllowed, "metode HTTP tidak diizinkan")
	})

	repoPengguna := repository.BaruRepositoriPengguna(db)
	layananAuth := service.BaruLayananAutentikasi(repoPengguna, cfg.SecretJWT, cfg.MasaBerlakuJWTJam)
	handlerAuth := handler.BaruHandlerAutentikasi(layananAuth)

	repoKategori := repository.BaruRepositoriKategori(db)
	layananKategori := service.BaruLayananKategori(repoKategori)
	handlerKategori := handler.BaruHandlerKategori(layananKategori)

	repoResep := repository.BaruRepositoriResep(db)
	repoBahan := repository.BaruRepositoriBahan(db)
	repoLangkah := repository.BaruRepositoriLangkah(db)

	layananResep := service.BaruLayananResep(repoResep, repoKategori, repoBahan, repoLangkah)
	handlerResep := handler.BaruHandlerResep(layananResep)

	layananBahan := service.BaruLayananBahan(repoBahan, repoResep)
	handlerBahan := handler.BaruHandlerBahan(layananBahan)

	layananLangkah := service.BaruLayananLangkah(repoLangkah, repoResep)
	handlerLangkah := handler.BaruHandlerLangkah(layananLangkah)

	repoFavorit := repository.BaruRepositoriFavorit(db)
	layananFavorit := service.BaruLayananFavorit(repoFavorit, repoResep)
	handlerFavorit := handler.BaruHandlerFavorit(layananFavorit)

	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/health", handlerCekKesehatan(db))

		api.Route("/auth", func(auth chi.Router) {
			auth.Post("/register", handlerAuth.Daftar)
			auth.Post("/login", handlerAuth.Masuk)
		})

		api.Group(func(terproteksi chi.Router) {
			terproteksi.Use(middleware.Autentikasi(cfg.SecretJWT))

			terproteksi.Route("/categories", func(kategori chi.Router) {
				kategori.Get("/", handlerKategori.AmbilSemua)
				kategori.Post("/", handlerKategori.Buat)
				kategori.Get("/{id}", handlerKategori.AmbilBerdasarkanID)
				kategori.Put("/{id}", handlerKategori.Perbarui)
				kategori.Delete("/{id}", handlerKategori.Hapus)
			})

			terproteksi.Route("/recipes", func(resep chi.Router) {
				resep.Get("/", handlerResep.AmbilSemua)
				resep.Post("/", handlerResep.Buat)
				resep.Get("/{id}", handlerResep.AmbilBerdasarkanID)
				resep.Put("/{id}", handlerResep.Perbarui)
				resep.Delete("/{id}", handlerResep.Hapus)
				resep.Get("/{id}/ingredients", handlerBahan.AmbilBerdasarkanResep)
				resep.Post("/{id}/ingredients", handlerBahan.Buat)
				resep.Get("/{id}/steps", handlerLangkah.AmbilBerdasarkanResep)
				resep.Post("/{id}/steps", handlerLangkah.Buat)
				resep.Post("/{id}/favorite", handlerFavorit.Tambah)
				resep.Delete("/{id}/favorite", handlerFavorit.Hapus)
			})

			terproteksi.Route("/favorites", func(favorit chi.Router) {
				favorit.Get("/", handlerFavorit.AmbilSemua)
			})

			terproteksi.Route("/ingredients", func(bahan chi.Router) {
				bahan.Put("/{id}", handlerBahan.Perbarui)
				bahan.Delete("/{id}", handlerBahan.Hapus)
			})

			terproteksi.Route("/steps", func(langkah chi.Router) {
				langkah.Put("/{id}", handlerLangkah.Perbarui)
				langkah.Delete("/{id}", handlerLangkah.Hapus)
			})
		})
	})

	return r
}

func handlerCekKesehatan(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil {
			response.ErrorInternal(w, err)
			return
		}

		response.Sukses(w, http.StatusOK, "server sehat", map[string]string{
			"status":   "ok",
			"database": "terhubung",
		})
	}
}
