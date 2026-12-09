# CheckInnly For Developers

## All About Module, Project, etc. Name (Harus diganti di masa depan)

Untuk nama modul sementara `github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template`, nanti bisa diganti ke nama repo ini. Lalu nama database, dan semua konfigurasi bisa dilihat di [.env.example](./.env.example). Ganti namanya nanti pas sudah selesai development, yang penting UI sudah CheckInnly

## Setup Development

Yang harus diinstall:

1. Docker Engine, Docker Compose
2. GNU Make
3. Golang Air
4. Go
5. Golang Migrate

Cek dengan:

```bash
docker -v # muncul docker version x.x.x.
make -v # muncul GNU Make x.x
go version # muncul go version gov.x.x.x
air -v # mucul tulisan AIR
migrate -version # muncul tulisan dev atau versionnya
```

Langkah kerja:

1. Clone repository ini
2. Lakukan copy `.env.example` ke `.env`

Windows Powershell:

```ps1
Copy-Item .env.example .env
```

Linux:

```bash
cp .env.example .env
```

3. Download modul go:

```bash
go mod download
```

3. Jalankan makefile dan waktunya ngoding!

## Script Makefile

| CMD                    | Kegunaan                                                                                                                                                                |
| ---------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `make help`            | Menampilkan daftar script dan kegunaannya                                                                                                                               |
| `make db-on`           | Menjalankan docker compose untuk `db` saja, otomatis pull docker image postgre alpine sebagai base imagenya jika belum ada dan menyalakannya sesuai konfigurasi di .env |
| `make migrate name=`   | Membuat migration file database. Misal `make migrate name=create_users_table`                                                                                           |
| `make migrate-up`      | Menjalankan semua migration up                                                                                                                                          |
| `make migrate-up n=`   | Menjalankan migrate up sebanyak n kali. Misal `make migrate-up n=2` akan menjalankan 2 migration file up                                                                |
| `make migrate-down n=` | Menjalankan migrate down sebanyak n kali. Misal `make migrate-up n=2` akan menjalankan 2 migration file down                                                            |
| `make seed`            | Menjalankan seeding data di `./backend/cmd/seed`                                                                                                                        |
| `make air`             | Menjalankan golang air untuk development live reload                                                                                                                    |
| `make db-del`          | Hapus semua informasi database termasuk golang migrate kecuali base image postgre dari alpine                                                                           |
| `make ngrok`           | Menyalakan ngrok. Ngrok akan tunneling localhost:3000 ke public internet untuk diakses midtrans                                                                         |

Untuk menjalankan air, lakukan urutan seperti ini:

```bash
make db-on
make migrate-up
make seed
make air
```

## Informasi Selanjutnya

Info selanjutnya akan ada di [docs](./docs/)

api `POST /api/v1/auth/login` -> user_handler.go -> user_service.go -> user_repo.go

{
"identity" : "admin"
"password": "Admin12345"
}
