# NEON DREAMS - Cyberpunk Portfolio 💻

**Penulis:** I. Uta - The Ghost in the Shell

## 📜 Deskripsi Proyek

Proyek ini adalah aplikasi portofolio pribadi bergaya Cyberpunk yang dikembangkan menggunakan **Go (Golang)** untuk *backend* server dan *templating*, serta **Bootstrap 5** dan **CSS Kustom** untuk antarmuka pengguna bergaya neon/terminal.

Aplikasi ini menggunakan Go's `net/http` untuk *routing* dan `html/template` untuk merender halaman, memuat data dari struct Go. Fitur utamanya adalah tema *Dark Mode* dan *Light Mode* yang dapat diubah menggunakan JavaScript dan Local Storage, serta efek visual *glitch* pada judul.

## 🚀 Fitur Utama

  * **Go Native HTTP Server:** Menggunakan pustaka standar Go untuk server web yang ringan dan cepat.
  * **Template Go:** Menggunakan `html/template` untuk menyajikan data portofolio secara dinamis.
  * **Tema Cyberpunk:** Menggunakan warna neon (biru/pink) dan font bergaya terminal (`Major Mono Display`, `Share Tech Mono`).
  * **Mode Gelap/Terang:** Tombol *toggle* mode dengan JavaScript yang menyimpan preferensi pengguna di Local Storage.
  * **Efek Glitch:** Animasi CSS murni pada judul utama.
  * **Siap Docker:** Dilengkapi `Dockerfile` multi-tahap untuk *deployment* yang efisien.

## 🛠️ Persyaratan

  * **Go (Golang)** versi 1.25 (untuk menjalankan secara lokal).
  * **Docker** (opsional, untuk *deployment*).

## ⬇️ Instalasi dan Menjalankan Secara Lokal

Anda dapat menjalankan server Go ini dengan langkah-langkah berikut:

### 1\. Struktur Folder

Pastikan struktur direktori Anda sesuai dengan apa yang diharapkan oleh `main.go`:

```
go-portfolio/
├── main.go               # Kode sumber server Go
├── templates/
│   ├── index.html        # Halaman utama
│   ├── about.html        # Halaman about
│   └── contact.html      # Halaman kontak
├── static/
│   ├── css/
│   │   └── style.css     # CSS kustom (Cyberpunk/Neon)
│   ├── js/
│   │   └── theme.js      # Logika beralih mode gelap/terang
│   └── icon/
│       └── favicon.ico   # Ikon situs (opsional)
├── go.mod                # File module Go
└── run.sh                # Script bash untuk menjalankan (opsional)
```

### 2\. Unduh Dependencies (Jika ada)

Meskipun proyek ini tidak menggunakan *external module* yang kompleks, Anda mungkin perlu menginisialisasi modul Go:

```bash
go mod init go-portfolio
go mod tidy
```

### 3\. Menjalankan Server

Jalankan file `main.go` dari direktori proyek:

```bash
go run main.go
```

Atau, jika Anda menggunakan `run.sh`:

```bash
bash run.sh
```

**Output Terminal:**

```
Server berjalan di http://localhost:8080
Tekan CTRL+C untuk menghentikan.
```

Akses aplikasi di *browser* Anda: **`http://localhost:8080`**

## 🐳 Deployment dengan Docker

Proyek ini dilengkapi dengan `Dockerfile` multi-tahap untuk membuat *image* Docker yang ramping dan efisien.

### 1\. Build Image Docker

Jalankan perintah berikut di direktori proyek:

```bash
docker build -t cyberpunk-portfolio .
```

### 2\. Menjalankan Container

Jalankan *image* yang sudah di-*build*, memetakan port `8080` container ke port `8080` *host*:

```bash
docker run -d -p 8080:8080 --name neon-dreams cyberpunk-portfolio
```

Akses aplikasi di *browser* Anda: **`http://localhost:8080`**

## 📂 Struktur File dan Fungsi Utama

### `main.go`

Ini adalah inti dari aplikasi:

| Komponen | Deskripsi |
| :--- | :--- |
| `PortfolioData` | Struct Go yang menyimpan semua data portofolio (Nama, Keahlian, Proyek, dll.). |
| `globalData` | Variabel global yang berisi data yang akan dirender di template. |
| `renderTemplate` | Fungsi *helper* untuk mem-parsing dan mengeksekusi template HTML. |
| `indexHandler`, `aboutHandler`, `contactHandler` | Fungsi *handler* Go yang merespons permintaan HTTP untuk setiap jalur. |
| `main` | Mengatur *routing* (`/`, `/about`, `/contact`), melayani file statis (`/static/`), dan memulai server di **Port 8080**. |

### `templates/*.html`

File-file HTML ini menggunakan sintaks *template* Go untuk menyuntikkan data:

  * **`{{.Name}}`, `{{.Title}}`:** Menampilkan nilai dari field struct `PortfolioData`.
  * **`{{range .Skills}} ... {{end}}`:** Iterasi melalui *slice* `Skills` untuk membuat *badge*.
  * **Navigasi:** Menggunakan Bootstrap 5 untuk tata letak dan navigasi yang responsif.

### `static/css/style.css`

Mendefinisikan tampilan Cyberpunk:

  * Mengimpor Google Fonts: `Major Mono Display` dan `Share Tech Mono`.
  * Variabel CSS (`--neon-blue`, `--neon-pink`).
  * Mengubah skema warna Bootstrap (misalnya, `text-warning` menjadi neon pink).
  * Menerapkan efek `text-shadow` neon pada judul.
  * Logika CSS untuk efek *glitch* pada elemen dengan class `.glitch-text`.
  * Mendefinisikan tampilan untuk class `.light-mode` yang diaktifkan oleh JavaScript.

### `static/js/theme.js`

Menangani logika *theme toggle*:

  * Mengecek **Local Storage** untuk mode tema terakhir yang disimpan.
  * Menambahkan `event listener` ke tombol `[ TOGGLE MODE ]`.
  * Saat diklik, beralih antara class `dark-mode` dan `light-mode` pada elemen `<body>`.
  * Menyimpan preferensi tema baru ke Local Storage.

### `Dockerfile`

Menggunakan *multi-stage build*:

1.  **STAGE 1 (`golang:1.25-alpine`)**: Meng-*compile* aplikasi Go menjadi *binary* statis (`/go-portfolio`).
2.  **STAGE 2 (`alpine:latest`)**: Membuat *image* produksi minimal. Hanya menyalin *binary* yang sudah dikompilasi, folder `templates`, dan `static` untuk menghasilkan *image* yang sangat kecil.