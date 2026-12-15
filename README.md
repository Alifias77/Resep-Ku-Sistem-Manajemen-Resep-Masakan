# ResepKu Backend REST API

**ResepKu** adalah REST API berbasis **Golang** untuk mengelola resep masakan, kategori, bahan, langkah memasak, dan daftar resep favorit dengan autentikasi JWT serta arsitektur berlapis yang bersih.

## Tech Stack

| Komponen | Teknologi |
|---|---|
| Bahasa | Go 1.22+ |
| Router | `github.com/go-chi/chi/v5` |
| Database | MySQL (Laragon) dengan `database/sql` + `github.com/go-sql-driver/mysql` |
| Autentikasi | JWT HS256 (`github.com/golang-jwt/jwt/v5`) |
| Hash Password | `golang.org/x/crypto/bcrypt` |
| Konfigurasi | `.env` via `github.com/joho/godotenv` |
| Pengujian API | Bruno (`bruno/`) |

## Arsitektur & Struktur Folder

Alur permintaan HTTP mengikuti arsitektur berlapis:

```text
router → middleware (JWT) → handler → service → repository → database (MySQL)
```

Setiap lapisan hanya memanggil lapisan tepat di bawahnya.

```text
.
├── cmd/api/main.go             # Entry point, load config, koneksi MySQL, graceful shutdown
├── internal/
│   ├── config/                 # Pembacaan dan validasi variabel environment (.env)
│   ├── database/               # Koneksi pool *sql.DB MySQL
│   ├── model/                  # Entitas domain, payload request, dan DTO response
│   ├── repository/             # Query SQL parameterized (?) ke MySQL
│   ├── service/                # Logika bisnis, validasi input, dan cek kepemilikan
│   ├── handler/                # Parsing HTTP request dan pemetaan response JSON
│   ├── middleware/             # Validasi Bearer JWT dan injeksi user_id ke context
│   ├── router/                 # Registrasi rute chi (/api/v1) dan custom 404/405
│   └── response/               # Helper respons JSON seragam (sukses/gagal/500 generik)
├── migrations/                 # Migrasi SQL manual (001 s.d. 006)
├── bruno/                      # Koleksi pengujian end-to-end Bruno
├── .env.example                # Contoh konfigurasi environment
├── go.mod
└── README.md
```

## Prasyarat

1. **Go 1.22+** terpasang (`go version`).
2. **MySQL** (misalnya melalui **Laragon**) berjalan pada port `3306`.
3. **Bruno** (Desktop App atau `@usebruno/cli`) untuk menjalankan koleksi pengujian API.

## 1. Setup Konfigurasi (`.env`)

Salin file `.env.example` menjadi `.env`:

```powershell
Copy-Item .env.example .env
```

Sesuaikan nilai pada `.env` sesuai konfigurasi MySQL Laragon lokal Anda:

```env
APP_PORT=8080

DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=
DB_NAME=resepku

JWT_SECRET=ganti_dengan_secret_yang_aman
JWT_EXPIRES_HOURS=24
```

Variabel wajib: `DB_USER`, `DB_NAME`, dan `JWT_SECRET`.

## 2. Setup Database & Migrasi SQL

Pastikan layanan **MySQL** di Laragon sudah menyala (`Start All`), lalu buat database `resepku` dan jalankan seluruh file migrasi di folder `migrations/` secara berurutan (`001` hingga `006`).

### Menggunakan MySQL CLI (PowerShell / Terminal Laragon)

```powershell
mysql -u root -e "CREATE DATABASE IF NOT EXISTS resepku CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

Get-ChildItem .\migrations\*.sql | Sort-Object Name | ForEach-Object {
    Get-Content $_.FullName -Raw | mysql -u root resepku
}
```

> Jika akun MySQL Anda memakai password, tambahkan `-p` pada perintah `mysql`.

### Menggunakan HeidiSQL / phpMyAdmin (Laragon)

1. Buat database baru bernama `resepku` dengan collation `utf8mb4_unicode_ci`.
2. Jalankan isi file migrasi satu per satu secara berurutan:
   - `migrations/001_create_users.sql`
   - `migrations/002_create_categories.sql`
   - `migrations/003_create_recipes.sql`
   - `migrations/004_create_ingredients.sql`
   - `migrations/005_create_steps.sql`
   - `migrations/006_create_favorites.sql`

## 3. Menjalankan Server

Jalankan aplikasi dari root proyek:

```powershell
go run ./cmd/api
```

Server akan berjalan di `http://localhost:8080` (sesuai `APP_PORT`). Verifikasi koneksi server dan database melalui endpoint health check:

```powershell
Invoke-RestMethod http://localhost:8080/api/v1/health
```

Respons sukses:

```json
{
  "success": true,
  "message": "server sehat",
  "data": {
    "database": "terhubung",
    "status": "ok"
  }
}
```

## 4. Daftar Endpoint API

Base URL: `http://localhost:8080/api/v1`

| Method | Endpoint | Auth JWT | Deskripsi |
|---|---|---|---|
| `GET` | `/health` | Tidak | Cek status server & koneksi database |
| `POST` | `/auth/register` | Tidak | Registrasi akun baru (`201`) |
| `POST` | `/auth/login` | Tidak | Login dan dapatkan token JWT 24 jam (`200`) |
| `GET` | `/categories` | Ya | Daftar seluruh kategori |
| `GET` | `/categories/{id}` | Ya | Detail kategori berdasarkan ID |
| `POST` | `/categories` | Ya | Buat kategori baru (`201`, nama unik) |
| `PUT` | `/categories/{id}` | Ya | Perbarui kategori |
| `DELETE` | `/categories/{id}` | Ya | Hapus kategori (`409` jika masih dipakai resep) |
| `GET` | `/recipes` | Ya | Daftar resep (`?category_id=&page=&limit=`) |
| `GET` | `/recipes/{id}` | Ya | Detail resep gabungan + `ingredients` + `steps` terurut |
| `POST` | `/recipes` | Ya | Buat resep baru (`201`) |
| `PUT` | `/recipes/{id}` | Ya | Perbarui resep (khusus pemilik, `403` jika bukan) |
| `DELETE` | `/recipes/{id}` | Ya | Hapus resep (khusus pemilik, `403` jika bukan) |
| `GET` | `/recipes/{id}/ingredients` | Ya | Daftar bahan pada resep |
| `POST` | `/recipes/{id}/ingredients` | Ya | Tambah bahan pada resep (khusus pemilik) |
| `PUT` | `/ingredients/{id}` | Ya | Perbarui bahan (khusus pemilik resep) |
| `DELETE` | `/ingredients/{id}` | Ya | Hapus bahan (khusus pemilik resep) |
| `GET` | `/recipes/{id}/steps` | Ya | Daftar langkah memasak terurut `step_number` |
| `POST` | `/recipes/{id}/steps` | Ya | Tambah langkah memasak (khusus pemilik, `409` jika nomor duplikat) |
| `PUT` | `/steps/{id}` | Ya | Perbarui langkah memasak (khusus pemilik resep) |
| `DELETE` | `/steps/{id}` | Ya | Hapus langkah memasak (khusus pemilik resep) |
| `GET` | `/favorites` | Ya | Daftar resep favorit pengguna saat ini (bonus) |
| `POST` | `/recipes/{id}/favorite` | Ya | Tambahkan resep ke daftar favorit (bonus) |
| `DELETE` | `/recipes/{id}/favorite` | Ya | Hapus resep dari daftar favorit (bonus) |

### Format Respons Seragam

- **Sukses:**
  ```json
  {
    "success": true,
    "message": "resep berhasil dibuat",
    "data": {}
  }
  ```
- **Gagal:**
  ```json
  {
    "success": false,
    "message": "validasi gagal",
    "errors": ["judul resep wajib diisi"]
  }
  ```

### Kode Status HTTP

`200 OK`, `201 Created`, `400 Bad Request`, `401 Unauthorized`, `403 Forbidden`, `404 Not Found`, `409 Conflict`, `500 Internal Server Error`.

## 5. Pengujian dengan Bruno

Koleksi Bruno tersedia di folder `bruno/` dan siap dijalankan secara end-to-end maupun per endpoint.

### Cara Menjalankan di Bruno Desktop

1. Pastikan server ResepKu sudah berjalan (`go run ./cmd/api`).
2. Buka **Bruno** → pilih **Open Collection** → arahkan ke folder `bruno/`.
3. Pilih environment **`local`** di pojok kanan atas (`baseUrl = http://localhost:8080/api/v1`).
4. Klik kanan pada koleksi **ResepKu API** → pilih **Run** untuk menjalankan seluruh alur end-to-end.

### Cara Menjalankan via Bruno CLI

Jika Node.js terpasang, Anda juga dapat menjalankan koleksi langsung dari terminal:

```powershell
cd bruno
npx @usebruno/cli run --env local
```

### Alur Pengujian di Koleksi Bruno

1. **Health Check** (`00-health.bru`): memastikan server dan MySQL aktif (`200`).
2. **`auth/`**: Register pengguna unik (`201`, tanpa field `password`) → uji duplikat email (`409`) → Login (`200`) yang otomatis menyimpan JWT ke variabel environment `token` melalui script post-response:
   ```js
   bru.setEnvVar("token", res.body.data.token);
   ```
   → uji akses endpoint terproteksi tanpa token (`401`).
3. **`categories/`**: Create (`201`) → uji duplikat nama kategori (`409`) → List → Get Detail → Update kategori (`200`).
4. **`recipes/`**: Create (`201`) → uji payload resep tidak valid (`400`) → List (dengan filter `?category_id=` & paginasi `?page=&limit=`) → Get Detail (`200`) → uji ID resep tidak ditemukan (`404`) → Update resep (`200`) → Setup pengguna kedua (Register & Login) lalu uji update & hapus resep milik pengguna pertama (`403`).
5. **`ingredients/`**: Add → List → Update bahan resep (`201`/`200`).
6. **`steps/`**: Add Step 1 (`201`) → uji duplikat `step_number` (`409`) → Add Step 2 (`201`) → List Steps (memverifikasi urutan `step_number`) → Update Step (`200`).
7. **`favorites/`**: Add Favorite → List Favorites → Remove Favorite (`201`/`200`).
8. **`cleanup/`**:
   - Verifikasi detail resep gabungan (`GET /recipes/{id}`) memuat `ingredients` dan `steps` terurut (`200`)
   - Hapus bahan (`200`) → hapus langkah (`200`) → uji hapus kategori yang masih dipakai resep (`409`) → hapus resep (`200`) → hapus kategori (`200`), sehingga koleksi aman dijalankan berulang kali.

## 6. Pengujian Unit & Pemeriksaan Kode

Jalankan perintah berikut dari root proyek untuk memastikan dependensi, analisis statis, build, dan unit test berjalan bersih:

```powershell
go mod tidy
go vet ./...
go test ./...
go build ./...
```
