# JSON SEND RESPONSE

This docs briefly describe JSON Formatting request the server send.

## Kontrak

Perhatikan bahwa setiap operasi CRUD (Create, Read, Update, Delete) pada tabel harus mengembalikan data tabel yang diubah. Jika Update maka return data setelah diupdate. Jika delete return data apa yang didelete.

## Success

Setiap success response (status 2xx) memiliki body response seperti ini:

```json
{
    "success": true,
    "status": 201,
    "message": "success create users",
    "data": { ... }, // non-nullable, harus diisi
    "meta": { ... } // nullable,tidak wajib diisi
}
```

Gunakan meta hanya untuk operasi Read Table Data kecuali Read Data By ID atau query spesific. Misal ambil semua data kamar, sertakan meta misal seperti ini:

```json
{
    "success": true,
    "status": 200,
    "message": "success read rooms",
    "data": { ... },
    "meta": {
        "page": 1,
        "limit": 10,
        "total_row": 16,
        "total_page": 2
    }
}
```

Meta sementara digunakan untuk pagination saja. Bisa ditambah `"order_by":` atau `"sort_by":` di masa depan.

## Failed

Setiap failed response (status 4xx, 5xx) memiliki body response seperti ini:

```json
{
  "success": false,
  "status": 401,
  "message": "invalid password or username"
}
```

Failed response tidak mengirim data sama sekali. Hanya keterangan error saja.

## Code Layout

Untuk mempermudah, gunakan function call yang sudah disediakan di [handlers/helper.go](../backend/core/handlers/helpers.go).

### Success & Failed

Pada [handlers/helper.go](../backend/core/handlers/helpers.go) terdapat 2 function berikut:

```go
func Success[T any](ctx *fiber.Ctx, status int, msg string, data T, meta *dto.MetaRepo) error
func Fail(ctx *fiber.Ctx, status int, msg string) error
```

Contoh penggunaan:

```go
// POST /auth/register
func (h *UserHandler) Register(ctx *fiber.Ctx) error {
    var data dto.RegisterUserNewPayload
	err := parseBody(ctx, &data)
	if err != nil {
        // jika gagal
		return Fail(ctx, fiber.StatusUnprocessableEntity, err.Error())
	}
    //...
    // jika success
    return Success(ctx, fiber.StatusCreated, h.msg.CreateSuccess(), u, nil)
}
```

Sudah disediakan juga helper untuk handle error general tinggal passing ctx dan errornya saja:

```go
func handleError(ctx *fiber.Ctx, err error) error {
	switch {
        // data yg dicari ga ada
	case errors.Is(err, models.ErrNotFound):
		return Fail(ctx, fiber.StatusNotFound, err.Error())
        // user ga login / jwt expired
	case errors.Is(err, models.ErrInvalidCredential):
		return Fail(ctx, fiber.StatusUnauthorized, err.Error())
        // error email atau username sudah ada
	case errors.Is(err, models.ErrDuplicateValue("email or username")):
		return Fail(ctx, fiber.StatusConflict, err.Error())
	default:
        // error yang tidak diketahui dianggap server error 500
		log.Printf("internal server error: %v", err)
		return Fail(ctx, fiber.StatusInternalServerError, "internal server error happened")
	}
}
```

Silahkan tambah lagi misal `models.ErrDuplicateValue("nomor kamar")` dan sebagainya.

### Message

Untuk field message bisa dilihat di [handlers.md](./HANDLERS.md). Atau boleh juga diisi sesuka hati asalkan berbahasa inggris. Tidak boleh mengisi message berbahasa indonesia.
