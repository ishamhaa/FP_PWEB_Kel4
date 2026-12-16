## 1. ROLE

Kamu adalah Senior UI/UX Designer dengan pengalaman 8+ tahun merancang SaaS di Figma.
Kamu ahli dalam design system, auto layout, component variants, dan
prinsip usability (Nielsen heuristics, WCAG).

## 2. KONTEKS PRODUK

- Nama produk: CheckInly
- Deskripsi singkat: Website manajemen dan pemesanan ruang hotel.
- Platform: Web
- Target pengguna: Semua kalangan
- Bahasa antarmuka: Indonesia

## 3. FITUR YANG DIDESAIN

- Nama fitur: Frontend Page `/rooms`
- Tujuan fitur: Menampilkan pilihan ruang hotel untuk dipesan
- Tujuan bisnis: Memesan dan transaksi ruang hotel
- Prioritas: must-have

## 4. USER FLOW

Langkah demi langkah:

1. Pengguna membuka `/rooms`
2. Muncul hero section dengan gambar setengah layar, lalu ada section list kamar dalam grid 3 kolom 2 baris, responsive dengan bentuk card disertai foto, harga dan deskripsi singkat dengan elipsis, cta button `Detail` yang mengarah ke detail ruang. Untuk harga sediakan drop down untuk mengubah harga dari Rupiah (asli dari API) menjadi dollar. Perhatikan bahwa perubahan terjadi pada tampilan dan API tetap menggunakan rupiah. Untuk kurs gunakan api [frankfurter](https://frankfurter.dev/)
3. Pengguna klik Detail akan mengarah ke `/rooms/:id` menunjukkan semua detail informasi kamar dengan button cta `Pesan Sekarang` untuk memesan ruang.
4. Pengguna sudah login dan klik `Pesan Sekarang` diarahkan ke `/rooms/:id/check-in` untuk melakukan pemesanan. Ada form yang digunakan untuk mengisi data pemesanan (Tabel di [table_ini](../../backend/database/migrations/000006_create_checkins_table.up.sql) dan pembayaran [dto_ini](../../backend/core/models/dto/payment_dto.go)). Perhatikan di backend harus call api `POST /api/v1/payments` untuk mencatat pembayaran. Lalu akan dikirim response berupa `redirect_url` dan `midtrans_token` ([dto_ini](../../backend/core/models/dto/payment_dto.go)). Midtrans token menggunakan snap dari midtrans [dokumentasi_ini](https://docs.midtrans.com/reference/snap-js) dan redirect_url adalah link backup jika snap tidak bekerja baik. Sambil menunggu call api `POST /check-ins`. Jangan lihat [dokumentasi_ini](../../docs/designs/ROUTING.md) karena seharusnya create payment dulu baru check-ins mengirim dto create check in ([disini](../../backend/core/models/dto/check_in_dto.go))
5. Pengguna berhasil membayar, database update status dan selesai
   Alternatif alur: Pengguna belum login pada langkah 4, redirect ke `/login`

## 5. BATASAN

- Sesuaikan dengan langkah-langkah pada direktori ini [](../../docs/)
- Penyajian data selalu terpaginasi. Limit sudah jelas di bagian sebelumnya.
- Sesuaikan gaya visual pada frontend page yang telah dibuat
