# Application Routing

## Backend

Semua API berawalan `/api/v1`. Public artinya bisa akses tanpa login, only admin berarti cuma user yang sudah login dan rolenya admin. Require login berarti bisa diakses user yang sudah login. Only User artinya hanya user yang sudah login dan rolenya user.

### Authentikasi & User

#### Public

| Endpoint              | Kegunaan       |
| --------------------- | -------------- |
| `POST /auth/login`    | untuk login    |
| `POST /auth/register` | untuk register |

#### Only Admin

| Endpoint                    | Kegunaan                      |
| --------------------------- | ----------------------------- |
| `POST /auth/register-admin` | untuk register admin lainnya. |

#### Require Login

| Endpoint            | Kegunaan                                      |
| ------------------- | --------------------------------------------- |
| `POST /auth/logout` | untuk logout                                  |
| `DELETE /users/:id` | untuk hapus akun asalkan bukan role admin     |
| `PUT /users/:id`    | untuk update akun                             |
| `GET /me`           | Untuk mengambil semua informasi user saat ini |

### Rooms

#### Public

| Endpoint         | Kegunaan                     | Query Params               |
| ---------------- | ---------------------------- | -------------------------- |
| `GET /rooms`     | untuk ambil semua data kamar | -                          |
| `GET /rooms/:id` | untuk ambil kamar by id      | -                          |
| `GET /rooms`     | untuk ambil semua data kamar | `?pages=&limit=&category=` |

#### Only Admin

| Endpoint            | Kegunaan                 |
| ------------------- | ------------------------ |
| `POST /rooms`       | Membuat room baru        |
| `PUT /rooms/:id`    | Mengedit room id sekian  |
| `DELETE /rooms/:id` | Menghapus room id sekian |

### Check-In

#### Only User

| Endpoint             | Kegunaan                                                  | Query Parameter                                             |
| -------------------- | --------------------------------------------------------- | ----------------------------------------------------------- |
| `GET /my-check-ins`  | Mengambil semua data check in yang sudah dibuat oleh user | `?pages=&limit=&category=&payment-status=<pending,success>` |
| `POST /my-check-ins` | Membuat data check in                                     | -                                                           |

#### Only Admin

| Endpoint                | Kegunaan                      | Query Params                                                |
| ----------------------- | ----------------------------- | ----------------------------------------------------------- |
| `GET /check-ins`        | Mengambil semua data check in | `?pages=&limit=&category=&payment-status=<pending,success>` |
| `DELETE /check-ins/:id` | Menghapus data check in       | -                                                           |

### Check-Out

### Require Login

| Endpoint           | Kegunaan               | Query Params |
| ------------------ | ---------------------- | ------------ |
| `POST /check-outs` | Membuat data check out | -            |

**Special Case**: Jika user terlambat check-out maka backend akan menambah akhiran " (terlambat)" pada field nama check-out

#### Only User

| Endpoint             | Kegunaan                                                   | Query Params               |
| -------------------- | ---------------------------------------------------------- | -------------------------- |
| `GET /my-check-outs` | Mengambil semua data check out yang sudah dibuat oleh user | `?pages=&limit=&category=` |

#### Only Admin

| Endpoint                 | Kegunaan                       | Query Params               |
| ------------------------ | ------------------------------ | -------------------------- |
| `GET /check-outs`        | Mengambil semua data check out | `?pages=&limit=&category=` |
| `DELETE /check-outs/:id` | Menghapus data check out       | -                          |

### Payment (Experimental)

Masih bingung, ntar coba dipelajari lagi midtransnya, sementara seperti ini.

#### Only Admin

| Endpoint               | Kegunaan                                      | Query Params               |
| ---------------------- | --------------------------------------------- | -------------------------- |
| `GET /payments`        | Mengambil semua data payment yang dibuat user | `?pages=&limit=&category=` |
| `DELETE /payments/:id` | Menghapus semua data payment yang dibuat user |                            |

## Frontend

### Public

| Endpoint        | Kegunaan                       | Query Params               |
| --------------- | ------------------------------ | -------------------------- |
| `GET /`         | Render landing page            | -                          |
| `GET /rooms`    | Render page list ruangan hotel | `?pages=&limit=&category=` |
| `GET /login`    | Render login page              | -                          |
| `GET /register` | Render register page           | -                          |

### Only User

| Endpoint                  | Kegunaan                                                     | Query Params                             |
| ------------------------- | ------------------------------------------------------------ | ---------------------------------------- |
| `GET /rooms/:id/check-in` | Render form untuk check-in                                   | -                                        |
| `GET /rooms/reserved`     | Render data room yang disewa.                                | `?pages=&limit&category=&payment_status` |
| `GET /my-account`         | Render form untuk edit akun dan ada pilihan delete akun juga | -                                        |

### Only Admin

| Endpoint               | Kegunaan                                                   | Query Params |
| ---------------------- | ---------------------------------------------------------- | ------------ |
| `GET /admin`           | Render admin page utama (render data room)                 | -            |
| `GET /admin#room`      | Render data room                                           | -            |
| `GET /admin#users`     | Render data users                                          | -            |
| `GET /admin#category`  | Render data categories                                     | -            |
| `GET /admin#account`   | Konfigurasi akun admin saat ini dan tambah akun admin baru | -            |
| `GET /admin#check-in`  | Render data check-ins                                      | -            |
| `GET /admin#check-out` | Render data check-outs                                     | -            |
| `GET /admin#payment`   | Render data payment                                        | -            |
