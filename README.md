# Go-Gin API Gateway & Centralized Auth Service

![Antigravity](https://img.shields.io/badge/Built_With-Antigravity_v2.0.1-8A2BE2?style=for-the-badge)

Sebuah proyek API Gateway dan Layanan Autentikasi Terpusat yang dibangun menggunakan bahasa pemrograman Go dan framework web Gin. Proyek ini mengimplementasikan sistem manajemen pengguna dasar yang kokoh, dilengkapi dengan integrasi database, mekanisme _hashing_ password yang aman, dan arsitektur token JWT.

## Fitur Utama
- **Integrasi MySQL**: Menggunakan GORM (Go Object-Relational Mapper) untuk koneksi dan eksekusi query ke database MySQL dengan dukungan fitur AutoMigrate.
- **Bcrypt Hashing**: Mengamankan kata sandi (*password*) pengguna dengan algoritma *hashing* bcrypt standar industri sebelum menyimpannya ke database.
- **JWT Auth Middleware**: Menyediakan rute (*endpoints*) yang dilindungi secara terpusat menggunakan JSON Web Tokens (JWT) dengan durasi kedaluwarsa 15 menit. Akses divalidasi di setiap _request_ melalui _middleware_ kustom.

## Struktur Folder Proyek
```text
.
├── config/
│   └── database.go         # Konfigurasi koneksi GORM dan inisialisasi MySQL
├── controllers/
│   └── auth.go             # Logika pendaftaran user, login, dan definisi struct User (Model)
├── middleware/
│   ├── jwt_auth.go         # Middleware untuk memvalidasi token JWT dari header Authorization
│   └── rate_limiter.go     # Middleware untuk pembatasan rate-limiting request (stub)
├── utils/
│   └── jwt.go              # Utilitas penghasil (generator) dan pemvalidasi token JWT
├── go.mod                  # Daftar modul dependensi Go
├── go.sum                  # Checksum dan daftar versi presisi dari dependensi
├── main.go                 # Titik masuk utama aplikasi (Entry point), setup routing & inisiasi server
└── README.md               # Dokumentasi proyek
```

## Prasyarat (Prerequisites)
Sebelum memulai instalasi dan menjalankan aplikasi ini, pastikan mesin Anda telah dilengkapi dengan:
- **Go** (Versi 1.20 atau yang lebih baru direkomendasikan)
- **MySQL** (Berjalan di lokal `127.0.0.1:3306`)

## Instalasi dan Menjalankan Aplikasi

1. **Siapkan Database MySQL**
   Buatlah sebuah *database* kosong dengan nama `go-gin-api-gateway` pada server MySQL lokal Anda:
   ```sql
   CREATE DATABASE `go-gin-api-gateway`;
   ```

2. **Masuk ke Direktori Proyek**
   Buka terminal/command prompt lalu arahkan ke *root* direktori proyek ini.

3. **Unduh Seluruh Dependensi**
   Pastikan seluruh _library_ yang dibutuhkan terpasang dengan benar:
   ```bash
   go mod tidy
   ```

4. **Jalankan Aplikasi**
   Jalankan server aplikasi menggunakan perintah berikut:
   ```bash
   go run .
   ```
   Atau
   ```bash
   go run main.go
   ```
   *Server akan berjalan secara lokal di `http://localhost:8080`. (Tabel `users` akan otomatis dibuat oleh sistem saat pertama kali server dihidupkan).*

---

## Contoh Request & Response Endpoint

Berikut ini adalah daftar _endpoint_ API utama beserta contoh penggunaannya:

### 1. Registrasi Akun Baru (`POST /register`)
Endpoint ini bersifat publik dan digunakan untuk mendaftarkan kredensial *user* baru.

**Contoh Request (cURL):**
```bash
curl -X POST http://localhost:8080/register \
     -H "Content-Type: application/json" \
     -d '{"username":"admin", "password":"password123"}'
```

**Contoh Response (Berhasil - 201 Created):**
```json
{
  "message": "User registered successfully",
  "user_id": 1
}
```

### 2. Login Pengguna (`POST /login`)
Endpoint publik ini digunakan untuk mencocokkan kredensial akun. Jika cocok, sistem akan mengeluarkan string _token_ JWT yang valid.

**Contoh Request (cURL):**
```bash
curl -X POST http://localhost:8080/login \
     -H "Content-Type: application/json" \
     -d '{"username":"admin", "password":"password123"}'
```

**Contoh Response (Berhasil - 200 OK):**
```json
{
  "message": "Login successful",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZ...<string-token-jwt-anda>..."
}
```

### 3. Akses Dashboard Terlindungi (`GET /api/v1/dashboard`)
Endpoint ini **wajib** menyertakan token JWT pada _header_ HTTP `Authorization` dengan format `Bearer <token>`. Jika token tidak valid, dimodifikasi, atau kedaluwarsa, akses akan langsung ditolak.

**Contoh Request (cURL):**
```bash
# Ganti <token-jwt-anda> dengan token aktual dari respon /login
curl -X GET http://localhost:8080/api/v1/dashboard \
     -H "Authorization: Bearer <token-jwt-anda>"
```

**Contoh Response (Berhasil - 200 OK):**
```json
{
  "message": "Welcome to the protected dashboard",
  "user": "admin"
}
```

**Contoh Response (Gagal/Token Invalid - 401 Unauthorized):**
```json
{
  "error": "Invalid or expired token"
}
```
