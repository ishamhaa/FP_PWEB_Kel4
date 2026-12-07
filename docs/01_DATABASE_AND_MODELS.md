# Database

Dokumentasi implementasi database projek ini. Projek menggunakan postgresql.

## Migration

Bisa dicek untuk isi semua tabel databasenya pada [migration/](../backend/database/migrations/). Semuanya telah dipetakan dengan gorm ke golang. Cek pada [entities/](../backend/core/models/entities/) untuk lebih jelasnya lagi. Jika menemukan kesalahan tipe data atau nama kolom dan semacamnya langsung sesuaikan file SQL!

## Seed

Seed mengisi master data ke database supaya database ada isinya. Setiap tabel diisi minimal 2 baris. Script implementasinya ada di [seed/](../backend/cmd/seed/). Data isi database bisa dilihat di file jsonnya, terutama user karena password di-hash di database, lihat password aslinya di json file.

## Modeling DTO

Setelah entity dibuat, kita modelkan bagaimana interaksi user ke database. Dari sini didapatkan model dto-nya. Misal Login itu butuh 2 data `identity` dan `password` berarti DTO Login itu Identity dan Password. Begitu juga untuk yang lainnya. Detail pemodelan ada di [designs/](./designs/)
