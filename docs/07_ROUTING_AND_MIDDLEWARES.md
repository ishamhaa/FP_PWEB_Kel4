# Routing And Middlewares

Dokumentasi implementasi routing dan middlewares.

## main.go

Pada [main.go](../main.go), kita buat objek application go fibernya, dinamai variabel `app` lalu dari situ kita tambah route endpointnya seperti ini:

```go
    // endpoint frontend
    routes.RegisterViewRoutes(app, cfg, userSvc)
    // endpoint backend
	routes.RegisterAPIV1Routes(app, userHandler)
```

Function ini berasal dari folder [routes/](../backend/core/routes/) isinya v1api.go dan view.go

## v1api.go

Berisi endpoint backend untuk versi 1. Semua backend endpoint diberi prefix `/api/<versioning>`. Contoh `/api/v1` diikuti route endpoint interaksi ke databasenya.

```go
var URLV1 string = "/api/v1"

func RegisterAPIV1Routes(router fiber.Router, uh *handlers.UserHandler) {
	router.Post(URLV1+"/auth/login", uh.Login)
	router.Post(URLV1+"/auth/register", uh.Register)
	router.Post(URLV1+"/auth/logout", uh.Logout)
}
```

Untuk V1 sementara masih menerima handler dari user, nanti bisa ditambah menerima handler dari room, checkin, checkout dan sebagainya.

## view.go

view berisi endpoint frontend.

```go
func RegisterViewRoutes(
	r fiber.Router,
	cfg *configs.Config,
	userService *services.UserService,
) {
	// public
	r.Get("/", middlewares.SetUserData(userService, cfg), func(c *fiber.Ctx) error {
		return c.Render("pages/index", handlers.RenderData(c, "Hotelku"), Layout)
	})

	r.Get("/login",
		middlewares.RedirectIfAuthed(userService, cfg),
		func(c *fiber.Ctx) error {
			return c.Render(
				Auth+"/login",
				handlers.RenderData(c, "Masuk | Hotelku"),
				Layout,
			)
		},
	)

	r.Get("/register", middlewares.SetUserData(userService, cfg), func(c *fiber.Ctx) error {
		return c.Render(
			Auth+"/register",
			handlers.RenderData(c, "Buat Akun | Hotelku"),
			Layout,
		)
	})

	// admin only
	r.Get("/admin",
		middlewares.SetUserData(userService, cfg),
		middlewares.AdminOnly(userService, cfg),
		func(c *fiber.Ctx) error {
			return c.Render(
				"pages/admin",
				handlers.RenderData(c, "Dashboard | Hotelku"),
				Layout,
			)
		},
	)
}
```

Perhatikan bahwa routing file htmlnya `pages/<nama_file_html>`. Misal `pages/admin` itu mengarah pada [admin.html](../frontend/view/pages/admin.html) karena di `main.go` templating engine disetting merender dari [view/](../frontend/view/)

## Kontrak

1. Setiap endpoint wajib diberi middleware `middlewares.SetUserData(userService, cfg)` agar frontend selalu tahu state autentikasi, login, logout dan informasi user.
2. Semua endpoint `/admin/` wajib diberi `middlewares.AdminOnly(userService, cfg)` agar tidak bisa diakses selain `admin`.
3. Semua endpoint frontend menggunakan Layout untuk layout htmlnya.
4. Gunakan `handlers.RenderData()` untuk endpoint frontend:
5. Informasi lain ada di [design/](./designs/)

```go
// helpers.go
func getUserFromLocals(c *fiber.Ctx) *dto.UserServiceResponse {
	raw := c.Locals(configs.CtxUserKey)
	if raw == nil {
		return nil
	}
	user, ok := raw.(*dto.UserServiceResponse)
	if !ok {
		return nil
	}
	return user
}

// silahkan tambahkan sendiri data tambahan untuk frontend
// perhatikan render data hanya untuk context. Data yang diambil dari api tidak boleh ditransfer lewat func ini. Wajib pakai axios
func RenderData(c *fiber.Ctx, title string) fiber.Map {
	username := ""
	userId := ""
	userEmail := ""
	userNoTelp := ""
	userRole := ""
	isAuthed := false

	userData := getUserFromLocals(c)
	if userData != nil {
		isAuthed = true
		username = userData.Username
		userId = userData.ID.String()
		userEmail = userData.Email
		userNoTelp = userData.NoTelp
		userRole = userData.Role
	}

	// transfer data context ke frontend
	// akses dengan {{ .<nama_key> }} di html
	return fiber.Map{
		"Title":      title,
		"CSRFToken":  c.Locals(configs.CtxCsrfKey),
		"Username":   username,
		"UserID":     userId,
		"UserEmail":  userEmail,
		"UserNoTelp": userNoTelp,
		"UserRole":   userRole,
		"IsAuthed":   isAuthed,
	}
}

```

## Middleware

Ada di [middlewares/](../backend/core/middlewares/). Middleware digunakan untuk mengecek state browser terutama user information.
