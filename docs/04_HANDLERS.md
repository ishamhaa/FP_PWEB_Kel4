# HANDLERS

Dokumentasi implementasi handler pada projek. Handler digunakan sebagai function yang dieksekusi pertama saat ada HTTP request dari frontend.

## Paradigma

Paradigma sesuai `3-layer architecture` standar yaitu menggunakan konsep oop di go. Kita membuat semacam class untuk handler lalu kita buat objeknya di [main.go](../main.go)

## Code Layout

1. Nama kelasnya `<nama_table_singular>Handler`. Konstruktornya `New<nama_kelas>` semua pascal case. Contoh pada user handler, nama kelasnya `UserHandler`, nama konstruktornya `NewUserHandler`
2. Lalu di dalam objek terdapat objek yang dibutuhkan untuk method handlernya. Yang pasti ada objek servicenya. Untuk `user_handler.go` sendiri seperti ini:

```go
type UserHandler struct {
	svc    *services.UserService // objek untuk panggil function user_service.go
	secure bool // untuk jwt
	msg    MessageFormatter // objek untuk auto messaging yang konsisten
}
```

3. Setelah itu bikin konstruktor dan method2nya. Untuk user sendiri seperti ini:

```go
// kosntruktor
func NewUserHandler(svc *services.UserService, secure bool, entityName string) *UserHandler
// POST /auth/register
func (h *UserHandler) Register(ctx *fiber.Ctx) error
// POST /auth/admin-register
func (h *UserHandler) RegisterByAdmin(ctx *fiber.Ctx) error
// POST /auth/login
func (h *UserHandler) Login(ctx *fiber.Ctx) error
func (h *UserHandler) Me(ctx *fiber.Ctx) error
// etc.
```

Yang wajib dicek pastikan sudah ada CRUD, Create, Read, Update dan Delete data.

## Flow

> [!NOTE]
> Flow tidak sama setiap tabel. Sesuaikan kebutuhan proses bisnis masing-masing

1. Setiap handler yang menerima input frontend wajib melakukan validasi input menggunakan `parseBody` di bagian [RECEIVE_REQUEST.md](./RECEIVE_REQUEST.md). Jika handler tidak menerima input, lompat ke no. 3.
2. Hasil validasi jika error langsung output response fail bad request/unprocessable entity. Jika tidak error lanjut no. 3

```go
// user_handler.go
    var data dto.RegisterUserNewPayload
	err := parseBody(ctx, &data)
	if err != nil {
		return Fail(ctx, fiber.StatusUnprocessableEntity, err.Error())
	}
```

3. Memanggil servicenya

```go
// user_handler.go
    u, err := h.svc.RegisterUser(dto.RegisterUserPayload{
		Username: data.Username,
		Email:    data.Email,
		Password: data.Password,
		Role:     "user",
	})
```

4. Dari output service kita buat response ke frontend. Jika service return error maka kita response dengan error, jika success kita kirim datanya.

```go
// user_handler.go
    if err != nil {
		return handleError(ctx, err)
	}
	return Success(ctx, fiber.StatusCreated, h.msg.CreateSuccess(), u, nil)
```

5. Perhatikan untuk messaging bisa menggunakan function dari [handlers/messages.go](../backend/core/handlers/messages.go) sudah membuat message string Create, Read, Update, Delete yang success secara konsisten.
