# PRD: ResepKu (Sistem Manajemen Resep Masakan)

**Versi:** 1.1
**Tipe:** Backend REST API
**Bahasa:** Golang
**Database:** MySQL (Laragon)

---

## 1. Ringkasan

ResepKu adalah REST API untuk mengelola resep masakan. Pengguna dapat mendaftar, login, lalu membuat, melihat, mengubah, dan menghapus resep beserta kategori, bahan, langkah memasak, dan daftar resep favoritnya. Proyek ini dirancang fokus pada CRUD, autentikasi JWT, arsitektur berlapis yang rapi, dan kode yang bersih.

## 2. Tujuan

- Membangun backend dengan arsitektur berlapis yang mudah dibaca.
- Menerapkan CRUD penuh pada semua entitas utama.
- Menerapkan autentikasi JWT dan proteksi endpoint.
- Minimal 5 tabel dengan relasi yang jelas (terimplementasi 6 tabel termasuk fitur bonus `favorites`).
- Seluruh endpoint dapat diuji secara end-to-end lewat Bruno.

**Di luar cakupan (non-goals):** upload gambar, pencarian full-text, rating/komentar, frontend, deployment/CI-CD.

## 3. Tech Stack

| Komponen | Pilihan |
|---|---|
| Bahasa | Go 1.22+ |
| Router | `go-chi/chi` v5 |
| Database | MySQL (Laragon) |
| DB Driver | `go-sql-driver/mysql` (`database/sql`) |
| Autentikasi | JWT HS256 (`golang-jwt/jwt` v5) |
| Hash password | `golang.org/x/crypto/bcrypt` |
| Konfigurasi | `.env` via `joho/godotenv` |
| Migrasi | File SQL manual MySQL (`migrations/`) |
| Testing API | Bruno (`bruno/`) |

Menggunakan `database/sql` standar (tanpa ORM) agar kode tetap sederhana, eksplisit, dan mudah dipahami.

## 4. Kebutuhan Fungsional

### 4.1 Autentikasi
- Register dengan nama, email, dan password (password di-hash dengan bcrypt dan tidak pernah dikembalikan di respons).
- Login mengembalikan token JWT dengan masa berlaku 24 jam (dapat dikonfigurasi melalui `JWT_EXPIRES_HOURS`).
- Semua endpoint selain `GET /health`, `POST /auth/register`, dan `POST /auth/login` wajib menyertakan header `Authorization: Bearer <token>`.

### 4.2 Kategori
- CRUD kategori (contoh: Sarapan, Dessert, Minuman).
- Nama kategori harus unik (`409 Conflict` jika duplikat).
- Kategori yang masih digunakan oleh resep tidak dapat dihapus (`409 Conflict`).

### 4.3 Resep
- CRUD resep: judul, deskripsi, porsi, lama memasak (menit), kategori.
- Resep dimiliki oleh user pembuatnya (`user_id` diambil otomatis dari token JWT). Hanya pemilik yang boleh mengubah atau menghapus (`403 Forbidden` jika bukan pemilik).
- Detail resep (`GET /recipes/{id}`) menampilkan sekaligus daftar bahan (`ingredients`) dan langkah memasak (`steps`, terurut berdasarkan `step_number`).
- List resep mendukung filter `?category_id=` dan pagination `?page=&limit=`.

### 4.4 Bahan (Ingredients)
- CRUD bahan di dalam sebuah resep: nama, jumlah, satuan (contoh: Tepung, 250, gram).
- Hanya pemilik resep yang dapat menambah, mengubah, atau menghapus bahan (`403 Forbidden` jika bukan pemilik).

### 4.5 Langkah (Steps)
- CRUD langkah memasak di dalam sebuah resep, berurutan berdasarkan `step_number`.
- Kombinasi `(recipe_id, step_number)` unik (`409 Conflict` jika duplikat).
- Hanya pemilik resep yang dapat menambah, mengubah, atau menghapus langkah (`403 Forbidden` jika bukan pemilik).

### 4.6 Favorit (Bonus — Terimplementasi)
- User dapat menambah dan menghapus resep dari daftar favoritnya, serta melihat seluruh daftar resep favorit miliknya.

## 5. Aturan Bisnis (sesuai ketentuan tugas)

| Aturan | Pemenuhan |
|---|---|
| CRUD | Semua entitas utama punya Create, Read, Update, Delete |
| Has Authentication | JWT HS256 + middleware auth (`Authorization: Bearer <token>`) |
| Min. 5 tabel | 6 tabel MySQL: `users`, `categories`, `recipes`, `ingredients`, `steps`, dan `favorites` |
| Clean Code | Layering `router → middleware → handler → service → repository → DB`, penamaan konsisten, error handling seragam |

## 6. Desain Database (MySQL)

Skema database MySQL (InnoDB, `utf8mb4_unicode_ci`) sesuai file migrasi di folder `migrations/`:

```sql
CREATE TABLE IF NOT EXISTS users (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    name        VARCHAR(100) NOT NULL,
    email       VARCHAR(150) NOT NULL UNIQUE,
    password    VARCHAR(255) NOT NULL,
    created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS categories (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    name        VARCHAR(100) NOT NULL UNIQUE,
    created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS recipes (
    id            INT AUTO_INCREMENT PRIMARY KEY,
    user_id       INT NOT NULL,
    category_id   INT NOT NULL,
    title         VARCHAR(200) NOT NULL,
    description   TEXT,
    servings      INT NOT NULL DEFAULT 1,
    cook_time     INT NOT NULL DEFAULT 0, -- menit
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_recipes_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_recipes_category FOREIGN KEY (category_id) REFERENCES categories(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS ingredients (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    recipe_id   INT NOT NULL,
    name        VARCHAR(150) NOT NULL,
    quantity    DECIMAL(10,2) NOT NULL,
    unit        VARCHAR(30) NOT NULL,
    CONSTRAINT fk_ingredients_recipe FOREIGN KEY (recipe_id) REFERENCES recipes(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS steps (
    id           INT AUTO_INCREMENT PRIMARY KEY,
    recipe_id    INT NOT NULL,
    step_number  INT NOT NULL,
    instruction  TEXT NOT NULL,
    UNIQUE KEY uq_steps_recipe_step_number (recipe_id, step_number),
    CONSTRAINT fk_steps_recipe FOREIGN KEY (recipe_id) REFERENCES recipes(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS favorites (
    user_id    INT NOT NULL,
    recipe_id  INT NOT NULL,
    PRIMARY KEY (user_id, recipe_id),
    CONSTRAINT fk_favorites_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_favorites_recipe FOREIGN KEY (recipe_id) REFERENCES recipes(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

**Relasi:** `users 1—N recipes`, `categories 1—N recipes`, `recipes 1—N ingredients`, `recipes 1—N steps`, `users N—N recipes` (`favorites`).

## 7. Daftar Endpoint

Base URL: `http://localhost:8080/api/v1`

| Method | Endpoint | Auth | Deskripsi |
|---|---|---|---|
| GET | `/health` | ❌ | Cek status server & koneksi database MySQL |
| POST | `/auth/register` | ❌ | Daftar akun (`201`) |
| POST | `/auth/login` | ❌ | Login, dapat token JWT (`200`) |
| GET | `/categories` | ✅ | List kategori |
| GET | `/categories/{id}` | ✅ | Detail kategori |
| POST | `/categories` | ✅ | Buat kategori (`201`) |
| PUT | `/categories/{id}` | ✅ | Ubah kategori |
| DELETE | `/categories/{id}` | ✅ | Hapus kategori |
| GET | `/recipes` | ✅ | List resep (filter `?category_id=` + pagination `?page=&limit=`) |
| GET | `/recipes/{id}` | ✅ | Detail resep + bahan + langkah |
| POST | `/recipes` | ✅ | Buat resep (`201`) |
| PUT | `/recipes/{id}` | ✅ | Ubah resep (pemilik) |
| DELETE | `/recipes/{id}` | ✅ | Hapus resep (pemilik) |
| GET | `/recipes/{id}/ingredients` | ✅ | List bahan |
| POST | `/recipes/{id}/ingredients` | ✅ | Tambah bahan (pemilik resep) |
| PUT | `/ingredients/{id}` | ✅ | Ubah bahan (pemilik resep) |
| DELETE | `/ingredients/{id}` | ✅ | Hapus bahan (pemilik resep) |
| GET | `/recipes/{id}/steps` | ✅ | List langkah (urut `step_number`) |
| POST | `/recipes/{id}/steps` | ✅ | Tambah langkah (pemilik resep) |
| PUT | `/steps/{id}` | ✅ | Ubah langkah (pemilik resep) |
| DELETE | `/steps/{id}` | ✅ | Hapus langkah (pemilik resep) |
| GET | `/favorites` | ✅ | List favorit saya (bonus) |
| POST | `/recipes/{id}/favorite` | ✅ | Tambah favorit (bonus) |
| DELETE | `/recipes/{id}/favorite` | ✅ | Hapus favorit (bonus) |

### Format Response Seragam

```json
// sukses
{ "success": true, "message": "resep berhasil dibuat", "data": {} }

// gagal
{ "success": false, "message": "validasi gagal", "errors": ["judul resep wajib diisi"] }
```

### Kode Status
`200` OK, `201` Created, `400` Bad Request, `401` Unauthorized, `403` Forbidden (bukan pemilik), `404` Not Found, `409` Conflict (email/kategori/nomor langkah/favorit duplikat, atau kategori masih dipakai resep), `500` Internal Server Error.

### Contoh Payload

**POST /auth/register**
```json
{ "name": "Budi", "email": "budi@mail.com", "password": "rahasia123" }
```

**POST /recipes**
```json
{
  "category_id": 1,
  "title": "Nasi Goreng Sederhana",
  "description": "Nasi goreng bumbu dapur",
  "servings": 2,
  "cook_time": 15
}
```

## 8. Struktur Folder

```text
.
├── cmd/
│   └── api/
│       └── main.go                      # entry point: load config, koneksi MySQL, graceful shutdown
├── internal/
│   ├── config/
│   │   └── config.go                    # baca & validasi .env
│   ├── database/
│   │   └── mysql.go                     # koneksi pool *sql.DB MySQL (Laragon)
│   ├── model/                           # struct entitas & payload request/response
│   │   ├── user.go
│   │   ├── category.go
│   │   ├── recipe.go
│   │   ├── ingredient.go
│   │   ├── step.go
│   │   └── favorite.go
│   ├── repository/                      # akses DB MySQL (query SQL parameterized '?')
│   │   ├── errors.go
│   │   ├── helper.go
│   │   ├── user_repository.go
│   │   ├── category_repository.go
│   │   ├── recipe_repository.go
│   │   ├── ingredient_repository.go
│   │   ├── step_repository.go
│   │   └── favorite_repository.go
│   ├── service/                         # logika bisnis, validasi, cek kepemilikan (+ unit tests)
│   │   ├── errors.go
│   │   ├── auth_service.go
│   │   ├── category_service.go
│   │   ├── recipe_service.go
│   │   ├── ingredient_service.go
│   │   ├── step_service.go
│   │   └── favorite_service.go
│   ├── handler/                         # HTTP handler: parse JSON, panggil service (+ unit tests)
│   │   ├── helper.go
│   │   ├── auth_handler.go
│   │   ├── category_handler.go
│   │   ├── recipe_handler.go
│   │   ├── ingredient_handler.go
│   │   ├── step_handler.go
│   │   └── favorite_handler.go
│   ├── middleware/
│   │   └── auth.go                      # validasi JWT Bearer, simpan user_id di context (+ test)
│   ├── router/
│   │   └── router.go                    # definisi route chi /api/v1 & custom 404/405 (+ test)
│   └── response/
│       └── response.go                  # helper JSON sukses/error & 500 generik
├── migrations/
│   ├── 001_create_users.sql
│   ├── 002_create_categories.sql
│   ├── 003_create_recipes.sql
│   ├── 004_create_ingredients.sql
│   ├── 005_create_steps.sql
│   └── 006_create_favorites.sql
├── bruno/                               # koleksi Bruno end-to-end
│   ├── bruno.json
│   ├── 00-health.bru
│   ├── environments/
│   │   └── local.bru
│   ├── auth/
│   ├── categories/
│   ├── recipes/
│   ├── ingredients/
│   ├── steps/
│   ├── favorites/
│   ├── negative-cases/
│   └── cleanup/
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
├── PRD-ResepKu.md
└── README.md
```

**Alur satu request:** `router` → `middleware (JWT)` → `handler` → `service` → `repository` → `DB (MySQL)`. Setiap lapisan hanya memanggil lapisan tepat di bawahnya.

## 9. Pengujian dengan Bruno

- Koleksi disimpan di folder `bruno/` agar ikut di-commit.
- Environment `local` berisi `baseUrl = http://localhost:8080/api/v1`, `token`, serta variabel runtime (`userEmail`, `categoryId`, `recipeId`, `ingredientId`, `stepId`, dll.).
- Request **Login** memakai script post-response untuk menyimpan token otomatis:
  ```js
  bru.setEnvVar("token", res.body.data.token);
  ```
- Semua endpoint terproteksi memakai auth *Bearer Token* dengan nilai `{{token}}`.
- Alur uji end-to-end: `Health → Register → Login → Create/Read/Update Category → Create/Read/Update Recipe → Add/Read/Update Ingredient → Add/Read/Update Step → Add/List/Remove Favorite → Negative Cases → Get Recipe Detail Lengkap → Delete (Ingredient → Step → Recipe → Category)`.
- Assertion dasar tersedia pada tiap request (status code, `success == true`/`false`, serta pengujian struktur respons & urutan langkah).
- Skenario negatif mencakup: tanpa token (`401`), data tidak valid (`400`), ID tidak ditemukan (`404`), duplikat email/kategori/nomor langkah & hapus kategori terpakai (`409`), serta ubah/hapus resep milik pengguna lain (`403`).

## 10. Kebutuhan Non-Fungsional

- Password di-hash menggunakan `bcrypt` dan tidak pernah dikembalikan di response.
- Seluruh query SQL memakai placeholder parameter MySQL (`?`) untuk mencegah SQL injection.
- Secret JWT dan kredensial DB hanya dibaca dari environment variable (`.env`, tidak ikut di-commit).
- Error internal tidak membocorkan detail server/SQL ke client; dicatat melalui log server dan mengembalikan `500` generik.
- Ukuran body JSON dibatasi (`1 MiB`) untuk mencegah payload berlebih.
- Server berjalan di port `8080` (configurable melalui `APP_PORT`) dan mendukung *graceful shutdown*.

## 11. Rencana Pengerjaan

| Tahap | Pekerjaan | Status |
|---|---|---|
| 1 | Setup proyek, `go.mod`, config, koneksi DB MySQL, migrasi | Selesai |
| 2 | Auth: register, login, middleware JWT | Selesai |
| 3 | CRUD categories | Selesai |
| 4 | CRUD recipes (termasuk cek kepemilikan, filter & pagination) | Selesai |
| 5 | CRUD ingredients dan steps | Selesai |
| 6 | Detail resep gabungan, favorites (bonus) | Selesai |
| 7 | Koleksi Bruno, README, rapikan & audit kode | Selesai |

## 12. Kriteria Penerimaan

- [x] Server jalan dan terhubung ke database MySQL (`GET /api/v1/health`).
- [x] Minimal 5 tabel ter-migrasi dengan relasi benar (6 tabel: `users`, `categories`, `recipes`, `ingredients`, `steps`, `favorites`).
- [x] Register dan login berfungsi, token JWT valid.
- [x] Endpoint terproteksi menolak request tanpa token (`401`).
- [x] CRUD berjalan untuk `categories`, `recipes`, `ingredients`, dan `steps` (+ `favorites`).
- [x] Hanya pemilik yang dapat mengubah/menghapus resepnya (`403` untuk bukan pemilik).
- [x] Format response dan kode status konsisten.
- [x] Koleksi Bruno siap dijalankan end-to-end.
- [x] Struktur folder sesuai bagian 8 dan kode terbaca rapi.
- [x] `README.md` menjelaskan cara menjalankan dan menguji.
