# RECEIVE JSON REQUEST

Dokumentasi cara mengambil dan mengolah request yang dikirim frontend.

> [!NOTE]
> Penyebutan Request sebenarnya sama dengan payload. Jika menemukan kata payload maka maksudnya sama dengan request

## Kontrak

Setiap request frontend harus memenuhi syarat validasi yang sudah ada di dto. Misal register user di [models/dto/user_dto.go](../backend/core/models/dto/user_dto.go)

```go
// new user => user role only
type RegisterUserNewPayload struct {
    // required: wajib diisi
    // min=3 : minimum sepanjang 3 karakter
    // max=32 : maximum sepanjang 32 karakter
    // email: harus format email (xxx@xxx.com)
	Username        string `json:"username" validate:"required,min=3,max=32"`
	Email           string `json:"email" validate:"required,email"`
	NoTelp          string `json:"no_telp" validate:"required"`
	Password        string `json:"password" validate:"required,min=8"`
	ConfirmPassword string `json:"confirm_password" validate:"required,min=8"`
}
```

Syarat ini divalidasi melalui function `parseBody` yang sudah disediakan di [handlers/helpers.go](../backend/core/handlers/helpers.go).

## Validation

Validation dilakukan oleh `golang-validate`. Sudah diimplementasikan dalam function `parseBody` berikut:

```go
func parseBody[T any](ctx *fiber.Ctx, out *T) error {
	err := ctx.BodyParser(out)
	if err != nil {
		return errors.New("Invalid body request")
	}
	err = validate.Struct(out)
	if err != nil {
		validationErrors := err.(validator.ValidationErrors)
		messages := make([]string, 0, len(validationErrors))
		for _, e := range validationErrors {
			var message string
			switch e.Tag() {
			case "required":
				message = e.Field() + " is required"
			case "min":
				message = e.Field() + " must be at least " + e.Param() + " characters"
			case "max":
				message = e.Field() + " must be at most " + e.Param() + " characters"
			default:
				message = e.Field() + " is invalid"
			}
			messages = append(messages, message)
		}
		return errors.New(strings.Join(messages, ", "))
	}
	return nil
}
```

> [!NOTE]
> func parseBody() adalah function internal package handlers.
> Jika butuh di luar package handlers, ubah nama function menjadi ParseBody()
> Konsekuensi mengganti nama => mengganti semua file yang menggunakan nama parseBody() menjadi ParseBody()
> Tapi sejauh ini seharusnya hanya ada di package handlers saja.
