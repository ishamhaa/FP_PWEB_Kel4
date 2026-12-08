# Application Routing

## Backend

Semua API berawalan `/api/v1`. Public artinya bisa akses tanpa login, only admin berarti cuma user yang sudah login dan rolenya admin. Require login berarti bisa diakses user yang sudah login. Only User artinya hanya user yang sudah login dan rolenya user.

### Authentikasi & User

#### Public

| Endpoint              | Kegunaan                                               | Status |
| --------------------- | ------------------------------------------------------ | ------ |
| `POST /auth/login`    | untuk login                                            | Done   |
| `POST /auth/register` | untuk register                                         | Done   |
| `GET /auth/refresh`   | Untuk merefresh access token (membutuhkan refresh jwt) | Done   |

#### Only Admin

| Endpoint                    | Kegunaan                      | Status |
| --------------------------- | ----------------------------- | ------ |
| `POST /auth/register-admin` | untuk register admin lainnya. | Belum  |

#### Require Login

| Endpoint            | Kegunaan                                      | Status |
| ------------------- | --------------------------------------------- | ------ |
| `POST /auth/logout` | untuk logout                                  | Done   |
| `DELETE /users/:id` | untuk hapus akun asalkan bukan role admin     | Belum  |
| `PUT /users/:id`    | untuk update akun                             | Belum  |
| `GET /auth/me`      | Untuk mengambil semua informasi user saat ini | Done   |

### Rooms

#### Public

| Endpoint         | Kegunaan                     | Query Params              | Status |
| ---------------- | ---------------------------- | ------------------------- | ------ |
| `GET /rooms`     | untuk ambil semua data kamar | `?page=&limit=&category=` | Belum  |
| `GET /rooms/:id` | untuk ambil kamar by id      | -                         | Belum  |

#### Only Admin

| Endpoint            | Kegunaan                 | Status |
| ------------------- | ------------------------ | ------ |
| `POST /rooms`       | Membuat room baru        | Belum  |
| `PUT /rooms/:id`    | Mengedit room id sekian  | Belum  |
| `DELETE /rooms/:id` | Menghapus room id sekian | Belum  |

### Check-In

#### Only User

| Endpoint             | Kegunaan                                                  | Query Parameter                                            | Status |
| -------------------- | --------------------------------------------------------- | ---------------------------------------------------------- | ------ |
| `GET /my-check-ins`  | Mengambil semua data check in yang sudah dibuat oleh user | `?page=&limit=&category=&payment-status=<pending,success>` | Belum  |
| `POST /my-check-ins` | Membuat data check in                                     | -                                                          | Belum  |

`POST /my-check-ins` akan memanggil payment creation dulu dan payment akan dibuat di backend lalu backend menembak api midtrans dan mendapatkan snap token lalu disimpan ke midtrans token di database lalu diteruskan pada response api ini.

#### Only Admin

| Endpoint                | Kegunaan                      | Query Params                                               | Status |
| ----------------------- | ----------------------------- | ---------------------------------------------------------- | ------ |
| `GET /check-ins`        | Mengambil semua data check in | `?page=&limit=&category=&payment-status=<pending,success>` | Belum  |
| `DELETE /check-ins/:id` | Menghapus data check in       | -                                                          | Belum  |

### Check-Out

#### Require Login

| Endpoint           | Kegunaan               | Query Params | Status |
| ------------------ | ---------------------- | ------------ | ------ |
| `POST /check-outs` | Membuat data check out | -            | Belum  |

**Special Case**: Jika user terlambat check-out maka backend akan menambah akhiran " (terlambat)" pada field nama check-out dan mengupdate days_late

#### Only User

| Endpoint             | Kegunaan                                                   | Query Params              | Status |
| -------------------- | ---------------------------------------------------------- | ------------------------- | ------ |
| `GET /my-check-outs` | Mengambil semua data check out yang sudah dibuat oleh user | `?page=&limit=&category=` | Belum  |

#### Only Admin

| Endpoint                 | Kegunaan                       | Query Params              | Status |
| ------------------------ | ------------------------------ | ------------------------- | ------ |
| `GET /check-outs`        | Mengambil semua data check out | `?page=&limit=&category=` | Belum  |
| `DELETE /check-outs/:id` | Menghapus data check out       | -                         | Belum  |

### Payment (Experimental)

Masih bingung, ntar coba dipelajari lagi midtransnya, sementara seperti ini.

#### Only Admin

| Endpoint               | Kegunaan                                      | Query Params    | Status |
| ---------------------- | --------------------------------------------- | --------------- | ------ |
| `GET /payments`        | Mengambil semua data payment yang dibuat user | `?page=&limit=` | Belum  |
| `DELETE /payments/:id` | Menghapus semua data payment yang dibuat user | -               | Belum  |

## Frontend

### Public

| Endpoint        | Kegunaan                                                 | Query Params              | Status |
| --------------- | -------------------------------------------------------- | ------------------------- | ------ |
| `GET /`         | Render landing page                                      | -                         | Belum  |
| `GET /rooms`    | Render page list ruangan hotel, panggil api `GET /rooms` | `?page=&limit=&category=` | Belum  |
| `GET /login`    | Render login page, panggil `POST /auth/login`            | -                         | Belum  |
| `GET /register` | Render register page, panggil `POST /auth/register`      | -                         | Belum  |

### Only User

| Endpoint                  | Kegunaan                                                      | Query Params                             | Status |
| ------------------------- | ------------------------------------------------------------- | ---------------------------------------- | ------ |
| `GET /rooms/:id/check-in` | Render form untuk check-in                                    | -                                        | Belum  |
| `GET /rooms/reserved`     | Render data room yang disewa. Panggil api `GET /my-check-ins` | `?page=&limit=&category=&payment-status` | Belum  |
| `GET /my-account`         | Render form untuk edit akun dan ada pilihan delete akun juga  | -                                        | Belum  |

### Only Admin

| Endpoint               | Kegunaan                                                   | Query Params | Status |
| ---------------------- | ---------------------------------------------------------- | ------------ | ------ |
| `GET /admin`           | Render admin page utama (render data room)                 | -            | Belum  |
| `GET /admin#room`      | Render data room                                           | -            | Belum  |
| `GET /admin#users`     | Render data users                                          | -            | Belum  |
| `GET /admin#category`  | Render data categories                                     | -            | Belum  |
| `GET /admin#account`   | Konfigurasi akun admin saat ini dan tambah akun admin baru | -            | Belum  |
| `GET /admin#check-in`  | Render data check-ins                                      | -            | Belum  |
| `GET /admin#check-out` | Render data check-outs                                     | -            | Belum  |
| `GET /admin#payment`   | Render data payment                                        | -            | Belum  |
