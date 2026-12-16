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

- Nama fitur: Frontend Page `/admin`, `/admin/account`, `/admin/rooms`, etc.
- Tujuan fitur: Menampilkan dashboard admin untuk mengelola kamar.
- Tujuan bisnis: Manajemen data pada website
- Prioritas: must-have

## 4. USER FLOW

Langkah demi langkah:

1. Pengguna membuka `/admin`, harus protected pengguna harus login sebagai admin.
2. Muncul dashboard admin seperti pada website pada umumnya. Harus ditampilkan menggunakan by hash/id misal `/admin#rooms` (plural) akan menampilkan data kamar dan opsi/button cta `Tambah Kamar` dan tiap data dalam bentuk tabel yang limitnya bisa diatur dari 5, 10, dst. dengan cta button `Edit` dan `Delete`.
3. Pengguna memilih `Tambah` maka akan diarahkan ke halaman tambah (prefix `/new`). Misal pada `/admin#room` maka `Tambah Kamar` akan dirahkan ke `/admin/room/new` (singular). Jika edit maka ke `/admin/room/:id/edit`. Sesuaikan bagian lainnya.
4. Yang wajib dipenuhi adalah pada [ROUTING.md](../designs/ROUTING.md) bagian admin.
   Alternatif alur: Pengguna belum login pada langkah 1, redirect ke `/login`

## 5. BATASAN

- Sesuaikan dengan langkah-langkah pada direktori ini [](../../docs/)
- Penyajian data selalu terpaginasi. Limit sudah jelas di bagian sebelumnya.
- Sesuaikan gaya visual pada frontend page yang telah dibuat
