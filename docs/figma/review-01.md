# Review 1: Frontend CheckInly (Landing Page, Auth, Admin Sederhana)

| Item | Keterangan |
| --- | --- |
| Ruang lingkup | Landing page `/`, admin sederhana `/admin`, login/register yang berfungsi, komponen navbar & footer reusable, setup axios |
| File backend yang diubah | **Hanya** `backend/core/routes/view.go` |
| Folder yang diubah | `frontend/` (+ dokumen ini) |
| Stack | HTML + CSS + JavaScript vanilla, Tailwind CDN, axios CDN, Go Fiber `html/v2` template |
| Status verifikasi | Template dirender dengan engine Go asli, alur axios diuji di browser, screenshot 390/768/1440/1920 diperiksa |

---

## Daftar isi

1. [Ringkasan perubahan](#1-ringkasan-perubahan)
2. [Batasan yang dipatuhi](#2-batasan-yang-dipatuhi)
3. [Perubahan `view.go`](#3-perubahan-viewgo)
4. [Struktur folder & peta file](#4-struktur-folder--peta-file)
5. [Alur render halaman](#5-alur-render-halaman)
6. [Komponen reusable: navbar & footer](#6-komponen-reusable-navbar--footer)
7. [Landing page `/`](#7-landing-page-)
8. [Axios (`globals.js`)](#8-axios-globalsjs)
9. [Login & register](#9-login--register)
10. [Admin `/admin`](#10-admin-admin)
11. [Design system](#11-design-system)
12. [Responsivitas](#12-responsivitas)
13. [Verifikasi yang sudah dilakukan](#13-verifikasi-yang-sudah-dilakukan)
14. [Temuan di backend (tidak diubah)](#14-temuan-di-backend-tidak-diubah)
15. [File yang dihapus / dipindah](#15-file-yang-dihapus--dipindah)
16. [Pratinjau Figma Make (di luar aplikasi Go)](#16-pratinjau-figma-make-di-luar-aplikasi-go)
17. [Cara menjalankan & checklist QA reviewer](#17-cara-menjalankan--checklist-qa-reviewer)
18. [Keterbatasan & langkah berikutnya](#18-keterbatasan--langkah-berikutnya)

---

## 1. Ringkasan perubahan

Kondisi frontend sebelum review ini **tidak bisa berjalan di Go Fiber**:

| Masalah sebelumnya | Dampak | Perbaikan |
| --- | --- | --- |
| `layouts/main.html` memuat `/static/css/global.css`, padahal file bernama `globals.css` | Seluruh style global 404 | Path diperbaiki ke `globals.css` |
| `static/js/app.js` adalah router SPA yang `fetch("/view/…")` | Fiber tidak melayani folder `view/` → semua halaman error "Halaman belum dapat dimuat" | Dihapus. Halaman kini dirender server oleh Fiber |
| `static/js/auth.js` tidak pernah dimuat oleh layout | Form login tidak melakukan apa pun | Dipindah ke `static/js/pages/auth/auth.js` dan dimuat oleh halaman login/register |
| Form register `action="/api/v1/auth/register"` dengan field `name`, `phone`, `password_confirmation` | Tidak cocok dengan DTO backend (`username`, `no_telp`, `confirm_password`) → selalu 422 | Form ditulis ulang, dikirim via axios dengan payload sesuai DTO |
| Login/register memakai kelas Tailwind kustom (`bg-hotel-950`, `auth-input`, …) yang tidak pernah didefinisikan | Halaman auth tampil tanpa gaya | Ditulis ulang dengan design system CheckInly |
| `navbar.js` lama membuat DOM manual & `navbar.html` berisi data dummy (`fkhrl`) | Navbar tidak reusable, data tidak sinkron dengan server | Navbar kini Go template (`layouts/navbar.html`) + JS mount ke `[data-navbar]` |

Yang dibangun pada review ini:

- **Landing page `/`** lengkap: hero, tentang hotel, alur check-in/check-out, pilihan kamar (data asli dari API via axios), CTA penutup.
- **Navbar & footer reusable** (1 komponen masing-masing), ditaruh di halaman cukup dengan `<div data-navbar></div>` / `<div data-footer></div>`.
- **Axios** global (`window.api`) dengan refresh token otomatis dan pesan error bahasa Indonesia.
- **Login** yang **selalu redirect ke `redirect_url`** dari backend; **register** yang langsung login otomatis lalu juga mengikuti `redirect_url`.
- **Admin** versi sederhana (sesuai permintaan: "cukup admin gitu saja").

---

## 2. Batasan yang dipatuhi

| Batasan | Cara memastikan |
| --- | --- |
| Tidak mengubah backend kecuali `view.go` | `diff -rq backend <arsip-asli>/backend` → satu-satunya perbedaan: `backend/core/routes/view.go` |
| Hanya mengedit `frontend/` | Semua file baru/ubah berada di `frontend/` (lihat §4 dan §15) |
| Hanya landing page; admin sederhana | Tidak ada halaman `/rooms`, check-in, reservasi, atau CMS. CTA "Lihat daftar kamar" mengarah ke `#kamar` di landing page agar tidak 404 |
| Axios harus bekerja | Diuji di browser: GET rooms/categories, login (salah & benar), logout, register (§13) |
| Login selalu redirect ke `redirect_url` | `auth.js → loginAndRedirect()` memanggil `window.location.assign(response.data.data.redirect_url)` |
| Tanpa framework (React/Next, dsb.) | HTML/CSS/JS vanilla, Tailwind & axios via CDN |

> Catatan path: permintaan menyebut `/backend/routes/view.go`; di repository file tersebut berada di `backend/core/routes/view.go`.

---

## 3. Perubahan `view.go`

Perubahan hanya **nama template** (mengikuti struktur folder per route) dan **judul halaman** (brand CheckInly). Middleware, urutan route, dan group tidak diubah.

```diff
 var (
 	Layout = "layouts/main"
 	Auth   = "pages/auth"
+	Home   = "pages/home"
+	Admin  = "pages/admin"
 )

 fe.Get("/", func(c *fiber.Ctx) error {
 	return c.Render(
-		"pages/index",
-		handlers.RenderData(c, "Hotelku"),
+		Home+"/index",
+		handlers.RenderData(c, "CheckInly | Hotel Butik di Jakarta Pusat"),
 		Layout,
 	)
 })

-	handlers.RenderData(c, "Masuk | Hotelku"),
+	handlers.RenderData(c, "Masuk | CheckInly"),

-	handlers.RenderData(c, "Buat Akun | Hotelku"),
+	handlers.RenderData(c, "Buat Akun | CheckInly"),

-	"pages/admin",
-	handlers.RenderData(c, "Dashboard | Hotelku"),
+	Admin+"/index",
+	handlers.RenderData(c, "Dashboard Admin | CheckInly"),
```

| Route | Middleware (tidak berubah) | Template | Judul |
| --- | --- | --- | --- |
| `GET /` | `SetUserData` (group) | `pages/home/index` | CheckInly \| Hotel Butik di Jakarta Pusat |
| `GET /login` | `SetUserData` + `RedirectIfAuthed` | `pages/auth/login` | Masuk \| CheckInly |
| `GET /register` | `SetUserData` | `pages/auth/register` | Buat Akun \| CheckInly |
| `GET /admin` | `SetUserData` + `AdminOnly` | `pages/admin/index` | Dashboard Admin \| CheckInly |
| `GET /api-playground` | `SetUserData` | `playground/api` (tanpa layout) | tidak diubah |

`gofmt -l backend/core/routes/view.go` → tidak ada output (format valid).

---

## 4. Struktur folder & peta file

```text
frontend/
├── public/images/
│   ├── Lobby.jpg              (asli, 6000×4000, 3,5 MB, tidak dipakai langsung)
│   ├── lobby-1920.jpg         BARU: versi web 1920px (≈300 KB)
│   ├── lobby-900.jpg          BARU: versi web 900px (≈80 KB) untuk mobile/srcset
│   └── brand.jpg              (asli, placeholder "HOTEL LOGO", tidak dipakai)
├── static/
│   ├── css/
│   │   ├── globals.css        token desain, reset, tipografi, tombol, badge, form, alert
│   │   ├── components.css     brand, navbar, footer, toast
│   │   └── pages/
│   │       ├── home/home.css  khusus landing page "/"
│   │       ├── auth/auth.css  khusus /login & /register
│   │       └── admin/admin.css khusus /admin
│   └── js/
│       ├── tailwind.config.js konfigurasi Tailwind CDN (preflight off + warna brand)
│       ├── globals.js         axios (window.api), error helper, toast, currentUser
│       ├── components/
│       │   ├── navbar.js      mount navbar ke [data-navbar], menu mobile, aktif, logout
│       │   └── footer.js      mount footer ke [data-footer]
│       └── pages/
│           ├── home/home.js   data kamar & kategori via axios, filter, state
│           └── auth/auth.js   validasi, login, register, toggle kata sandi
└── view/
    ├── layouts/
    │   ├── main.html          layout HTML penuh, {{ embed }}, <template> komponen
    │   ├── navbar.html        markup navbar (Go template, kondisi login/role)
    │   └── footer.html        markup footer
    ├── pages/
    │   ├── home/index.html    "/"
    │   ├── auth/login.html    "/login"
    │   ├── auth/register.html "/register"
    │   └── admin/index.html   "/admin"
    ├── playground/api.html    (tidak diubah)
    └── sandbox/room-list.html (tidak diubah)
```

### Peta: route → file yang dipakai

| Route | View (HTML) | CSS | JS | Data |
| --- | --- | --- | --- | --- |
| `/` | `layouts/main.html` → `pages/home/index.html` + `layouts/navbar.html` + `layouts/footer.html` | `globals.css`, `components.css`, `pages/home/home.css` | `globals.js`, `components/navbar.js`, `components/footer.js`, `pages/home/home.js` | `RenderData` (auth) + `GET /api/v1/rooms`, `GET /api/v1/categories` |
| `/login` | `layouts/main.html` → `pages/auth/login.html` + navbar | `globals.css`, `components.css`, `pages/auth/auth.css` | `globals.js`, `navbar.js`, `pages/auth/auth.js` | `POST /api/v1/auth/login` |
| `/register` | `layouts/main.html` → `pages/auth/register.html` + navbar | sama dengan login | sama dengan login | `POST /api/v1/auth/register`, lalu `POST /api/v1/auth/login` |
| `/admin` | `layouts/main.html` → `pages/admin/index.html` + navbar + footer | `globals.css`, `components.css`, `pages/admin/admin.css` | `globals.js`, `navbar.js`, `footer.js` | `RenderData` saja |

Konvensi: **satu route = satu folder** di `view/pages/<route>/`, `static/css/pages/<route>/`, `static/js/pages/<route>/`. Asset khusus halaman dimuat dari dalam file halaman itu sendiri (lihat §5).

---

## 5. Alur render halaman

```text
Request GET /
  └─ view.go: SetUserData → c.Render("pages/home/index", RenderData(c, title), "layouts/main")
       └─ layouts/main.html
            ├─ <head>: font, Tailwind CDN + tailwind.config.js, globals.css, components.css,
            │          axios CDN (defer), globals.js (defer), navbar.js (defer), footer.js (defer)
            ├─ <body data-user-id data-username data-email data-phone-num data-role data-is-authed>
            ├─ <template id="tpl-navbar">{{ template "layouts/navbar" . }}</template>
            ├─ <template id="tpl-footer">{{ template "layouts/footer" . }}</template>
            └─ {{ embed }}  ← isi pages/home/index.html
                   ├─ <link rel="stylesheet" href="/static/css/pages/home/home.css">
                   ├─ <script defer src="/static/js/pages/home/home.js">
                   ├─ <div data-navbar></div>
                   ├─ <main id="konten"> … </main>
                   └─ <div data-footer></div>
```

Urutan eksekusi script (semua `defer`, sehingga berjalan **berurutan** setelah HTML selesai di-parse):

1. `axios.min.js` (CDN) → `window.axios`
2. `globals.js` → `window.api`, `window.getApiErrorMessage`, `window.showToast`, `window.currentUser`
3. `components/navbar.js` → clone `#tpl-navbar` ke setiap `[data-navbar]`
4. `components/footer.js` → clone `#tpl-footer` ke setiap `[data-footer]`
5. Script halaman (`home.js` / `auth.js`) karena berada di `<body>` setelah `<head>`

Mengapa navbar memakai `<template>` + `{{ template }}`:

- Data user (username, role) **dirender server** oleh Go, jadi tidak ada data dummy dan tidak ada "kedip" teks.
- Tetap memenuhi kontrak "taruh `<div data-navbar></div>` maka navbar muncul". Halaman tanpa div tersebut tidak menampilkan navbar.
- Isi `<template>` tidak ditampilkan browser sebelum di-clone.

Kontrak data dari `handlers.RenderData` yang dipakai frontend (tidak diubah):

| Key | Dipakai di |
| --- | --- |
| `.Title` | `<title>` |
| `.CSRFToken` | `<meta name="csrf-token">` (saat ini selalu kosong, lihat §14) |
| `.Username`, `.UserEmail`, `.UserNoTelp`, `.UserRole`, `.UserID`, `.IsAuthed` | atribut `data-*` pada `<body>`, navbar, CTA kondisional, halaman admin |

---

## 6. Komponen reusable: navbar & footer

### 6.1 Navbar

| | |
| --- | --- |
| Markup | `frontend/view/layouts/navbar.html` |
| Style | `frontend/static/css/components.css` (bagian *Navbar*) |
| Logic | `frontend/static/js/components/navbar.js` |
| Pemakaian | `<div data-navbar></div>` di file halaman |

Isi navbar:

| Bagian | Guest | Role `user` | Role `admin` |
| --- | --- | --- | --- |
| Logo CheckInly → `/` | ✓ | ✓ | ✓ |
| Link section: Beranda, Tentang, Kamar, Kontak (`/#…`) | ✓ | ✓ | ✓ |
| Link "Dashboard" → `/admin` | – | – | ✓ |
| Info akun (ikon user, username, label peran) | – | "Tamu" | "Administrator" |
| Tombol keluar (ikon) | – | ✓ | ✓ |
| Tombol "Daftar" & "Masuk" | ✓ | – | – |

Label peran dipetakan di template: `admin → Administrator`, `user → Tamu`, `cashier → Kasir`, lainnya tampil apa adanya.

Perilaku (`navbar.js`):

- **Status aktif**
  - Di `/`, link aktif mengikuti section yang sedang terlihat (*scroll-spy*). Saat menyentuh dasar halaman, "Kontak" aktif. Footer memiliki `id="kontak"`.
  - Di halaman lain, link aktif dicocokkan dengan `data-nav-path` (mis. `/admin` → "Dashboard").
  - Link aktif diberi `aria-current`.
- **Menu mobile (≤960px)**: tombol hamburger membuka panel dropdown (`aria-expanded` dan `aria-label` diperbarui). Panel tertutup saat link diklik, tombol `Escape` ditekan, ada klik di luar panel, atau layar melebar ke >960px. Untuk guest, tombol Daftar/Masuk pindah ke dalam panel.
- **Logout**: klik `[data-logout]` memanggil `POST /api/v1/auth/logout` via axios, lalu redirect ke `/login`. Jika gagal, muncul toast error dan tombol aktif kembali.

### 6.2 Footer

| | |
| --- | --- |
| Markup | `frontend/view/layouts/footer.html` |
| Style | `components.css` (bagian *Footer*) |
| Logic | `frontend/static/js/components/footer.js` (hanya clone template) |
| Pemakaian | `<div data-footer></div>` |

Isi footer: brand dan deskripsi, daftar section halaman (Beranda, Tentang hotel, Pilihan kamar, Kontak), alamat (`<address>`), telepon (`tel:`), email (`mailto:`), media sosial (Instagram, Facebook, X, TikTok; ikon SVG dengan `aria-label`), jam resepsionis, copyright.

---

## 7. Landing page `/`

File: `view/pages/home/index.html`, `static/css/pages/home/home.css`, `static/js/pages/home/home.js`.

### 7.1 Section

| # | Section | id / selector | Isi | Server/JS |
| --- | --- | --- | --- | --- |
| 1 | Hero | `#beranda`, `.hero` | Foto full-bleed, eyebrow lokasi, judul persuasif "Singgah sejenak. Pulang dengan cerita.", deskripsi, CTA "Lihat daftar kamar" (`#kamar`), CTA kedua kondisional, bar fakta: alamat, jam check-in/out, total kamar, jumlah kelas kamar | Statistik diisi `home.js` |
| 2 | Tentang | `#tentang`, `.about` | Deskripsi panjang: berdiri 12 Maret 2018, sejarah, filosofi layanan, sistem digital 2024. Empat fakta (2018, 24 jam, 5 menit ke MRT, 100% bebas asap rokok). CTA ke login & lihat daftar kamar | Server (kondisional login) |
| 3 | Alur reservasi | `.flow` | Foto lobi (`/images/lobby-*.jpg`), check-in 3 langkah dan check-out 2 langkah | Statis |
| 4 | Pilihan kamar | `#kamar`, `.rooms` | Chip filter kelas kamar, grid kartu kamar (maks. 6 = 3 kolom × 2 baris), state loading, kosong, dan error | `home.js` via axios |
| 5 | CTA penutup | `.closing` | Ajakan membuat akun / masuk (guest) atau lihat kamar (sudah login) | Server (kondisional) |
| – | Footer | `[data-footer]` → `#kontak` | Komponen footer | `footer.js` |

CTA kondisional (Go template):

| Lokasi | Guest | User | Admin |
| --- | --- | --- | --- |
| Hero (tombol ke-2) | "Masuk untuk reservasi" → `/login` | (tidak ada) | "Buka dashboard" → `/admin` |
| Tentang | "Masuk ke akun" + "Lihat daftar kamar" | "Lihat daftar kamar" | "Lihat daftar kamar" + "Buka dashboard" |
| CTA penutup | "Buat akun gratis" + "Masuk" | "Lihat daftar kamar" | "Lihat daftar kamar" |

### 7.2 Data via axios (`home.js`)

```js
Promise.allSettled([
  window.api.get("/rooms",      { params: { page: 1, limit: 100 } }),
  window.api.get("/categories", { params: { page: 1, limit: 100 } }),
]);
```

| Data | Sumber | Ditampilkan sebagai |
| --- | --- | --- |
| Total kamar | `rooms.meta.total_row` | Hero → "Total kamar" |
| Jumlah kelas | `categories.meta.total_row` | Hero → "Kelas kamar" |
| Kategori | `categories.data[].name` (+ hitungan kamar per kategori dari data rooms) | Chip filter: "Semua (6)", "Standard Room (2)", … |
| Kamar | `rooms.data[]` | Kartu kamar |

Field kamar yang dipakai (dari `dto.RoomResponse`): `room_number`, `description`, `thumbnail_url`, `room_status`, `price_per_day`, `category.name`.

Aturan tampilan kartu:

- Urutan: kamar `available` lebih dulu, lalu urut `room_number`. Backend mengurutkan berdasarkan UUID sehingga urutannya acak.
- Badge status: `available` → "Tersedia" (hijau), `occupied` → "Terisi" (oranye), `maintenance` → "Perawatan" (maroon).
- Harga: `Intl.NumberFormat("id-ID", { currency: "IDR" })` → "Rp 350.000 / malam".
- Gambar: `thumbnail_url`. Jika kosong atau gagal dimuat, memakai `/images/lobby-900.jpg`.
- Semua teks dari API diisi dengan `textContent` lewat `<template id="tpl-room-card">` (aman dari XSS, tanpa `innerHTML` untuk data API).

State:

| Kondisi | Tampilan |
| --- | --- |
| Memuat | 3 kartu skeleton + shimmer, statistik hero shimmer, `aria-busy="true"` |
| Sukses | Kartu kamar + chip filter |
| `GET /rooms` → **404** | Dianggap "belum ada kamar" (backend membalas 404 jika kosong): pesan "Kamar sedang disiapkan", total kamar `0` |
| Error lain / jaringan | Pesan dari `getApiErrorMessage` + tombol **Coba lagi** |
| `GET /categories` gagal | Chip dibentuk dari data kamar; statistik kelas "—" |
| Filter tanpa hasil | "Belum ada kamar di kelas ini" |
| Axios gagal dimuat dari CDN | Pesan "Komponen jaringan gagal dimuat…" |

---

## 8. Axios (`globals.js`)

Konfigurasi `window.api`:

```js
axios.create({
  baseURL: "/api/v1",
  timeout: 10000,
  withCredentials: true,              // cookie access_token & refresh_token ikut terkirim
  headers: { Accept: "application/json" /* + X-CSRF-Token jika ada */ },
});
```

| Fitur | Detail |
| --- | --- |
| CDN | `https://cdn.jsdelivr.net/npm/axios@1.20.0/dist/axios.min.js` (sudah dicek: HTTP 200, `axios.VERSION === "1.20.0"`) |
| CSRF | Header `X-CSRF-Token` hanya dikirim jika `<meta name="csrf-token">` berisi nilai valid. Saat ini nilainya kosong (§14), jadi header tidak dikirim |
| Refresh token | Interceptor: jika respons **401** (bukan dari `/auth/login`, `/auth/register`, `/auth/refresh`), panggil `POST /auth/refresh` sekali lalu ulangi request. Request paralel diantrekan selama refresh. Jika refresh gagal, redirect ke `/login` (kecuali sudah di `/login`) |
| Instance refresh | `refreshApi` terpisah tanpa interceptor (mencegah loop) |
| Perbaikan dari kode lama | `Accept: "applications/json"` (typo di dokumentasi lama) → `application/json` |

### Helper global

| Helper | Fungsi |
| --- | --- |
| `window.getApiErrorMessage(error, fallback)` | Mengubah error axios menjadi pesan bahasa Indonesia |
| `window.showToast(message, "info" \| "error")` | Notifikasi pojok kanan bawah, 4 detik, `role="status"` / `role="alert"` |
| `window.currentUser` | `{ isAuthed, id, username, email, phone, role }` dari `data-*` di `<body>` (beku/`Object.freeze`) |

Pemetaan pesan backend:

| Pesan backend | Ditampilkan |
| --- | --- |
| `wrong identity or password` | Username/email atau kata sandi salah. |
| `require login`, `token specified is not valid` | Sesi Anda telah berakhir. Silakan masuk kembali. |
| `require admin access` | Halaman ini khusus administrator. |
| `require user access` | Fitur ini khusus akun tamu. |
| `password and confirm password mismatch` | Konfirmasi kata sandi tidak sama. |
| `duplicate value: …` | Username atau email sudah terdaftar. |
| `data not found` | Data tidak ditemukan. |
| `internal server error happened` | Terjadi kendala di server. Coba beberapa saat lagi. |
| `Invalid body request` | Format data yang dikirim tidak valid. |
| Validasi `X is required`, `X must be at least N characters`, `… at most N …`, `X is invalid` (bisa digabung koma) | Diterjemahkan per field, mis. "Username/email maksimal 32 karakter." |
| Tanpa respons (server mati/offline) | Tidak dapat terhubung ke server. Periksa koneksi Anda lalu coba lagi. |
| Timeout | Server terlalu lama merespons. Coba lagi. |

---

## 9. Login & register

File: `view/pages/auth/login.html`, `view/pages/auth/register.html`, `static/css/pages/auth/auth.css`, `static/js/pages/auth/auth.js`.

Layout: navbar di atas, **form di kiri dan visual dekoratif di kanan**. Visual login (foto lobi lokal) dan register (Suite Room + gradasi maroon) **berbeda** agar tidak tertukar. Di layar ≤960px visual menjadi banner di atas form.

### 9.1 Login (selalu ikut `redirect_url`)

```js
// auth.js
const loginAndRedirect = async (identity, password) => {
  const response = await window.api.post("/auth/login", { identity, password });
  const redirectURL = response.data?.data?.redirect_url;
  window.location.assign(redirectURL || "/");
};
```

| Langkah | Detail |
| --- | --- |
| Validasi klien | `identity` wajib, 3–32 karakter (mengikuti `dto.LoginPayload`), `password` wajib, min. 8. Error ditampilkan per field (`aria-invalid`, `aria-describedby`) dan fokus pindah ke field pertama yang salah |
| Request | `POST /api/v1/auth/login` `{ identity, password }`. `identity` boleh username atau email |
| Sukses | Backend menyetel cookie dan mengembalikan `data.redirect_url` (`/admin` untuk admin, `/` untuk lainnya). Frontend **selalu** `location.assign(redirect_url)`. Fallback `/` hanya jika field tidak ada |
| Gagal | Alert merah di atas form berisi pesan terjemahan. Tombol aktif kembali |
| Loading | Tombol disabled + spinner + teks "Memproses…". Tetap loading saat browser berpindah halaman (mencegah klik ganda) |

### 9.2 Register (+ login otomatis)

| Langkah | Detail |
| --- | --- |
| Field | `username` (3–32), `email` (format email), `no_telp` (wajib di DTO; angka/`+`, 8–16), `password` (min. 8), `confirm_password` (harus sama), checkbox persetujuan |
| Request 1 | `POST /api/v1/auth/register` `{ username, email, no_telp, password, confirm_password }` (sesuai `dto.RegisterUserNewPayload`) |
| Request 2 | Jika sukses (201), alert hijau "Akun berhasil dibuat…", lalu login otomatis dengan `username` + `password` → **ikut `redirect_url`** |
| Jika login otomatis gagal | Redirect ke `/login` (akun sudah tercipta) |
| Error | 409 duplikat → "Username atau email sudah terdaftar.", 400 mismatch, 422 validasi → pesan terjemahan |

Fitur tambahan: tombol tampilkan/sembunyikan kata sandi (`aria-pressed`, label dinamis) di semua field kata sandi.

---

## 10. Admin `/admin`

Sesuai batasan, halaman admin dibuat **sederhana**: `view/pages/admin/index.html` + `static/css/pages/admin/admin.css`.

- Navbar (link "Dashboard" aktif) dan footer.
- Sapaan "Halo, {{ .Username }}." serta kartu info akun: username, email, nomor telepon, peran.
- Catatan bahwa panel manajemen data (kamar, kategori, pengguna, check-in, check-out, pembayaran) akan menyusul.
- Proteksi tetap dari backend (`AdminOnly`): guest → `/login`, non-admin → halaman sebelumnya / `/`.

---

## 11. Design system

Tema: clean light mode minimalis, aksen maroon, secondary oranye (analog), info biru (split-complementary).

| Token | Nilai | Penggunaan | Kontras di putih |
| --- | --- | --- | --- |
| `--ink` | `#231f20` | Teks utama | 16,1 : 1 |
| `--muted` | `#6b6264` | Teks sekunder | 5,9 : 1 (AA) |
| `--brand` | `#9d1f32` | Primary (tombol, link, eyebrow) | 7,9 : 1 (AAA) |
| `--brand-dark` | `#7a1626` | Hover primary | 10,6 : 1 |
| `--accent` | `#e9783d` | Oranye dekoratif (gradasi CTA) | dekoratif saja |
| `--accent-text` | `#a8471a` | Oranye untuk teks (label kategori) | 5,2 : 1 (AA) |
| `--blue` | `#2f5d75` | Avatar akun | 7,0 : 1 |
| `--soft` | `#faf6f4` | Surface hangat | – |
| `--line` | `#ebe5e5` | Border | – |

Teks putih di atas hero/visual selalu berada di atas scrim gelap (gradien hingga 86% opasitas).

| Aspek | Nilai |
| --- | --- |
| Font | Plus Jakarta Sans 400–800 (Google Fonts) |
| Hierarki | `.display` clamp(40–88px)/800, `.heading` clamp(30–48px)/800, `.lead` 16–19px, body 16px, label 12–14px |
| Radius | 8px (tombol, input), 12px (kartu), 16px (gambar besar), 999px (chip/badge) |
| Spacing | kelipatan 8px (section 96px desktop / 64px mobile, gap 8/16/24/32/48) |
| Lebar konten | `.shell` maks. 1280px, margin 24px (16px di mobile) |
| Tailwind | CDN aktif dengan `preflight: false` (reset dari `globals.css`) dan warna `brand`, `accent`, `ink`, `muted` siap dipakai sebagai utility |

Aksesibilitas: skip link "Lewati ke konten utama", landmark (`header`, `nav`, `main#konten`, `footer`), `aria-labelledby` per section, focus ring 3px, target sentuh ≥40px, `prefers-reduced-motion` dihormati, gambar dekoratif `alt=""`, gambar konten memiliki alt deskriptif, status tidak hanya warna (ada teks).

---

## 12. Responsivitas

Breakpoint: `≤560px`, `≤640px`, `≤767px`, `≤960px`, `≤1100px`, `≥1680px`.

| Lebar | Navbar | Hero | Tentang | Alur | Grid kamar | Auth |
| --- | --- | --- | --- | --- | --- | --- |
| **390px** | Hamburger, avatar saja | CTA full-width, fakta: alamat (penuh), 2 kolom, 1 penuh | 1 kolom | Foto 300px di atas | 1 kolom, chip scroll horizontal | Banner 168px + form 1 kolom |
| **768px** | Hamburger + chip akun | Fakta 2×2 | 1 kolom | Foto 420px di atas | 2 kolom | Banner 220px + form 2 kolom per baris |
| **1440px** | Menu penuh | Fakta 4 kolom | 2 kolom | Foto bleed ke kiri | 3 kolom | Split 50/50 |
| **1920px** | Menu penuh | min-height 900px | 2 kolom (maks. 1280px) | Foto bleed ke kiri | 3 kolom | Split, visual lebih lebar |

---

## 13. Verifikasi yang sudah dilakukan

### 13.1 Render dengan engine Go asli

Dibuat harness sementara di luar repo (`/tmp/verify`, tidak di-commit) memakai **`gofiber/fiber/v2 v2.52.16` + `gofiber/template/html/v2 v2.1.3`** (versi sama dengan `go.mod`), merender `frontend/view` dengan layout `layouts/main`, serta static `/static` dan `/images` seperti `main.go`.

| Role \ Route | `/` | `/login` | `/register` | `/admin` |
| --- | --- | --- | --- | --- |
| Guest | 200 | 200 | 200 | 303 → `/login` |
| User (`fkhrl`) | 200 | 303 → `/` | 200 | 303 → `/` |
| Admin | 200 | 303 → `/` | 200 | 200 |

Hasil lain:

- `{{ template "layouts/navbar" . }}` di dalam `<template>` berhasil diparse dan dirender.
- Tidak ada `<no value>` / `<nil>` di output; `CSRFToken` nil dirender sebagai `content=""`.
- Navbar sesuai role: guest (Masuk/Daftar), user (`fkhrl`, "Tamu", logout), admin ("Administrator", link Dashboard).
- Semua asset yang direferensikan template → **HTTP 200** (CSS, JS, gambar).
- `node --check` lolos untuk seluruh file JS.

### 13.2 Alur axios di browser

| Skenario | Hasil |
| --- | --- |
| `window.axios.VERSION` | `1.20.0`; `window.api.defaults.baseURL = "/api/v1"`, `withCredentials = true` |
| Landing: `GET /rooms` + `GET /categories` | Statistik "6" kamar / "3" kelas; 6 kartu; chip "Semua 6, Standard Room 2, Deluxe Room 2, Suite Room 2" |
| Login password salah | 401 → alert "Username/email atau kata sandi salah.", tidak redirect |
| Login `fkhrl` / `User12345` | `redirect_url = "/"` → halaman `/`, navbar "fkhrl · Tamu" |
| Login `admin` / `Admin12345` | `redirect_url = "/admin"` → halaman admin "Halo, admin.", nav "Dashboard" aktif |
| Logout (klik ikon) | `POST /auth/logout` 204 → `/login` sebagai guest |
| Register password tidak sama | Validasi klien "Konfirmasi kata sandi tidak sama." |
| Register user yang sudah ada | 409 → "Username atau email sudah terdaftar." |
| Register akun baru | 201 → login otomatis → `redirect_url = "/"` → navbar "tamubaru · Tamu" |

Catatan: pengujian browser memakai API tiruan dengan kontrak response yang sama dengan backend (§16), karena PostgreSQL tidak tersedia di lingkungan review. Reviewer disarankan mengulang checklist §17 dengan backend asli.

### 13.3 Screenshot responsif

Diambil dengan Chromium headless dari harness Go di 390, 768, 1440, dan 1920px untuk `/`, serta 390 dan 1440px untuk `/login` dan `/register`. Dua masalah ditemukan dan diperbaiki:

1. Chip filter terbungkus ke baris kedua di desktop → kolom judul dibatasi 620px, chip `flex: none`.
2. Di mobile, chip "Semua" terpotong di kiri karena `justify-content: flex-end` pada kontainer scroll → di-reset ke `flex-start` pada ≤960px.

---

## 14. Temuan di backend (tidak diubah)

Temuan berikut **tidak diperbaiki** karena di luar izin perubahan. Frontend sudah dibuat tahan terhadapnya.

| # | Lokasi | Temuan | Dampak | Penanganan frontend / saran |
| --- | --- | --- | --- | --- |
| 1 | `main.go` | Tidak ada middleware CSRF, sehingga `c.Locals("csrf")` selalu nil | `<meta name="csrf-token">` kosong | `globals.js` hanya mengirim `X-CSRF-Token` jika ada nilainya. Saran: pasang middleware CSRF Fiber dan isi `configs.CtxCsrfKey` |
| 2 | `handlers/user_handler.go → Me` + `routes/api.go` | `POST /auth/me` memakai `GetUserFromLocals`, tetapi route API tidak memakai `SetUserData` → `user` nil → **panic nil pointer** (dibalas 500 oleh `recover`) | Endpoint `me` tidak dapat dipakai | Frontend **tidak** memanggil `/auth/me`; data user diambil dari `RenderData`. Saran: tambah `SetUserData` atau set locals di `ApiRequireLogin` |
| 3 | `handlers/room_handler.go → GetAllRoom` | Daftar kosong dibalas **404 "data not found"** | Klien harus membedakan "kosong" dan "error" | `home.js` memperlakukan 404 sebagai kosong. Saran: balas 200 dengan `data: []` |
| 4 | `dto.LoginPayload` | `identity` `max=32` | Email lebih dari 32 karakter tidak bisa login | Validasi klien `maxlength=32` + pesan jelas. Saran: naikkan batas atau validasi terpisah untuk email |
| 5 | `docs/designs/ROUTING.md` vs `routes/api.go` | Dokumentasi menulis `GET /auth/refresh` dan `GET /auth/me`, kode memakai `POST` | Potensi salah pakai | Frontend memakai `POST /auth/refresh` (sesuai kode) |
| 6 | `repositories/room_repo.go → FindAll` | `ORDER BY rooms.id DESC` (UUID) | Urutan kamar acak | `home.js` mengurutkan di klien. Saran: `ORDER BY room_number` |
| 7 | `docs/08_TAILWIND_AND_AXIOS.md` | Contoh header `Accept: "applications/json"` (typo) | – | `globals.js` memakai `application/json` |
| 8 | `maps/room_map.go` | `DeletedAt: &e.DeletedAt.Time` selalu non-nil (zero time) | Response berisi `deleted_at` "0001-01-01…" | Tidak dipakai frontend |

---

## 15. File yang dihapus / dipindah

| File lama | Status | Pengganti |
| --- | --- | --- |
| `frontend/static/js/app.js` | Dihapus (router SPA, tidak kompatibel dengan Fiber) | Render server + `components/*.js` |
| `frontend/static/js/navbar.js` | Dihapus | `static/js/components/navbar.js` + `view/layouts/navbar.html` |
| `frontend/static/js/auth.js` | Dipindah & ditulis ulang | `static/js/pages/auth/auth.js` |
| `frontend/static/css/pages/home.css` | Dipindah & ditulis ulang | `static/css/pages/home/home.css` |
| `frontend/view/pages/index.html` | Dipindah & ditulis ulang | `view/pages/home/index.html` |
| `frontend/view/pages/admin.html` | Dipindah & ditulis ulang | `view/pages/admin/index.html` |
| `frontend/static/css/globals.css`, `components.css`, `static/js/globals.js`, `view/layouts/*.html`, `view/pages/auth/*.html` | Ditulis ulang | path sama |
| `frontend/public/images/lobby-1920.jpg`, `lobby-900.jpg` | Baru | turunan dari `Lobby.jpg` |
| `frontend/static/js/tailwind.config.js`, `static/css/pages/auth/auth.css`, `static/css/pages/admin/admin.css`, `static/js/components/footer.js`, `static/js/pages/home/home.js` | Baru | – |

Tidak disentuh: `frontend/view/playground/api.html`, `frontend/view/sandbox/room-list.html`, `Lobby.jpg`, `brand.jpg`.

---

## 16. Pratinjau Figma Make (di luar aplikasi Go)

Agar halaman bisa dilihat di Figma Make (tanpa Go/PostgreSQL), `vite.config.ts` (file scaffolding Figma Make, **bukan** bagian aplikasi Go) mendapat plugin dev-only `checkinlyFiberPreview`:

- Merender `frontend/view` dengan subset Go template (`{{ .Field }}`, `if/else if/else/end`, `not`, `eq`, `template`, `embed`) dan menghapus komentar HTML seperti `html/template`.
- Meniru redirect `view.go` (`RedirectIfAuthed`, `AdminOnly`).
- Melayani `/static` dan `/images` seperti `main.go`.
- Mock `/api/v1` (`rooms`, `categories`, `auth/login|register|logout|refresh`) dari `backend/cmd/seed/seed.json` dengan format response yang sama (`success/status/message/data/meta`).

Paritas sudah dicek: output HTML pratinjau **identik** dengan engine Go asli (setelah normalisasi spasi) untuk semua kombinasi route × role. File `index.html` di root hanya entry build Vite. Keduanya aman diabaikan oleh reviewer backend dan tidak dipakai `main.go`.

---

## 17. Cara menjalankan & checklist QA reviewer

```bash
cp .env.example .env
make db-on && make migrate-up && make seed
make air            # buka http://127.0.0.1:3000
```

Akun seed: `admin` / `Admin12345` (admin), `fkhrl` / `User12345` (user).

Checklist:

- [ ] `/` sebagai guest: navbar menampilkan Daftar/Masuk; statistik hero terisi; 6 kartu kamar muncul; chip filter berfungsi.
- [ ] Scroll landing page: link navbar aktif berpindah Beranda → Tentang → Kamar → Kontak.
- [ ] Lebar 390px: hamburger membuka/menutup menu (klik link, `Esc`, klik di luar); chip filter bisa di-scroll.
- [ ] `/login` dengan password salah: alert merah, tetap di `/login`.
- [ ] Login `fkhrl`: diarahkan ke `/` (dari `redirect_url`); navbar "fkhrl · Tamu"; tidak ada link Dashboard.
- [ ] Buka `/login` saat sudah login: diarahkan keluar oleh `RedirectIfAuthed`.
- [ ] Buka `/admin` sebagai `fkhrl`: diarahkan oleh `AdminOnly`.
- [ ] Klik ikon keluar: kembali ke `/login`, navbar guest.
- [ ] Login `admin`: diarahkan ke `/admin`; "Halo, admin."; link Dashboard aktif.
- [ ] `/register` dengan data baru: akun tercipta, otomatis login, diarahkan ke `/`.
- [ ] `/register` dengan username/email yang sudah ada: "Username atau email sudah terdaftar."
- [ ] Hentikan server lalu klik "Coba lagi" di section kamar: pesan koneksi tampil.
- [ ] DevTools → Network: request ke `/api/v1/*` membawa cookie; tidak ada header `X-CSRF-Token` kosong.
- [ ] Lighthouse/axe: kontras teks lolos AA; tidak ada gambar konten tanpa alt.

---

## 18. Keterbatasan & langkah berikutnya

- Halaman `/rooms`, `/rooms/:id/check-in`, `/rooms/reserved`, dan CMS admin belum dibuat (di luar ruang lingkup review ini). Karena itu CTA "Lihat daftar kamar" mengarah ke `#kamar`. Setelah route `/rooms` tersedia, ganti `href` di `view/pages/home/index.html` (hero, tentang, CTA penutup).
- Kartu kamar di landing page belum memiliki tombol reservasi (menunggu halaman check-in).
- Tailwind CDN memberi peringatan "should not be used in production" di console. Untuk produksi, pertimbangkan Tailwind CLI menghasilkan CSS statis.
- Statistik "Total kamar" memakai `meta.total_row` (akurat), tetapi kartu dan filter memakai maksimal 100 kamar pertama (batas `limit` backend).
- Link media sosial masih mengarah ke halaman utama masing-masing platform (placeholder).
