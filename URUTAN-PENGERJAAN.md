# Urutan Pengerjaan ResepKu

Dokumen ini berisi urutan pengerjaan backend REST API **ResepKu** berdasarkan [PRD-ResepKu.md](./PRD-ResepKu.md), disesuaikan dengan setup proyek saat ini (**root proyek di workspace utama**, **Golang + chi v5**, **MySQL Laragon** dengan `database/sql` + `go-sql-driver/mysql`).

> **Catatan MySQL vs PostgreSQL:** Karena proyek ini menggunakan MySQL, query SQL pada repository memakai placeholder `?` (bukan `$1, $2`), dan file koneksi DB berada di `internal/database/mysql.go`.

**Alur Arsitektur:** `router → middleware (JWT) → handler → service → repository → DB`  
Setiap lapisan hanya boleh memanggil lapisan tepat di bawahnya.

---

## Ringkasan Progres

- [x] **Tahap 1:** Setup proyek, `go.mod`, config, koneksi DB MySQL, response helper, migrasi 5 tabel inti
- [x] **Tahap 2:** Autentikasi (`register`, `login`) dan middleware JWT
- [x] **Tahap 3:** CRUD `categories`
- [x] **Tahap 4:** CRUD `recipes` (kepemilikan, filter, pagination)
- [x] **Tahap 5:** CRUD `ingredients` dan `steps`
- [x] **Tahap 6:** Detail resep gabungan dan fitur bonus `favorites`
- [ ] **Tahap 7:** Koleksi Bruno, `README.md`, dan audit akhir kode

---

## Tahap 1: Setup Proyek, Konfigurasi, Database & Fondasi ✅

- [x] Inisialisasi modul Go (`go.mod`, `go.sum`) dengan Go 1.22+ (`go-chi/chi/v5`, `go-sql-driver/mysql`, `golang-jwt/jwt/v5`, `golang.org/x/crypto`, `joho/godotenv`).
- [x] Buat struktur direktori `cmd/api/`, `internal/{config,database,model,repository,service,handler,middleware,router,response}/`, `migrations/`, dan `bruno/`.
- [x] Buat `.gitignore`, `.env.example`, dan `.env` untuk koneksi MySQL Laragon (`DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME=resepku`, `APP_PORT=8080`, `JWT_SECRET`, `JWT_EXPIRES_HOURS=24`).
- [x] Buat `internal/config/config.go` untuk membaca `.env` dan memvalidasi variabel wajib (`DB_USER`, `DB_NAME`, `JWT_SECRET`).
- [x] Buat `internal/database/mysql.go` untuk koneksi `*sql.DB` (`ParseTime: true`, `utf8mb4`, connection pool, dan `PingContext`).
- [x] Buat `internal/response/response.go` untuk helper JSON seragam:
  - Sukses: `{ "success": true, "message": "...", "data": ... }`
  - Gagal: `{ "success": false, "message": "...", "errors": [...] }`
  - Helper `InternalError` yang mencatat log error server dan mengembalikan `500` generik tanpa membocorkan detail internal.
- [x] Buat dan jalankan migrasi SQL MySQL secara berurutan di database `resepku`:
  - [x] `migrations/001_create_users.sql`
  - [x] `migrations/002_create_categories.sql`
  - [x] `migrations/003_create_recipes.sql` (FK ke `users` `ON DELETE CASCADE` & `categories`)
  - [x] `migrations/004_create_ingredients.sql` (FK ke `recipes` `ON DELETE CASCADE`)
  - [x] `migrations/005_create_steps.sql` (FK ke `recipes` `ON DELETE CASCADE`, `UNIQUE (recipe_id, step_number)`)
- [x] Siapkan kerangka `internal/router/router.go` (base path `/api/v1`, route `/health`, custom 404/405 JSON) dan `cmd/api/main.go` (graceful shutdown).
- [x] Verifikasi `go vet ./...`, `go build ./cmd/api`, koneksi DB MySQL, dan endpoint `/api/v1/health`.

---

## Tahap 2: Autentikasi & Middleware JWT ✅

Dikerjakan terlebih dahulu karena seluruh endpoint selain register dan login wajib memvalidasi token JWT dan membaca `user_id` dari context.

- [x] **Model** (`internal/model/user.go`):
  - Definisikan struct entitas `User`, payload request `RegisterRequest` & `LoginRequest`, serta DTO response user **tanpa field `password`**.
- [x] **Repository** (`internal/repository/user_repository.go`):
  - Query SQL parameterized (`?`) untuk menyimpan user baru dan mencari user berdasarkan `email`.
- [x] **Service** (`internal/service/auth_service.go`):
  - **Register:** validasi input (`400`), cek duplikasi email (`409 Conflict`), hash password dengan `bcrypt`.
  - **Login:** verifikasi user dan password dengan `bcrypt` (`401` jika kredensial salah), buat JWT (`golang-jwt/jwt/v5`) dengan masa berlaku **24 jam** berisi `user_id`.
- [x] **Middleware** (`internal/middleware/auth.go`):
  - Baca header `Authorization: Bearer <token>`, verifikasi signature & masa berlaku JWT, simpan `user_id` ke `context.Context`, dan kembalikan `401 Unauthorized` jika token tidak ada atau tidak valid.
- [x] **Handler & Router** (`internal/handler/auth_handler.go`, `internal/router/router.go`):
  - Daftarkan route publik:
    - `POST /api/v1/auth/register` (`201 Created`)
    - `POST /api/v1/auth/login` (`200 OK`)

---

## Tahap 3: CRUD Categories ✅

Dikerjakan sebelum `recipes` karena `recipes.category_id` berelasi dengan `categories.id`.

- [x] **Model** (`internal/model/category.go`):
  - Struct `Category` dan request create/update (`name`).
- [x] **Repository** (`internal/repository/category_repository.go`):
  - Implementasikan `GetAll`, `GetByID`, `Create`, `Update`, dan `Delete` dengan query parameterized (`?`).
- [x] **Service** (`internal/service/category_service.go`):
  - Validasi nama kategori wajib diisi (`400`).
  - Cek keunikan nama kategori (`409 Conflict` jika duplikat).
  - Cek keberadaan data (`404 Not Found`).
  - Tangani error foreign key constraint saat menghapus kategori yang masih digunakan oleh resep (kembalikan `409 Conflict`, bukan `500` mentah).
- [x] **Handler & Router** (`internal/handler/category_handler.go`, `internal/router/router.go`):
  - Daftarkan di grup rute terproteksi middleware JWT:
    - `GET /api/v1/categories`
    - `GET /api/v1/categories/{id}`
    - `POST /api/v1/categories`
    - `PUT /api/v1/categories/{id}`
    - `DELETE /api/v1/categories/{id}`

---

## Tahap 4: CRUD Recipes (Kepemilikan, Filter & Pagination) ✅

- [x] **Model** (`internal/model/recipe.go`):
  - Struct `Recipe`, payload create/update (`category_id`, `title`, `description`, `servings`, `cook_time`), serta parameter query filter & pagination.
- [x] **Repository** (`internal/repository/recipe_repository.go`):
  - `Create`, `GetByID`, `Update` (perbarui `updated_at`), dan `Delete`.
  - `GetAll` mendukung filter opsional `?category_id=` dan pagination `?page=&limit=`.
- [x] **Service** (`internal/service/recipe_service.go`):
  - Validasi input (`title`, `category_id`, `servings`, `cook_time`) (`400`).
  - Pastikan `category_id` tersedia di tabel `categories` (`400` atau `404`).
  - Isi `user_id` otomatis dari context JWT saat `Create`.
  - Cek keberadaan resep (`404`) dan validasi kepemilikan (`recipe.UserID == currentUserID`) pada `Update` & `Delete`; kembalikan `403 Forbidden` jika bukan pemilik.
- [x] **Handler & Router** (`internal/handler/recipe_handler.go`, `internal/router/router.go`):
  - Daftarkan di grup rute terproteksi middleware JWT:
    - `GET /api/v1/recipes`
    - `GET /api/v1/recipes/{id}`
    - `POST /api/v1/recipes`
    - `PUT /api/v1/recipes/{id}`
    - `DELETE /api/v1/recipes/{id}`

---

## Tahap 5: CRUD Ingredients & Steps ✅

Bergantung pada entitas `recipes` dari Tahap 4.

- [x] **Model**:
  - `internal/model/ingredient.go` (`name`, `quantity`, `unit`).
  - `internal/model/step.go` (`step_number`, `instruction`).
- [x] **Repository**:
  - `internal/repository/ingredient_repository.go`: `GetByRecipeID`, `GetByID`, `Create`, `Update`, `Delete`.
  - `internal/repository/step_repository.go`: `GetByRecipeID` (urut `ORDER BY step_number ASC`), `GetByID`, `Create`, `Update`, `Delete`.
- [x] **Service**:
  - `internal/service/ingredient_service.go` & `internal/service/step_service.go`:
    - Validasi payload input (`400`).
    - Pastikan `recipe_id` / item target ada (`404`).
    - Validasi kepemilikan resep (`403 Forbidden`) saat menambah, mengubah, atau menghapus bahan/langkah agar user lain tidak dapat memodifikasi resep orang lain.
    - Tangani duplikasi `UNIQUE (recipe_id, step_number)` pada `steps` dengan status `409 Conflict`.
- [x] **Handler & Router**:
  - `internal/handler/ingredient_handler.go`:
    - `GET /api/v1/recipes/{id}/ingredients`
    - `POST /api/v1/recipes/{id}/ingredients`
    - `PUT /api/v1/ingredients/{id}`
    - `DELETE /api/v1/ingredients/{id}`
  - `internal/handler/step_handler.go`:
    - `GET /api/v1/recipes/{id}/steps`
    - `POST /api/v1/recipes/{id}/steps`
    - `PUT /api/v1/steps/{id}`
    - `DELETE /api/v1/steps/{id}`

---

## Tahap 6: Detail Resep Gabungan & Fitur Bonus Favorites ✅

- [x] **Detail Resep Gabungan (`GET /api/v1/recipes/{id}`)**:
  - Perluas model/service/handler resep agar `GET /api/v1/recipes/{id}` mengembalikan informasi resep beserta daftar `ingredients` dan `steps` (terurut berdasarkan `step_number`).
- [x] **Fitur Bonus Favorites** (opsional sesuai Bagian 4.6, 6, dan 7 PRD):
  - [x] Buat dan jalankan migrasi `migrations/006_create_favorites.sql` (`PRIMARY KEY (user_id, recipe_id)`, FK ke `users` dan `recipes` `ON DELETE CASCADE`).
  - [x] Buat layer `favorite` (`model/favorite.go`, `repository/favorite_repository.go`, `service/favorite_service.go`, `handler/favorite_handler.go`).
  - [x] Daftarkan endpoint terproteksi JWT:
    - `GET /api/v1/favorites`
    - `POST /api/v1/recipes/{id}/favorite`
    - `DELETE /api/v1/recipes/{id}/favorite`

---

## Tahap 7: Koleksi Bruno, Dokumentasi & Finalisasi

- [ ] **Koleksi Bruno (`bruno/`)**:
  - [ ] Buat `bruno/bruno.json` dan `bruno/environments/local.bru` (`baseUrl = http://localhost:8080/api/v1`, variabel `token`).
  - [ ] Buat folder request: `auth/`, `categories/`, `recipes/`, `ingredients/`, `steps/` (dan `favorites/` jika bonus dikerjakan).
  - [ ] Tambahkan script post-response pada request **Login**:
    ```js
    bru.setEnvVar("token", res.body.data.token);
    ```
  - [ ] Gunakan auth Bearer Token `{{token}}` pada semua endpoint terproteksi.
  - [ ] Tambahkan assertion status code dan `success == true` untuk skenario happy path:
    `Register → Login → Create Category → Create Recipe → Add Ingredient → Add Step → Get Recipe Detail → Update → Delete`.
  - [ ] Tambahkan skenario negatif: tanpa token (`401`), ubah/hapus resep milik user lain (`403`), data tidak valid (`400`), ID tidak ada (`404`), dan duplikat email/kategori (`409`).
- [ ] **Dokumentasi (`README.md`)**:
  - Jelaskan prasyarat (Go, MySQL Laragon), setup `.env` dari `.env.example`, cara menjalankan file migrasi SQL, cara menjalankan server, dan cara menguji koleksi Bruno.
- [ ] **Rapikan & Audit Akhir**:
  - Jalankan `go mod tidy`, `go vet ./...`, dan `go build ./...`.
  - Pastikan seluruh aturan keamanan dan struktur kode terpenuhi.

---

## Checklist Kriteria Penerimaan (Bagian 12 PRD)

- [x] Server jalan dan terhubung ke database (`GET /api/v1/health` → `200 OK`).
- [x] Minimal 5 tabel ter-migrasi dengan relasi benar (`users`, `categories`, `recipes`, `ingredients`, `steps`).
- [x] Register dan login berfungsi, token JWT valid.
- [x] Endpoint terproteksi menolak request tanpa token (`401`).
- [x] CRUD berjalan untuk `categories`, `recipes`, `ingredients`, dan `steps`.
- [x] Hanya pemilik yang dapat mengubah/menghapus resepnya (`403` untuk bukan pemilik).
- [ ] Format response dan kode status konsisten.
- [ ] Koleksi Bruno dapat dijalankan end-to-end.
- [ ] Struktur folder rapi dan sesuai arsitektur berlapis.
- [ ] `README.md` menjelaskan cara menjalankan dan menguji.
