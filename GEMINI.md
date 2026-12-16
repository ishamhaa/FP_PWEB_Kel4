Berikut adalah implementasi lengkap untuk melanjutkan proyek **CheckInly** sesuai seluruh instruksi di `docs/prompts/00_BE_IMPLEMENT_ALL_API.md` hingga `03_FE_ADMIN_DASHBOARD.md`, dengan tetap mematuhi batasan **tidak mengubah skema database**, **tidak melakukan git commit**, dan mengikuti arsitektur 3-layer Go Fiber + Go HTML Template + Vanilla JS/Axios + Design System yang sudah ada.

---

## Ringkasan Perubahan

### Backend (`backend/`)

1. **Perbaikan Bug & Middleware (`core/models/errors.go`, `core/handlers/helpers.go`, `core/middlewares/*`)**
   - Memperbaiki `ErrInvalidParams` agar menjadi wrapped sentinel error (`ErrInvalidParam`) sehingga `handleError` mengembalikan `400 Bad Request` (bukan `500`).
   - Memperbaiki `AdminOnly`, `RedirectIfAuthed`, dan menambahkan `RequireLogin` agar me-refresh token melalui `userService.Refresh` (tidak memanggil `userHandler.Refresh` yang menulis response `204`) serta mengisi `c.Locals(configs.CtxUserKey, user)`.
   - Mengisi `c.Locals(configs.CtxUserKey, user)` di `ApiRequireLogin`, `ApiRequireAdmin`, dan `ApiRequireUser` sehingga `Me`, `GetMyCheckIn`, dan `NewCheckOut` tidak mengalami _nil pointer panic_.
   - Menyisipkan `MidtransClientKey` dan `MidtransSnapURL` ke `RenderData` via `SetUserData` untuk kebutuhan `snap.js`.
   - Menambahkan **Rate Limiter** (`backend/core/middlewares/rate_limit.go`) berbasis `fiber/v2/middleware/limiter` yang mengembalikan format JSON `Fail(c, 429, ...)`.
2. **User, Auth & CRUD (`users_repo.go`, `user_service.go`, `user_handler.go`, `user_dto.go`, `user_map.go`)**
   - Memperbaiki `Register` & `RegisterUser` agar menyimpan `NoTelp`.
   - Memperbaiki `GetUser` agar aman terhadap `nil` saat error.
   - Menambahkan `GET /api/v1/users` (Admin, paginated), `GET /api/v1/users/:id`, `PUT /api/v1/users/:id`, dan `DELETE /api/v1/users/:id` (menolak hapus akun ber-role `admin`).
   - Mendukung `GET /api/v1/auth/me` dan `GET /api/v1/auth/refresh` (selain `POST`) sesuai `ROUTING.md`.
3. **Room, Category, Payment, Check-In, Check-Out & Midtrans**
   - `Room`: `GetAllRoom` mengembalikan `200 OK` dengan `[]` jika kosong (bukan `404`), `RoomEntityToDto` memperbaiki `DeletedAt` dan memuat `Category`, `UpdateRoom` memvalidasi duplikasi `room_number`.
   - `Payment`: `FindAll` mengembalikan `[]` jika kosong, `PaymentMidtrans.UpdateFromMidtrans` otomatis mengubah `rooms.room_status` menjadi `"occupied"` ketika pembayaran berstatus `"success"`.
   - `CheckIn`: `FindByUserID` diperbaiki (sebelumnya `First(checkins)` tanpa pointer/limit/offset), mendukung filter `?status=` maupun `?payment-status=` dan `?category=`, memvalidasi kamar harus `available` dan `payment_id` belum terpakai, serta menambahkan endpoint `GET /api/v1/my-check-ins/:id`, `GET /api/v1/check-ins/:id`, dan alias `POST /api/v1/my-check-ins`.
   - `CheckOut`: menambahkan `GET /api/v1/my-check-outs`, `GET /api/v1/my-check-outs/:id`, `GET /api/v1/check-outs/:id`, dan `DELETE /api/v1/check-outs/:id` tanpa mengubah skema tabel `check_outs` (relasi ke `user_id` diambil dari `check_ins` terakhir pada kamar yang sama sebelum waktu `check_out`), serta menambahkan akhiran `" (terlambat)"` pada `note` jika `days_late > 0`.
4. **Routing View (`backend/core/routes/view.go`) & API (`backend/core/routes/api.go`)**
   - Mendaftarkan route halaman `/rooms`, `/rooms/:id`, `/rooms/:id/check-in`, `/my-reservation`, `/rooms/reserved`, `/my-check-ins/:id`, `/my-check-outs/:id`, `/my-account`, serta CRUD admin (`/admin/room/new`, `/admin/room/:id/edit`, `/admin/category/new`, `/admin/category/:id/edit`, `/admin/user/new`, `/admin/user/:id/edit`).

### Frontend (`frontend/`)

- **Navbar, Footer & `globals.js`**: Menambahkan link `Kamar` (`/rooms`), `Reservasi Saya` (`/my-reservation`), `Akun Saya` (`/my-account`), penanganan error `429` pada `getApiErrorMessage` tanpa memblokir tombol CTA, dan helper format Rupiah/tanggal.
- **`/rooms`, `/rooms/:id`, `/rooms/:id/check-in`**: Grid 3×2 terpaginasi, filter kategori, dropdown konversi kurs `IDR`/`USD` via `https://api.frankfurter.dev/v1/latest?base=IDR&symbols=USD`, halaman detail kamar, dan formulir pemesanan dengan Midtrans `snap.js` + tombol fallback `redirect_url`.
- **`/my-reservation`, `/my-check-ins/:id`, `/my-check-outs/:id`, `/my-account`**: Hero 1/3 layar, 3 tab filter (`Sedang Direservasi`, `Menunggu Pembayaran`, `Riwayat Check-Out`), grid 3×2 terpaginasi, halaman detail check-in dengan tombol `Check Out`, halaman detail check-out hanya dengan tombol `Kembali`, dan halaman kelola akun.
- **`/admin` & Sub-halaman CRUD**: Navigasi berbasis hash (`#rooms`, `#categories`, `#users`, `#check-ins`, `#check-outs`, `#payments`, `#account`), pengaturan limit baris (`5`, `10`, `25`, `50`), paginasi, aksi `Edit` & `Delete`, dan form `/new` serta `/:id/edit`.

---

## Bagian 1: Implementasi Backend

### 1. `backend/core/models/errors.go`

```go
package models

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound                 = errors.New("data not found")
	ErrInvalidCredential        = errors.New("wrong identity or password")
	ErrInvalidToken             = errors.New("token specified is not valid")
	ErrNotLogin                 = errors.New("require login")
	ErrNotAdmin                 = errors.New("require admin access")
	ErrNotUser                  = errors.New("require user access")
	ErrForbidden                = errors.New("you do not have permission to access this resource")
	ErrDuplicate                = errors.New("duplicate value")
	ErrMidtransOrderNotFound    = errors.New("midtrans oder_id not found")
	ErrInvalidMidtransSignature = errors.New("midtrans signature key is not valid")
	ErrInUse                    = errors.New("data is still in use")
	ErrInvalidParam             = errors.New("url parameter is not valid")
	ErrBadRequest               = errors.New("invalid request")
	ErrRoomNotAvailable         = errors.New("room is not available for reservation")
)

func ErrDuplicateValue(field string) error {
	return fmt.Errorf("%w: %s already exists", ErrDuplicate, field)
}

func ErrInvalidParams(s string) error {
	return fmt.Errorf("%s %w", s, ErrInvalidParam)
}

func ErrInUseBy(what string) error {
	return fmt.Errorf("%w by %s", ErrInUse, what)
}
```

### 2. `backend/core/models/dto/user_dto.go`

```go
package dto

// new user => user role only
type RegisterUserNewPayload struct {
	Username        string `json:"username" validate:"required,min=3,max=32"`
	Email           string `json:"email" validate:"required,email"`
	NoTelp          string `json:"no_telp" validate:"required,min=8,max=20"`
	Password        string `json:"password" validate:"required,min=8"`
	ConfirmPassword string `json:"confirm_password" validate:"required,min=8"`
}

// by admin => choose role
type RegisterUserPayload struct {
	RegisterUserNewPayload
	Role string `json:"role" validate:"required,oneof=admin cashier user"`
}

type UpdateUserPayload struct {
	Username string  `json:"username" validate:"required,min=3,max=32"`
	Email    string  `json:"email" validate:"required,email"`
	NoTelp   string  `json:"no_telp" validate:"required,min=8,max=20"`
	Password *string `json:"password,omitempty" validate:"omitempty,min=8"`
	Role     *string `json:"role,omitempty" validate:"omitempty,oneof=admin cashier user"`
}

// do not expose password
type UserServiceResponse struct {
	BaseEntityDto
	Username string `json:"username"`
	Email    string `json:"email"`
	NoTelp   string `json:"no_telp"`
	Role     string `json:"role"`
}

type LoginPayload struct {
	Identity string `json:"identity" validate:"required,min=3,max=32"`
	Password string `json:"password" validate:"required,min=8"`
}
```

### 3. `backend/core/models/dto/check_in_dto.go`

```go
package dto

import "github.com/google/uuid"

type CheckInPayload struct {
	Name                string    `json:"name" validate:"required,max=255"`
	Note                *string   `json:"note,omitempty"`
	ReservationDuration int       `json:"reservation_duration" validate:"required,gt=0"`
	UserID              uuid.UUID `json:"user_id"`
	RoomID              uuid.UUID `json:"room_id" validate:"required"`
	PaymentID           uuid.UUID `json:"payment_id" validate:"required"`
}

type CheckInResponse struct {
	BaseEntityDto
	CheckInPayload
	User    UserServiceResponse `json:"user"`
	Room    RoomResponse        `json:"room"`
	Payment PaymentResponse     `json:"payment"`
}

type CheckInQueryParams struct {
	QueryParamBase
	PaymentStatus *string `query:"payment-status" json:"payment_status,omitempty"`
	Status        *string `query:"status" json:"status,omitempty"`
	Category      string  `query:"category" json:"category,omitempty"`
}
```

### 4. `backend/core/models/maps/` (Fix `DeletedAt` dan kelengkapan relasi)

#### `backend/core/models/maps/user_map.go`

```go
package maps

import (
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
)

func UserEntityToDto(e *entities.User) *dto.UserServiceResponse {
	if e == nil {
		return nil
	}
	var deletedAt *time.Time
	if e.DeletedAt.Valid {
		deletedAt = &e.DeletedAt.Time
	}

	return &dto.UserServiceResponse{
		BaseEntityDto: dto.BaseEntityDto{
			ID:        e.ID,
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
			DeletedAt: deletedAt,
		},
		Username: e.Username,
		Email:    e.Email,
		NoTelp:   e.NoTelp,
		Role:     e.Role,
	}
}
```

#### `backend/core/models/maps/room_map.go`

```go
package maps

import (
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/google/uuid"
)

func RoomEntityToDto(e *entities.Room) *dto.RoomResponse {
	if e == nil {
		return nil
	}
	var deletedAt *time.Time
	if e.DeletedAt.Valid {
		deletedAt = &e.DeletedAt.Time
	}

	var cat *dto.CategoryResponse
	if e.Category.ID != uuid.Nil {
		cat = CategoryEntityToDto(&e.Category)
	}

	return &dto.RoomResponse{
		BaseEntityDto: dto.BaseEntityDto{
			ID:        e.ID,
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
			DeletedAt: deletedAt,
		},
		RoomNumber:   e.RoomNumber,
		Description:  e.Description,
		ThumbnailUrl: &e.ThumbnailUrl,
		RoomStatus:   e.RoomStatus,
		PricePerDay:  e.PricePerDay,
		CategoryID:   e.CategoryID,
		Category:     cat,
	}
}

func RoomDtoToEntity(d *dto.RoomPayload) *entities.Room {
	var thumbnailUrl string
	if d.ThumbnailUrl != nil {
		thumbnailUrl = *d.ThumbnailUrl
	}

	return &entities.Room{
		RoomNumber:   d.RoomNumber,
		Description:  d.Description,
		RoomStatus:   d.RoomStatus,
		ThumbnailUrl: thumbnailUrl,
		PricePerDay:  d.PricePerDay,
		CategoryID:   d.CategoryID,
	}
}
```

#### `backend/core/models/maps/payment_map.go`

```go
package maps

import (
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
)

func PaymentEntityToDto(e *entities.Payment) *dto.PaymentResponse {
	if e == nil {
		return nil
	}
	var deletedAt *time.Time
	if e.DeletedAt.Valid {
		deletedAt = &e.DeletedAt.Time
	}

	return &dto.PaymentResponse{
		BaseEntityDto: dto.BaseEntityDto{
			ID:        e.ID,
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
			DeletedAt: deletedAt,
		},
		MidtransPaymentID:    e.MidtransPaymentID,
		MidtransSignatureKey: e.MidtransSignatureKey,
		MidtransToken:        e.MidtransToken,
		MidtransRedirectURL:  e.MidtransRedirectURL,
		PaymentType:          e.PaymentType,
		GrossAmount:          e.GrossAmount,
		Status:               e.Status,
		PaidAt:               e.PaidAt,
	}
}

func PaymentDtoToEntity(d *dto.PaymentPayload, token *string, redirectUrl *string) *entities.Payment {
	tok := ""
	rUrl := ""
	if token != nil {
		tok = *token
	}
	if redirectUrl != nil {
		rUrl = *redirectUrl
	}
	return &entities.Payment{
		MidtransToken:       tok,
		GrossAmount:         d.GrossAmount * int64(d.ReservationDuration),
		MidtransRedirectURL: rUrl,
	}
}
```

#### `backend/core/models/maps/check_in_map.go`

```go
package maps

import (
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
)

func CheckInEntityToDto(e *entities.CheckIn) *dto.CheckInResponse {
	if e == nil {
		return nil
	}
	var deletedAt *time.Time
	if e.DeletedAt.Valid {
		deletedAt = &e.DeletedAt.Time
	}

	var userDto dto.UserServiceResponse
	if u := UserEntityToDto(&e.User); u != nil {
		userDto = *u
	}

	var roomDto dto.RoomResponse
	if r := RoomEntityToDto(&e.Room); r != nil {
		roomDto = *r
	}

	var paymentDto dto.PaymentResponse
	if p := PaymentEntityToDto(&e.Payment); p != nil {
		paymentDto = *p
	}

	return &dto.CheckInResponse{
		BaseEntityDto: dto.BaseEntityDto{
			ID:        e.ID,
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
			DeletedAt: deletedAt,
		},
		CheckInPayload: dto.CheckInPayload{
			Name:                e.Name,
			Note:                e.Note,
			ReservationDuration: e.ReservationDuration,
			UserID:              e.UserID,
			RoomID:              e.RoomID,
			PaymentID:           e.PaymentID,
		},
		User:    userDto,
		Room:    roomDto,
		Payment: paymentDto,
	}
}

func CheckInDtoToEntity(d *dto.CheckInPayload) *entities.CheckIn {
	return &entities.CheckIn{
		Name:                d.Name,
		Note:                d.Note,
		ReservationDuration: d.ReservationDuration,
		UserID:              d.UserID,
		RoomID:              d.RoomID,
		PaymentID:           d.PaymentID,
	}
}
```

#### `backend/core/models/maps/check_out_map.go`

```go
package maps

import (
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
)

func CheckOutEntityToDto(e *entities.CheckOut) *dto.CheckOutResponse {
	if e == nil {
		return nil
	}
	var deletedAt *time.Time
	if e.DeletedAt.Valid {
		deletedAt = &e.DeletedAt.Time
	}

	var roomDto dto.RoomResponse
	if r := RoomEntityToDto(&e.Room); r != nil {
		roomDto = *r
	}

	return &dto.CheckOutResponse{
		BaseEntityDto: dto.BaseEntityDto{
			ID:        e.ID,
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
			DeletedAt: deletedAt,
		},
		CheckOutPayload: dto.CheckOutPayload{
			Note:    e.Note,
			RoomsID: e.RoomsID,
		},
		DaysLate: e.DaysLate,
		Room:     roomDto,
	}
}

func CheckOutDtoToEntity(d *dto.CheckOutPayload) *entities.CheckOut {
	return &entities.CheckOut{
		Note:    d.Note,
		RoomsID: d.RoomsID,
	}
}
```

---

### 5. Repositories (`backend/core/repositories/`)

#### `backend/core/repositories/users_repo.go`

```go
package repositories

import (
	"errors"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(u *entities.User) error {
	return r.db.Create(u).Error
}

func (r *UserRepo) FindAll(limit, page int) ([]entities.User, int64, error) {
	users := []entities.User{}
	var total int64
	if err := r.db.Model(&entities.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.
		Order("created_at DESC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Find(&users).Error
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r *UserRepo) FindByID(id uuid.UUID) (*entities.User, error) {
	var user entities.User
	err := r.db.Where("id = ?", id).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) FindByEmailOrUsername(identity string) (*entities.User, error) {
	var user entities.User
	err := r.db.Where("email = ? OR username = ?", identity, identity).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) Replace(id uuid.UUID, data *entities.User) (*entities.User, error) {
	var user entities.User
	resp := r.db.Model(&user).
		Clauses(clause.Returning{}).
		Where("id = ?", id).
		Omit("id", "created_at").
		Updates(data)
	if resp.Error != nil {
		return nil, resp.Error
	}
	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}
	return &user, nil
}

func (r *UserRepo) Delete(id uuid.UUID) (*entities.User, error) {
	var user entities.User
	if err := r.db.First(&user, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	resp := r.db.Delete(&user)
	if resp.Error != nil {
		return nil, resp.Error
	}
	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}
	return &user, nil
}
```

#### `backend/core/repositories/room_repo.go`

```go
package repositories

import (
	"errors"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RoomRepo struct {
	db *gorm.DB
}

func NewRoomRepo(db *gorm.DB) *RoomRepo {
	return &RoomRepo{db: db}
}

func (r *RoomRepo) Create(rm *entities.Room) error {
	return r.db.Create(rm).Error
}

func (r *RoomRepo) FindAll(limit, page int, categoryName string) ([]entities.Room, int64, error) {
	rooms := []entities.Room{}
	var total int64

	query := r.db.Model(&entities.Room{})

	if categoryName != "" {
		query = query.
			Joins("JOIN categories ON categories.id = rooms.category_id AND categories.deleted_at IS NULL").
			Where("categories.name ILIKE ?", categoryName+"%")
	}

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Session(&gorm.Session{}).
		Order("rooms.room_number ASC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Preload("Category").
		Find(&rooms).Error

	if err != nil {
		return nil, 0, err
	}

	return rooms, total, nil
}

func (r *RoomRepo) FindByID(id uuid.UUID) (*entities.Room, error) {
	var room entities.Room
	err := r.db.Where("id = ?", id).Preload("Category").First(&room).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	return &room, nil
}

func (r *RoomRepo) FindByRoomNumber(roomNumber int) (*entities.Room, error) {
	var room entities.Room
	err := r.db.Where("room_number = ?", roomNumber).Preload("Category").First(&room).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &room, nil
}

func (r *RoomRepo) Replace(id uuid.UUID, data *entities.Room) (*entities.Room, error) {
	var room entities.Room
	resp := r.db.Model(&room).Clauses(clause.Returning{}).Where("id = ?", id).Omit("id", "created_at").Updates(data)
	if resp.Error != nil {
		return nil, resp.Error
	}

	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}
	return r.FindByID(id)
}

func (r *RoomRepo) Delete(id uuid.UUID) (*entities.Room, error) {
	var room entities.Room

	if err := r.db.
		Preload("Category").
		First(&room, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	resp := r.db.Delete(&room)
	if resp.Error != nil {
		return nil, resp.Error
	}
	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}
	return &room, nil
}
```

#### `backend/core/repositories/payment_repo.go`

```go
package repositories

import (
	"errors"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PaymentRepo struct {
	db *gorm.DB
}

func NewPaymentRepo(db *gorm.DB) *PaymentRepo {
	return &PaymentRepo{db: db}
}

func (r *PaymentRepo) Create(data *entities.Payment) error {
	return r.db.Create(data).Error
}

func (r *PaymentRepo) FindAll(limit, page int) ([]entities.Payment, int64, error) {
	payments := []entities.Payment{}
	var total int64
	if err := r.db.Model(&entities.Payment{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.
		Order("created_at DESC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Find(&payments).Error
	if err != nil {
		return nil, 0, err
	}

	return payments, total, nil
}

func (r *PaymentRepo) FindByID(id uuid.UUID) (*entities.Payment, error) {
	var payment entities.Payment
	err := r.db.Where("id = ?", id).First(&payment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &payment, nil
}

func (r *PaymentRepo) Replace(id uuid.UUID, p *entities.Payment) (*entities.Payment, error) {
	res := r.db.Model(&entities.Payment{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"midtrans_payment_id":    p.MidtransPaymentID,
			"midtrans_signature_key": p.MidtransSignatureKey,
			"payment_type":           p.PaymentType,
			"status":                 p.Status,
			"paid_at":                p.PaidAt,
		})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}
	return p, nil
}

func (r *PaymentRepo) MarkRoomOccupiedByPaymentID(paymentID uuid.UUID) error {
	var checkIn entities.CheckIn
	err := r.db.Where("payment_id = ?", paymentID).Order("created_at DESC").First(&checkIn).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	return r.db.Model(&entities.Room{}).
		Where("id = ?", checkIn.RoomID).
		Update("room_status", "occupied").Error
}

func (r *PaymentRepo) CountCheckIns(id uuid.UUID) (int64, error) {
	var total int64
	err := r.db.Model(&entities.CheckIn{}).Where("payment_id = ?", id).Count(&total).Error
	return total, err
}

func (r *PaymentRepo) Delete(id uuid.UUID) (*entities.Payment, error) {
	var payment entities.Payment
	if err := r.db.First(&payment, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	resp := r.db.Clauses(clause.Returning{}).Delete(&payment, id)
	if resp.Error != nil {
		return nil, resp.Error
	}
	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}
	return &payment, nil
}
```

#### `backend/core/repositories/check_in_repo.go`

```go
package repositories

import (
	"errors"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CheckInRepo struct {
	db *gorm.DB
}

func NewCheckInRepo(db *gorm.DB) *CheckInRepo {
	return &CheckInRepo{db: db}
}

func (r *CheckInRepo) Create(c *entities.CheckIn) error {
	return r.db.Create(c).Error
}

func (r *CheckInRepo) ExistsByPaymentID(paymentID uuid.UUID) (bool, error) {
	var total int64
	err := r.db.Model(&entities.CheckIn{}).Where("payment_id = ?", paymentID).Count(&total).Error
	return total > 0, err
}

func (r *CheckInRepo) applyFilters(query *gorm.DB, paymentStatus *string, category string) *gorm.DB {
	if paymentStatus != nil && *paymentStatus != "" {
		query = query.
			Joins("JOIN payments ON payments.id = check_ins.payment_id AND payments.deleted_at IS NULL").
			Where("payments.status = ?", *paymentStatus)
	}
	if category != "" {
		query = query.
			Joins("JOIN rooms ON rooms.id = check_ins.room_id AND rooms.deleted_at IS NULL").
			Joins("JOIN categories ON categories.id = rooms.category_id AND categories.deleted_at IS NULL").
			Where("categories.name ILIKE ?", category+"%")
	}
	return query
}

func (r *CheckInRepo) FindAll(limit, page int, paymentStatus *string, category string) ([]entities.CheckIn, int64, error) {
	checkins := []entities.CheckIn{}
	var total int64

	query := r.applyFilters(r.db.Model(&entities.CheckIn{}), paymentStatus, category)

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Session(&gorm.Session{}).
		Order("check_ins.created_at DESC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Preload("Room").
		Preload("Room.Category").
		Preload("Payment").
		Preload("User").
		Find(&checkins).Error
	if err != nil {
		return nil, 0, err
	}

	return checkins, total, nil
}

func (r *CheckInRepo) FindByID(id uuid.UUID) (*entities.CheckIn, error) {
	var checkin entities.CheckIn
	err := r.db.
		Where("id = ?", id).
		Preload("Room").
		Preload("Room.Category").
		Preload("Payment").
		Preload("User").
		First(&checkin).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &checkin, nil
}

func (r *CheckInRepo) FindByUserID(userId uuid.UUID, limit, page int, paymentStatus *string, category string) ([]entities.CheckIn, int64, error) {
	checkins := []entities.CheckIn{}
	var total int64

	query := r.db.Model(&entities.CheckIn{}).Where("check_ins.user_id = ?", userId)
	query = r.applyFilters(query, paymentStatus, category)

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Session(&gorm.Session{}).
		Order("check_ins.created_at DESC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Preload("Room").
		Preload("Room.Category").
		Preload("Payment").
		Preload("User").
		Find(&checkins).Error
	if err != nil {
		return nil, 0, err
	}

	return checkins, total, nil
}

func (r *CheckInRepo) Delete(id uuid.UUID) (*entities.CheckIn, error) {
	var checkin entities.CheckIn
	if err := r.db.
		Preload("Room").
		Preload("Room.Category").
		Preload("Payment").
		Preload("User").
		First(&checkin, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	resp := r.db.Delete(&checkin)
	if resp.Error != nil {
		return nil, resp.Error
	}
	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}
	return &checkin, nil
}
```

#### `backend/core/repositories/check_out_repo.go`

```go
package repositories

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CheckOutRepo struct {
	db *gorm.DB
}

func NewCheckOutRepo(db *gorm.DB) *CheckOutRepo {
	return &CheckOutRepo{db: db}
}

func (r *CheckOutRepo) Create(c *entities.CheckOut) error {
	return r.db.Create(c).Error
}

// CreateForUser memvalidasi reservasi dan melakukan checkout dalam satu transaksi.
func (r *CheckOutRepo) CreateForUser(
	userID uuid.UUID,
	roomID uuid.UUID,
	note *string,
) (*entities.CheckOut, error) {
	var checkout entities.CheckOut

	err := r.db.Transaction(func(tx *gorm.DB) error {
		var room entities.Room
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&room, "id = ?", roomID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return models.ErrNotFound
			}
			return err
		}

		if room.RoomStatus != "occupied" {
			return fmt.Errorf("%w: room is not occupied", models.ErrBadRequest)
		}

		var checkin entities.CheckIn
		if err := tx.
			Joins("JOIN payments ON payments.id = check_ins.payment_id AND payments.deleted_at IS NULL").
			Where("check_ins.user_id = ? AND check_ins.room_id = ? AND payments.status = ?", userID, roomID, "success").
			Order("check_ins.created_at DESC").
			First(&checkin).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("%w: paid check-in not found for this user and room", models.ErrNotFound)
			}
			return err
		}

		var existingCheckout entities.CheckOut
		err := tx.Where("rooms_id = ? AND created_at >= ?", roomID, checkin.CreatedAt).
			First(&existingCheckout).Error
		if err == nil {
			return fmt.Errorf("%w: this reservation has already been checked out", models.ErrDuplicate)
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		dueDate := checkin.CreatedAt.AddDate(0, 0, checkin.ReservationDuration)
		now := time.Now()
		daysLate := 0
		if now.After(dueDate) {
			daysLate = int(math.Ceil(now.Sub(dueDate).Hours() / 24))
		}

		finalNote := note
		if daysLate > 0 {
			base := ""
			if note != nil {
				base = strings.TrimSpace(*note)
			}
			if !strings.HasSuffix(base, "(terlambat)") {
				if base == "" {
					base = "(terlambat)"
				} else {
					base = base + " (terlambat)"
				}
			}
			finalNote = &base
		}

		checkout = entities.CheckOut{
			Note:     finalNote,
			RoomsID:  roomID,
			DaysLate: daysLate,
		}

		if err := tx.Create(&checkout).Error; err != nil {
			return err
		}

		if err := tx.Model(&room).Update("room_status", "available").Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return r.FindByID(checkout.ID)
}

func (r *CheckOutRepo) FindByID(id uuid.UUID) (*entities.CheckOut, error) {
	var checkout entities.CheckOut
	err := r.db.
		Where("id = ?", id).
		Preload("Room").
		Preload("Room.Category").
		First(&checkout).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &checkout, nil
}

func (r *CheckOutRepo) FindByIDForUser(id, userID uuid.UUID) (*entities.CheckOut, error) {
	var checkout entities.CheckOut
	err := r.db.
		Where("check_outs.id = ?", id).
		Where(`(
			SELECT ci.user_id FROM check_ins ci
			WHERE ci.room_id = check_outs.rooms_id
			  AND ci.created_at <= check_outs.created_at
			  AND ci.deleted_at IS NULL
			ORDER BY ci.created_at DESC
			LIMIT 1
		) = ?`, userID).
		Preload("Room").
		Preload("Room.Category").
		First(&checkout).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &checkout, nil
}

func (r *CheckOutRepo) FindByUserID(userID uuid.UUID, limit, page int, category string) ([]entities.CheckOut, int64, error) {
	checkouts := []entities.CheckOut{}
	var total int64

	query := r.db.Model(&entities.CheckOut{}).
		Where(`(
			SELECT ci.user_id FROM check_ins ci
			WHERE ci.room_id = check_outs.rooms_id
			  AND ci.created_at <= check_outs.created_at
			  AND ci.deleted_at IS NULL
			ORDER BY ci.created_at DESC
			LIMIT 1
		) = ?`, userID)

	if category != "" {
		query = query.
			Joins("JOIN rooms ON rooms.id = check_outs.rooms_id AND rooms.deleted_at IS NULL").
			Joins("JOIN categories ON categories.id = rooms.category_id AND categories.deleted_at IS NULL").
			Where("categories.name ILIKE ?", category+"%")
	}

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Session(&gorm.Session{}).
		Order("check_outs.created_at DESC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Preload("Room").
		Preload("Room.Category").
		Find(&checkouts).Error
	if err != nil {
		return nil, 0, err
	}

	return checkouts, total, nil
}

func (r *CheckOutRepo) FindAll(limit, page int, category string) ([]entities.CheckOut, int64, error) {
	checkouts := []entities.CheckOut{}
	var total int64

	query := r.db.Model(&entities.CheckOut{})
	if category != "" {
		query = query.
			Joins("JOIN rooms ON rooms.id = check_outs.rooms_id AND rooms.deleted_at IS NULL").
			Joins("JOIN categories ON categories.id = rooms.category_id AND categories.deleted_at IS NULL").
			Where("categories.name ILIKE ?", category+"%")
	}

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Session(&gorm.Session{}).
		Order("check_outs.created_at DESC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Preload("Room").
		Preload("Room.Category").
		Find(&checkouts).Error
	if err != nil {
		return nil, 0, err
	}

	return checkouts, total, nil
}

func (r *CheckOutRepo) Delete(id uuid.UUID) (*entities.CheckOut, error) {
	var checkout entities.CheckOut
	if err := r.db.
		Preload("Room").
		Preload("Room.Category").
		First(&checkout, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	resp := r.db.Delete(&checkout)
	if resp.Error != nil {
		return nil, resp.Error
	}
	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}
	return &checkout, nil
}
```

---

### 6. Integration Midtrans (`backend/pkg/integrations/midtrans_payment.go`)

```go
package integrations

import (
	"fmt"
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/google/uuid"
	"github.com/midtrans/midtrans-go/coreapi"
)

type IPaymentMidtrans interface {
	UpdateFromMidtrans(id string, signatureKey string, resp *coreapi.TransactionStatusResponse) error
}

type PaymentMidtrans struct {
	paymentRepo *repositories.PaymentRepo
}

func (pm *PaymentMidtrans) UpdateFromMidtrans(
	id string,
	signatureKey string,
	resp *coreapi.TransactionStatusResponse,
) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return err
	}

	p, err := pm.paymentRepo.FindByID(uid)
	if err != nil {
		return err
	}
	if p == nil {
		return models.ErrNotFound
	}

	p.MidtransPaymentID = &resp.TransactionID
	p.MidtransSignatureKey = &signatureKey
	p.PaymentType = &resp.PaymentType

	switch resp.TransactionStatus {
	case "capture":
		switch resp.FraudStatus {
		case "accept":
			p.Status = "success"
		case "challenge":
			p.Status = "challenge"
		}
	case "settlement":
		p.Status = "success"
	case "pending":
		p.Status = "pending"
	case "deny":
		p.Status = "deny"
	case "cancel", "expire":
		p.Status = "failure"
	}

	fmt.Printf("midtrans: status=%q fraud=%q -> p.Status=%q\n",
		resp.TransactionStatus, resp.FraudStatus, p.Status)

	if p.Status == "success" && p.PaidAt == nil {
		now := time.Now()
		p.PaidAt = &now
	}

	if _, err = pm.paymentRepo.Replace(uid, p); err != nil {
		return err
	}

	if p.Status == "success" {
		if err := pm.paymentRepo.MarkRoomOccupiedByPaymentID(uid); err != nil {
			return err
		}
	}

	return nil
}

func NewPaymentMidtrans(repo *repositories.PaymentRepo) IPaymentMidtrans {
	return &PaymentMidtrans{paymentRepo: repo}
}
```

---

### 7. Services (`backend/core/services/`)

#### `backend/core/services/user_service.go`

```go
package services

import (
	"errors"
	"strings"
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/maps"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	AccessTTL  = 15 * time.Minute
	RefreshTTL = 7 * 24 * time.Hour
)

type UserService struct {
	cfg  *configs.Config
	repo *repositories.UserRepo
}

func NewUserService(repo *repositories.UserRepo, cfg *configs.Config) *UserService {
	return &UserService{
		cfg:  cfg,
		repo: repo,
	}
}

func (s *UserService) issueJWT(id uuid.UUID, role string) (string, string, error) {
	access, err := utils.SignJWT(id, role, "access", AccessTTL, s.cfg.Jwt.AccessSecret)
	if err != nil {
		return "", "", err
	}
	refresh, err := utils.SignJWT(id, role, "refresh", RefreshTTL, s.cfg.Jwt.RefreshSecret)
	if err != nil {
		return "", "", err
	}
	return access, refresh, nil
}

func (s *UserService) RegisterUser(data dto.RegisterUserPayload) (*dto.UserServiceResponse, error) {
	email := strings.TrimSpace(data.Email)
	_, err := s.repo.FindByEmailOrUsername(email)
	if err == nil {
		return nil, models.ErrDuplicateValue("email")
	}
	if !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	username := strings.TrimSpace(data.Username)
	_, err = s.repo.FindByEmailOrUsername(username)
	if err == nil {
		return nil, models.ErrDuplicateValue("username")
	}
	if !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u := &entities.User{
		Username: username,
		Email:    email,
		NoTelp:   strings.TrimSpace(data.NoTelp),
		Role:     data.Role,
		Password: string(hash),
	}
	if err := s.repo.Create(u); err != nil {
		return nil, err
	}
	return maps.UserEntityToDto(u), nil
}

func (s *UserService) Login(data dto.LoginPayload) (*dto.UserServiceResponse, string, string, error) {
	identity := strings.TrimSpace(data.Identity)
	u, findErr := s.repo.FindByEmailOrUsername(identity)
	hash := models.DummyHash
	if findErr == nil {
		hash = []byte(u.Password)
	}
	cmpErr := bcrypt.CompareHashAndPassword(hash, []byte(data.Password))
	if findErr != nil || cmpErr != nil {
		return nil, "", "", models.ErrInvalidCredential
	}

	access, refresh, err := s.issueJWT(u.ID, u.Role)
	if err != nil {
		return nil, "", "", err
	}
	return maps.UserEntityToDto(u), access, refresh, nil
}

func (s *UserService) Refresh(refreshToken string) (string, string, error) {
	claims, err := utils.ParseJWT(refreshToken, s.cfg.Jwt.RefreshSecret, "refresh")
	if err != nil {
		return "", "", err
	}
	user, err := s.repo.FindByID(claims.UserID)
	if err != nil {
		return "", "", models.ErrInvalidToken
	}
	return s.issueJWT(user.ID, user.Role)
}

func (s *UserService) GetUser(id uuid.UUID) (*dto.UserServiceResponse, error) {
	u, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return maps.UserEntityToDto(u), nil
}

func (s *UserService) GetAllUsers(params dto.QueryParamBase) ([]dto.UserServiceResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	users, total, err := s.repo.FindAll(limit, page)
	if err != nil {
		return nil, nil, err
	}

	resp := make([]dto.UserServiceResponse, 0, len(users))
	for i := range users {
		resp = append(resp, *maps.UserEntityToDto(&users[i]))
	}
	meta := maps.MetaRepo(limit, page, total, params)
	return resp, meta, nil
}

func (s *UserService) UpdateUser(id uuid.UUID, actor *dto.UserServiceResponse, data dto.UpdateUserPayload) (*dto.UserServiceResponse, error) {
	if actor.Role != "admin" && actor.ID != id {
		return nil, models.ErrForbidden
	}

	current, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	email := strings.TrimSpace(data.Email)
	if existing, err := s.repo.FindByEmailOrUsername(email); err == nil && existing.ID != id {
		return nil, models.ErrDuplicateValue("email")
	} else if err != nil && !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	username := strings.TrimSpace(data.Username)
	if existing, err := s.repo.FindByEmailOrUsername(username); err == nil && existing.ID != id {
		return nil, models.ErrDuplicateValue("username")
	} else if err != nil && !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	updateEntity := &entities.User{
		Username: username,
		Email:    email,
		NoTelp:   strings.TrimSpace(data.NoTelp),
		Role:     current.Role,
	}

	if actor.Role == "admin" && data.Role != nil && *data.Role != "" {
		updateEntity.Role = *data.Role
	}

	if data.Password != nil && strings.TrimSpace(*data.Password) != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(*data.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		updateEntity.Password = string(hash)
	}

	updated, err := s.repo.Replace(id, updateEntity)
	if err != nil {
		return nil, err
	}
	return maps.UserEntityToDto(updated), nil
}

func (s *UserService) DeleteUser(id uuid.UUID, actor *dto.UserServiceResponse) (*dto.UserServiceResponse, error) {
	if actor.Role != "admin" && actor.ID != id {
		return nil, models.ErrForbidden
	}

	target, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Sesuai ROUTING.md: hapus akun asalkan bukan role admin
	if target.Role == "admin" {
		return nil, models.ErrInUseBy("admin role cannot be deleted")
	}

	deleted, err := s.repo.Delete(id)
	if err != nil {
		return nil, err
	}
	return maps.UserEntityToDto(deleted), nil
}
```

#### `backend/core/services/room_service.go`

```go
package services

import (
	"errors"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/maps"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
)

type RoomService struct {
	repo         *repositories.RoomRepo
	categoryRepo *repositories.CategoryRepo
}

func NewRoomService(repo *repositories.RoomRepo, categoryRepo *repositories.CategoryRepo) *RoomService {
	return &RoomService{repo: repo, categoryRepo: categoryRepo}
}

func (s *RoomService) NewRoom(data dto.RoomPayload) (*dto.RoomResponse, error) {
	if _, err := s.categoryRepo.FindByID(data.CategoryID); err != nil {
		return nil, err
	}

	if _, err := s.repo.FindByRoomNumber(data.RoomNumber); err == nil {
		return nil, models.ErrDuplicateValue("room_number")
	} else if !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	room := maps.RoomDtoToEntity(&data)
	if err := s.repo.Create(room); err != nil {
		return nil, err
	}
	created, err := s.repo.FindByID(room.ID)
	if err != nil {
		return nil, err
	}
	return maps.RoomEntityToDto(created), nil
}

func (s *RoomService) GetRoom(params dto.RoomQueryParams) ([]dto.RoomResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	r, total, err := s.repo.FindAll(limit, page, params.Category)
	if err != nil {
		return nil, nil, err
	}

	rooms := make([]dto.RoomResponse, 0, len(r))
	for i := range r {
		rooms = append(rooms, *maps.RoomEntityToDto(&r[i]))
	}

	meta := maps.MetaRepo(limit, page, total, params)
	return rooms, meta, nil
}

func (s *RoomService) GetRoomByID(id uuid.UUID) (*dto.RoomResponse, error) {
	room, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return maps.RoomEntityToDto(room), nil
}

func (s *RoomService) UpdateRoom(id uuid.UUID, data dto.RoomPayload) (*dto.RoomResponse, error) {
	if _, err := s.categoryRepo.FindByID(data.CategoryID); err != nil {
		return nil, err
	}

	if existing, err := s.repo.FindByRoomNumber(data.RoomNumber); err == nil && existing.ID != id {
		return nil, models.ErrDuplicateValue("room_number")
	} else if err != nil && !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	room := maps.RoomDtoToEntity(&data)
	uRoom, err := s.repo.Replace(id, room)
	if err != nil {
		return nil, err
	}
	return maps.RoomEntityToDto(uRoom), nil
}

func (s *RoomService) DeleteRoom(id uuid.UUID) (*dto.RoomResponse, error) {
	room, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if room.RoomStatus == "occupied" {
		return nil, models.ErrInUseBy("active occupancy")
	}

	dRoom, err := s.repo.Delete(id)
	if err != nil {
		return nil, err
	}
	return maps.RoomEntityToDto(dRoom), nil
}
```

#### `backend/core/services/payment_service.go`

```go
package services

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/maps"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/integrations"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
)

type PaymentService struct {
	repo     *repositories.PaymentRepo
	midtrans integrations.MidtransService
}

func NewPaymentService(repo *repositories.PaymentRepo, midtrans integrations.MidtransService) *PaymentService {
	return &PaymentService{repo: repo, midtrans: midtrans}
}

func (s *PaymentService) CreatePayment(data dto.PaymentPayload) (*dto.PaymentResponse, error) {
	payment := maps.PaymentDtoToEntity(&data, nil, nil)
	payment.ID = uuid.New()
	if err := s.midtrans.GenerateSnapURL(payment); err != nil {
		return nil, err
	}
	if err := s.repo.Create(payment); err != nil {
		return nil, err
	}
	return maps.PaymentEntityToDto(payment), nil
}

func (s *PaymentService) GetPayment(params dto.QueryParamBase) ([]dto.PaymentResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	p, total, err := s.repo.FindAll(limit, page)
	if err != nil {
		return nil, nil, err
	}

	payments := make([]dto.PaymentResponse, 0, len(p))
	for i := range p {
		payments = append(payments, *maps.PaymentEntityToDto(&p[i]))
	}
	meta := maps.MetaRepo(limit, page, total, params)
	return payments, meta, nil
}

func (s *PaymentService) GetPaymentByID(id uuid.UUID) (*dto.PaymentResponse, error) {
	payment, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return maps.PaymentEntityToDto(payment), nil
}

func (s *PaymentService) DeletePayment(id uuid.UUID) (*dto.PaymentResponse, error) {
	count, err := s.repo.CountCheckIns(id)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, models.ErrInUseBy("check_ins")
	}

	payment, err := s.repo.Delete(id)
	if err != nil {
		return nil, err
	}
	return maps.PaymentEntityToDto(payment), nil
}
```

#### `backend/core/services/check_in_service.go`

```go
package services

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/maps"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
)

type CheckInService struct {
	repo        *repositories.CheckInRepo
	roomRepo    *repositories.RoomRepo
	paymentRepo *repositories.PaymentRepo
}

func NewCheckInService(
	repo *repositories.CheckInRepo,
	roomRepo *repositories.RoomRepo,
	paymentRepo *repositories.PaymentRepo,
) *CheckInService {
	return &CheckInService{
		repo:        repo,
		roomRepo:    roomRepo,
		paymentRepo: paymentRepo,
	}
}

func (s *CheckInService) CreateCheckIn(data dto.CheckInPayload) (*dto.CheckInResponse, error) {
	room, err := s.roomRepo.FindByID(data.RoomID)
	if err != nil {
		return nil, err
	}
	if room.RoomStatus != "available" {
		return nil, models.ErrRoomNotAvailable
	}

	if _, err := s.paymentRepo.FindByID(data.PaymentID); err != nil {
		return nil, err
	}

	used, err := s.repo.ExistsByPaymentID(data.PaymentID)
	if err != nil {
		return nil, err
	}
	if used {
		return nil, models.ErrDuplicateValue("payment_id")
	}

	checkIn := maps.CheckInDtoToEntity(&data)
	if err := s.repo.Create(checkIn); err != nil {
		return nil, err
	}

	created, err := s.repo.FindByID(checkIn.ID)
	if err != nil {
		return nil, err
	}
	return maps.CheckInEntityToDto(created), nil
}

func resolvePaymentStatusFilter(params dto.CheckInQueryParams) *string {
	if params.PaymentStatus != nil && *params.PaymentStatus != "" {
		return params.PaymentStatus
	}
	if params.Status != nil && *params.Status != "" {
		return params.Status
	}
	return nil
}

func (s *CheckInService) GetCheckIn(params dto.CheckInQueryParams) ([]dto.CheckInResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	statusFilter := resolvePaymentStatusFilter(params)
	c, total, err := s.repo.FindAll(limit, page, statusFilter, params.Category)
	if err != nil {
		return nil, nil, err
	}

	checkIns := make([]dto.CheckInResponse, 0, len(c))
	for i := range c {
		checkIns = append(checkIns, *maps.CheckInEntityToDto(&c[i]))
	}
	meta := maps.MetaRepo(limit, page, total, params)
	return checkIns, meta, nil
}

func (s *CheckInService) GetMyCheckIn(id uuid.UUID, params dto.CheckInQueryParams) ([]dto.CheckInResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	statusFilter := resolvePaymentStatusFilter(params)
	c, total, err := s.repo.FindByUserID(id, limit, page, statusFilter, params.Category)
	if err != nil {
		return nil, nil, err
	}

	checkIns := make([]dto.CheckInResponse, 0, len(c))
	for i := range c {
		checkIns = append(checkIns, *maps.CheckInEntityToDto(&c[i]))
	}
	meta := maps.MetaRepo(limit, page, total, params)
	return checkIns, meta, nil
}

func (s *CheckInService) GetCheckInByID(id uuid.UUID) (*dto.CheckInResponse, error) {
	c, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return maps.CheckInEntityToDto(c), nil
}

func (s *CheckInService) GetMyCheckInByID(id, userID uuid.UUID) (*dto.CheckInResponse, error) {
	c, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if c.UserID != userID {
		return nil, models.ErrForbidden
	}
	return maps.CheckInEntityToDto(c), nil
}

func (s *CheckInService) DeleteCheckIn(id uuid.UUID) (*dto.CheckInResponse, error) {
	checkin, err := s.repo.Delete(id)
	if err != nil {
		return nil, err
	}
	return maps.CheckInEntityToDto(checkin), nil
}
```

#### `backend/core/services/check_out_service.go`

```go
package services

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/maps"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
)

type CheckOutService struct {
	repo *repositories.CheckOutRepo
}

func NewCheckOutService(repo *repositories.CheckOutRepo) *CheckOutService {
	return &CheckOutService{repo: repo}
}

func (s *CheckOutService) CreateCheckOut(
	userID uuid.UUID,
	data dto.CheckOutPayload,
) (*dto.CheckOutResponse, error) {
	checkout, err := s.repo.CreateForUser(userID, data.RoomsID, data.Note)
	if err != nil {
		return nil, err
	}
	return maps.CheckOutEntityToDto(checkout), nil
}

func (s *CheckOutService) GetCheckOut(
	params dto.RoomQueryParams,
) ([]dto.CheckOutResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	checkouts, total, err := s.repo.FindAll(limit, page, params.Category)
	if err != nil {
		return nil, nil, err
	}

	result := make([]dto.CheckOutResponse, 0, len(checkouts))
	for i := range checkouts {
		result = append(result, *maps.CheckOutEntityToDto(&checkouts[i]))
	}
	meta := maps.MetaRepo(limit, page, total, params)
	return result, meta, nil
}

func (s *CheckOutService) GetMyCheckOut(
	userID uuid.UUID,
	params dto.RoomQueryParams,
) ([]dto.CheckOutResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	checkouts, total, err := s.repo.FindByUserID(userID, limit, page, params.Category)
	if err != nil {
		return nil, nil, err
	}

	result := make([]dto.CheckOutResponse, 0, len(checkouts))
	for i := range checkouts {
		result = append(result, *maps.CheckOutEntityToDto(&checkouts[i]))
	}
	meta := maps.MetaRepo(limit, page, total, params)
	return result, meta, nil
}

func (s *CheckOutService) GetCheckOutByID(id uuid.UUID) (*dto.CheckOutResponse, error) {
	checkout, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return maps.CheckOutEntityToDto(checkout), nil
}

func (s *CheckOutService) GetMyCheckOutByID(id, userID uuid.UUID) (*dto.CheckOutResponse, error) {
	checkout, err := s.repo.FindByIDForUser(id, userID)
	if err != nil {
		return nil, err
	}
	return maps.CheckOutEntityToDto(checkout), nil
}

func (s *CheckOutService) DeleteCheckOut(id uuid.UUID) (*dto.CheckOutResponse, error) {
	checkout, err := s.repo.Delete(id)
	if err != nil {
		return nil, err
	}
	return maps.CheckOutEntityToDto(checkout), nil
}
```

---

### 8. Handlers (`backend/core/handlers/`)

#### `backend/core/handlers/helpers.go`

```go
package handlers

import (
	"errors"
	"log"
	"strings"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

var validate = validator.New()

func parseBody[T any](ctx *fiber.Ctx, out *T) error {
	if err := ctx.BodyParser(out); err != nil {
		return errors.New("Invalid body request")
	}
	if err := validate.Struct(out); err != nil {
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
			case "gt":
				message = e.Field() + " must be greater than " + e.Param()
			case "email":
				message = e.Field() + " must be a valid email"
			case "url":
				message = e.Field() + " must be a valid url"
			case "oneof":
				message = e.Field() + " must be one of [" + e.Param() + "]"
			default:
				message = e.Field() + " is invalid"
			}
			messages = append(messages, message)
		}
		return errors.New(strings.Join(messages, ", "))
	}
	return nil
}

func ParseIDQueryParam(ctx *fiber.Ctx) (uuid.UUID, error) {
	idStr := ctx.Params("id")
	parsed, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, models.ErrInvalidParams("id")
	}
	return parsed, nil
}

func ParseQueryParam[T any](c *fiber.Ctx) (*T, error) {
	var params T
	if err := c.QueryParser(&params); err != nil {
		return nil, models.ErrBadRequest
	}
	return &params, nil
}

func Fail(ctx *fiber.Ctx, status int, msg string) error {
	return ctx.Status(status).JSON(dto.ErrorResponse{
		Success: false,
		Status:  status,
		Message: msg,
	})
}

func Success[T any](ctx *fiber.Ctx, status int, msg string, data T, meta *dto.MetaRepo) error {
	var metaResponse *dto.MetaResponse

	if meta != nil {
		metaResponse = &dto.MetaResponse{
			MetaRepo:  *meta,
			TotalPage: utils.CalcTotalPage(meta.TotalRow, meta.Limit),
		}
	}

	return ctx.Status(status).JSON(dto.SuccessResponse[T]{
		Success: true,
		Status:  status,
		Message: msg,
		Data:    data,
		Meta:    metaResponse,
	})
}

func handleError(ctx *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, models.ErrNotFound):
		return Fail(ctx, fiber.StatusNotFound, err.Error())
	case errors.Is(err, models.ErrInvalidCredential),
		errors.Is(err, models.ErrInvalidToken),
		errors.Is(err, models.ErrNotLogin):
		return Fail(ctx, fiber.StatusUnauthorized, err.Error())
	case errors.Is(err, models.ErrForbidden),
		errors.Is(err, models.ErrNotAdmin),
		errors.Is(err, models.ErrNotUser):
		return Fail(ctx, fiber.StatusForbidden, err.Error())
	case errors.Is(err, models.ErrDuplicate),
		errors.Is(err, models.ErrInUse),
		errors.Is(err, models.ErrRoomNotAvailable):
		return Fail(ctx, fiber.StatusConflict, err.Error())
	case errors.Is(err, models.ErrInvalidParam),
		errors.Is(err, models.ErrBadRequest):
		return Fail(ctx, fiber.StatusBadRequest, err.Error())
	default:
		log.Printf("internal server error: %v", err)
		return Fail(ctx, fiber.StatusInternalServerError, "internal server error happened")
	}
}

func GetUserFromLocals(c *fiber.Ctx) *dto.UserServiceResponse {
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

func RenderData(c *fiber.Ctx, title string) fiber.Map {
	username := ""
	userId := ""
	userEmail := ""
	userNoTelp := ""
	userRole := ""
	isAuthed := false

	userData := GetUserFromLocals(c)
	if userData != nil {
		isAuthed = true
		username = userData.Username
		userId = userData.ID.String()
		userEmail = userData.Email
		userNoTelp = userData.NoTelp
		userRole = userData.Role
	}

	return fiber.Map{
		"Title":             title,
		"CSRFToken":         c.Locals(configs.CtxCsrfKey),
		"Username":          username,
		"UserID":            userId,
		"UserEmail":         userEmail,
		"UserNoTelp":        userNoTelp,
		"UserRole":          userRole,
		"IsAuthed":          isAuthed,
		"MidtransClientKey": c.Locals("midtrans_client_key"),
		"MidtransSnapURL":   c.Locals("midtrans_snap_url"),
	}
}
```

#### `backend/core/handlers/user_handler.go`

```go
package handlers

import (
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UserHandler struct {
	svc    *services.UserService
	secure bool
	msg    MessageFormatter
}

func NewUserHandler(svc *services.UserService, secure bool, entityName string) *UserHandler {
	return &UserHandler{
		svc:    svc,
		secure: secure,
		msg:    NewMessageFormatter(entityName),
	}
}

func (h *UserHandler) SetAuthCookies(ctx *fiber.Ctx, access, refresh string) {
	ctx.Cookie(&fiber.Cookie{
		Name:     configs.JWTAccessKey,
		Value:    access,
		Path:     "/",
		MaxAge:   int(services.AccessTTL.Seconds()),
		HTTPOnly: true,
		Secure:   h.secure,
		SameSite: "Lax",
	})
	ctx.Cookie(&fiber.Cookie{
		Name:     configs.JWTRefreshKey,
		Value:    refresh,
		Path:     "/",
		MaxAge:   int(services.RefreshTTL.Seconds()),
		HTTPOnly: true,
		Secure:   h.secure,
		SameSite: "Strict",
	})
}

func (h *UserHandler) ClearAuthCookies(ctx *fiber.Ctx) {
	past := time.Now().Add(-time.Hour)
	ctx.Cookie(&fiber.Cookie{
		Name:     configs.JWTAccessKey,
		Value:    "",
		Path:     "/",
		Expires:  past,
		HTTPOnly: true,
		Secure:   h.secure,
		SameSite: "Lax",
	})
	ctx.Cookie(&fiber.Cookie{
		Name:     configs.JWTRefreshKey,
		Value:    "",
		Path:     "/",
		Expires:  past,
		HTTPOnly: true,
		Secure:   h.secure,
		SameSite: "Strict",
	})
}

func (h *UserHandler) Register(ctx *fiber.Ctx) error {
	var data dto.RegisterUserNewPayload
	if err := parseBody(ctx, &data); err != nil {
		return Fail(ctx, fiber.StatusUnprocessableEntity, err.Error())
	}
	if data.ConfirmPassword != data.Password {
		return Fail(ctx, fiber.StatusBadRequest, "password and confirm password mismatch")
	}

	u, err := h.svc.RegisterUser(dto.RegisterUserPayload{
		RegisterUserNewPayload: data,
		Role:                   "user",
	})
	if err != nil {
		return handleError(ctx, err)
	}
	return Success(ctx, fiber.StatusCreated, h.msg.CreateSuccess(), u, nil)
}

func (h *UserHandler) RegisterByAdmin(ctx *fiber.Ctx) error {
	var data dto.RegisterUserPayload
	if err := parseBody(ctx, &data); err != nil {
		return Fail(ctx, fiber.StatusUnprocessableEntity, err.Error())
	}
	if data.ConfirmPassword != data.Password {
		return Fail(ctx, fiber.StatusBadRequest, "password and confirm password mismatch")
	}

	u, err := h.svc.RegisterUser(data)
	if err != nil {
		return handleError(ctx, err)
	}
	return Success(ctx, fiber.StatusCreated, h.msg.CreateSuccess(), u, nil)
}

func (h *UserHandler) Login(ctx *fiber.Ctx) error {
	var data dto.LoginPayload
	if err := parseBody(ctx, &data); err != nil {
		return Fail(ctx, fiber.StatusUnprocessableEntity, err.Error())
	}

	u, access, refresh, err := h.svc.Login(data)
	if err != nil {
		return handleError(ctx, err)
	}

	h.SetAuthCookies(ctx, access, refresh)

	redirectURL := "/"
	if u.Role == "admin" {
		redirectURL = "/admin"
	}

	response := fiber.Map{
		"user":         u,
		"redirect_url": redirectURL,
	}

	return Success(ctx, fiber.StatusOK, h.msg.LoginSuccess(), response, nil)
}

func (h *UserHandler) Refresh(ctx *fiber.Ctx) error {
	token := ctx.Cookies(configs.JWTRefreshKey)
	if token == "" {
		return Fail(ctx, fiber.StatusUnauthorized, models.ErrInvalidToken.Error())
	}
	access, refresh, err := h.svc.Refresh(token)
	if err != nil {
		h.ClearAuthCookies(ctx)
		return handleError(ctx, err)
	}
	h.SetAuthCookies(ctx, access, refresh)
	return ctx.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) Logout(ctx *fiber.Ctx) error {
	h.ClearAuthCookies(ctx)
	return ctx.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) Me(ctx *fiber.Ctx) error {
	user := GetUserFromLocals(ctx)
	if user == nil {
		return Fail(ctx, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}
	u, err := h.svc.GetUser(user.ID)
	if err != nil {
		return handleError(ctx, err)
	}
	return Success(ctx, fiber.StatusOK, h.msg.IndexSuccess(user.ID), u, nil)
}

func (h *UserHandler) GetAllUsers(ctx *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.QueryParamBase](ctx)
	if err != nil {
		return handleError(ctx, err)
	}
	users, meta, err := h.svc.GetAllUsers(*params)
	if err != nil {
		return handleError(ctx, err)
	}
	return Success(ctx, fiber.StatusOK, h.msg.IndexSuccess(uuid.Nil), users, meta)
}

func (h *UserHandler) GetUserByID(ctx *fiber.Ctx) error {
	id, err := ParseIDQueryParam(ctx)
	if err != nil {
		return handleError(ctx, err)
	}
	actor := GetUserFromLocals(ctx)
	if actor == nil {
		return Fail(ctx, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}
	if actor.Role != "admin" && actor.ID != id {
		return Fail(ctx, fiber.StatusForbidden, models.ErrForbidden.Error())
	}
	u, err := h.svc.GetUser(id)
	if err != nil {
		return handleError(ctx, err)
	}
	return Success(ctx, fiber.StatusOK, h.msg.IndexSuccess(id), u, nil)
}

func (h *UserHandler) UpdateUser(ctx *fiber.Ctx) error {
	id, err := ParseIDQueryParam(ctx)
	if err != nil {
		return handleError(ctx, err)
	}
	actor := GetUserFromLocals(ctx)
	if actor == nil {
		return Fail(ctx, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}
	var data dto.UpdateUserPayload
	if err := parseBody(ctx, &data); err != nil {
		return Fail(ctx, fiber.StatusUnprocessableEntity, err.Error())
	}
	u, err := h.svc.UpdateUser(id, actor, data)
	if err != nil {
		return handleError(ctx, err)
	}
	return Success(ctx, fiber.StatusOK, h.msg.UpdateSuccess(id), u, nil)
}

func (h *UserHandler) DeleteUser(ctx *fiber.Ctx) error {
	id, err := ParseIDQueryParam(ctx)
	if err != nil {
		return handleError(ctx, err)
	}
	actor := GetUserFromLocals(ctx)
	if actor == nil {
		return Fail(ctx, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}
	u, err := h.svc.DeleteUser(id, actor)
	if err != nil {
		return handleError(ctx, err)
	}
	if actor.ID == id {
		h.ClearAuthCookies(ctx)
	}
	return Success(ctx, fiber.StatusOK, h.msg.DeleteSuccess(id), u, nil)
}
```

#### `backend/core/handlers/room_handler.go`

```go
package handlers

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type RoomHandler struct {
	svc *services.RoomService
	msg MessageFormatter
}

func NewRoomHandler(svc *services.RoomService, entityName string) *RoomHandler {
	return &RoomHandler{
		svc: svc,
		msg: NewMessageFormatter(entityName),
	}
}

func (h *RoomHandler) NewRoom(c *fiber.Ctx) error {
	var data dto.RoomPayload
	if err := parseBody(c, &data); err != nil {
		return Fail(c, fiber.StatusUnprocessableEntity, err.Error())
	}

	r, err := h.svc.NewRoom(data)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusCreated, h.msg.CreateSuccess(), r, nil)
}

func (h *RoomHandler) GetRoomByID(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	room, err := h.svc.GetRoomByID(id)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(id), room, nil)
}

func (h *RoomHandler) GetAllRoom(c *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.RoomQueryParams](c)
	if err != nil {
		return handleError(c, err)
	}

	rooms, meta, err := h.svc.GetRoom(*params)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(uuid.Nil), rooms, meta)
}

func (h *RoomHandler) UpdateRoom(c *fiber.Ctx) error {
	var data dto.RoomPayload
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	if err := parseBody(c, &data); err != nil {
		return Fail(c, fiber.StatusUnprocessableEntity, err.Error())
	}

	r, err := h.svc.UpdateRoom(id, data)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.UpdateSuccess(id), r, nil)
}

func (h *RoomHandler) DeleteRoom(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	r, err := h.svc.DeleteRoom(id)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.DeleteSuccess(id), r, nil)
}
```

#### `backend/core/handlers/check_in_handler.go`

```go
package handlers

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CheckInHandler struct {
	svc  *services.CheckInService
	msg  MessageFormatter
	name string
}

func NewCheckInHandler(svc *services.CheckInService, entityName string) *CheckInHandler {
	return &CheckInHandler{svc: svc, msg: NewMessageFormatter(entityName), name: entityName}
}

func (h *CheckInHandler) NewCheckIn(c *fiber.Ctx) error {
	var data dto.CheckInPayload
	if err := parseBody(c, &data); err != nil {
		return Fail(c, fiber.StatusUnprocessableEntity, err.Error())
	}

	user := GetUserFromLocals(c)
	if user == nil {
		return Fail(c, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}

	if user.Role != "admin" || data.UserID == uuid.Nil {
		data.UserID = user.ID
	}

	chk, err := h.svc.CreateCheckIn(data)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusCreated, h.msg.CreateSuccess(), chk, nil)
}

func (h *CheckInHandler) GetAllCheckIn(c *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.CheckInQueryParams](c)
	if err != nil {
		return handleError(c, err)
	}
	chk, meta, err := h.svc.GetCheckIn(*params)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(uuid.Nil), chk, meta)
}

func (h *CheckInHandler) GetCheckInByID(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	chk, err := h.svc.GetCheckInByID(id)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(id), chk, nil)
}

func (h *CheckInHandler) GetMyCheckIn(c *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.CheckInQueryParams](c)
	if err != nil {
		return handleError(c, err)
	}
	user := GetUserFromLocals(c)
	if user == nil {
		return Fail(c, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}
	chk, meta, err := h.svc.GetMyCheckIn(user.ID, *params)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, "fetched "+h.name+" with user id: "+user.ID.String()+" successfully", chk, meta)
}

func (h *CheckInHandler) GetMyCheckInByID(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	user := GetUserFromLocals(c)
	if user == nil {
		return Fail(c, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}
	chk, err := h.svc.GetMyCheckInByID(id, user.ID)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(id), chk, nil)
}

func (h *CheckInHandler) DeleteCheckIn(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	chk, err := h.svc.DeleteCheckIn(id)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.DeleteSuccess(id), chk, nil)
}
```

#### `backend/core/handlers/check_out_handler.go`

```go
package handlers

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CheckOutHandler struct {
	svc  *services.CheckOutService
	msg  MessageFormatter
	name string
}

func NewCheckOutHandler(svc *services.CheckOutService, entityName string) *CheckOutHandler {
	return &CheckOutHandler{
		svc:  svc,
		msg:  NewMessageFormatter(entityName),
		name: entityName,
	}
}

func (h *CheckOutHandler) NewCheckOut(c *fiber.Ctx) error {
	var data dto.CheckOutPayload
	if err := parseBody(c, &data); err != nil {
		return Fail(c, fiber.StatusUnprocessableEntity, err.Error())
	}

	user := GetUserFromLocals(c)
	if user == nil {
		return Fail(c, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}

	checkout, err := h.svc.CreateCheckOut(user.ID, data)
	if err != nil {
		return handleError(c, err)
	}

	return Success(c, fiber.StatusCreated, h.msg.CreateSuccess(), checkout, nil)
}

func (h *CheckOutHandler) GetAllCheckOut(c *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.RoomQueryParams](c)
	if err != nil {
		return handleError(c, err)
	}

	checkouts, meta, err := h.svc.GetCheckOut(*params)
	if err != nil {
		return handleError(c, err)
	}

	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(uuid.Nil), checkouts, meta)
}

func (h *CheckOutHandler) GetMyCheckOut(c *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.RoomQueryParams](c)
	if err != nil {
		return handleError(c, err)
	}
	user := GetUserFromLocals(c)
	if user == nil {
		return Fail(c, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}

	checkouts, meta, err := h.svc.GetMyCheckOut(user.ID, *params)
	if err != nil {
		return handleError(c, err)
	}

	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(uuid.Nil), checkouts, meta)
}

func (h *CheckOutHandler) GetCheckOutByID(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	checkout, err := h.svc.GetCheckOutByID(id)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(id), checkout, nil)
}

func (h *CheckOutHandler) GetMyCheckOutByID(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	user := GetUserFromLocals(c)
	if user == nil {
		return Fail(c, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}
	checkout, err := h.svc.GetMyCheckOutByID(id, user.ID)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(id), checkout, nil)
}

func (h *CheckOutHandler) DeleteCheckOut(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	checkout, err := h.svc.DeleteCheckOut(id)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.DeleteSuccess(id), checkout, nil)
}
```

---

### 9. Middlewares (`backend/core/middlewares/`)

#### `backend/core/middlewares/auth.go`

```go
package middlewares

import (
	"log"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

func resolveWebUser(
	c *fiber.Ctx,
	userHandler *handlers.UserHandler,
	userService *services.UserService,
	cfg *configs.Config,
) *dto.UserServiceResponse {
	if existing := handlers.GetUserFromLocals(c); existing != nil {
		return existing
	}

	token := c.Cookies(configs.JWTAccessKey)
	if token != "" {
		if claims, err := utils.ParseJWT(token, cfg.Jwt.AccessSecret, "access"); err == nil {
			if user, err := userService.GetUser(claims.UserID); err == nil && user != nil {
				c.Locals(configs.CtxUserKey, user)
				return user
			}
		}
	}

	refreshToken := c.Cookies(configs.JWTRefreshKey)
	if refreshToken == "" {
		return nil
	}

	access, refresh, err := userService.Refresh(refreshToken)
	if err != nil {
		userHandler.ClearAuthCookies(c)
		return nil
	}

	userHandler.SetAuthCookies(c, access, refresh)

	claims, err := utils.ParseJWT(access, cfg.Jwt.AccessSecret, "access")
	if err != nil {
		return nil
	}

	user, err := userService.GetUser(claims.UserID)
	if err != nil || user == nil {
		return nil
	}

	c.Locals(configs.CtxUserKey, user)
	return user
}

func RedirectIfAuthed(
	userHandler *handlers.UserHandler,
	userService *services.UserService,
	cfg *configs.Config,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if user := resolveWebUser(c, userHandler, userService, cfg); user != nil {
			return c.Redirect(utils.GetReferer(c), fiber.StatusSeeOther)
		}
		return c.Next()
	}
}

func RequireLogin(
	userService *services.UserService,
	cfg *configs.Config,
	userHandler *handlers.UserHandler,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if user := resolveWebUser(c, userHandler, userService, cfg); user == nil {
			return c.Redirect("/login", fiber.StatusSeeOther)
		}
		return c.Next()
	}
}

func SetUserData(
	userService *services.UserService,
	cfg *configs.Config,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		snapURL := "https://app.sandbox.midtrans.com/snap/snap.js"
		if cfg.Midtrans.IsProdMidtransEnv {
			snapURL = "https://app.midtrans.com/snap/snap.js"
		}
		c.Locals("midtrans_client_key", cfg.Midtrans.MidtransClientKey)
		c.Locals("midtrans_snap_url", snapURL)

		token := c.Cookies(configs.JWTAccessKey)
		if token == "" {
			return c.Next()
		}

		claims, err := utils.ParseJWT(token, cfg.Jwt.AccessSecret, "access")
		if err != nil {
			log.Printf("[SetUserData] Parse JWT error: %v", err)
			return c.Next()
		}

		user, err := userService.GetUser(claims.UserID)
		if err != nil || user == nil {
			log.Printf("[SetUserData] Get user error: %v", err)
			return c.Next()
		}

		c.Locals(configs.CtxUserKey, user)
		return c.Next()
	}
}

func authenticateAPI(
	c *fiber.Ctx,
	userService *services.UserService,
	cfg *configs.Config,
) (*dto.UserServiceResponse, error) {
	token := c.Cookies(configs.JWTAccessKey)
	if token == "" {
		return nil, models.ErrNotLogin
	}

	claims, err := utils.ParseJWT(token, cfg.Jwt.AccessSecret, "access")
	if err != nil {
		return nil, models.ErrInvalidToken
	}

	user, err := userService.GetUser(claims.UserID)
	if err != nil || user == nil {
		return nil, models.ErrInvalidToken
	}

	c.Locals(configs.CtxUserKey, user)
	return user, nil
}

func ApiRequireLogin(
	userService *services.UserService,
	cfg *configs.Config,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if _, err := authenticateAPI(c, userService, cfg); err != nil {
			return handlers.Fail(c, fiber.StatusUnauthorized, err.Error())
		}
		return c.Next()
	}
}

func ApiRequireUser(
	userService *services.UserService,
	cfg *configs.Config,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, err := authenticateAPI(c, userService, cfg)
		if err != nil {
			return handlers.Fail(c, fiber.StatusUnauthorized, err.Error())
		}
		if user.Role != "user" {
			return handlers.Fail(c, fiber.StatusForbidden, models.ErrNotUser.Error())
		}
		return c.Next()
	}
}
```

#### `backend/core/middlewares/admin.go`

```go
package middlewares

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

func AdminOnly(
	userService *services.UserService,
	cfg *configs.Config,
	userHandler *handlers.UserHandler,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user := resolveWebUser(c, userHandler, userService, cfg)
		if user == nil {
			return c.Redirect("/login", fiber.StatusSeeOther)
		}
		if user.Role != "admin" {
			return c.Redirect(utils.GetReferer(c), fiber.StatusSeeOther)
		}
		return c.Next()
	}
}

func ApiRequireAdmin(
	userService *services.UserService,
	cfg *configs.Config,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, err := authenticateAPI(c, userService, cfg)
		if err != nil {
			return handlers.Fail(c, fiber.StatusUnauthorized, err.Error())
		}
		if user.Role != "admin" {
			return handlers.Fail(c, fiber.StatusForbidden, models.ErrNotAdmin.Error())
		}
		return c.Next()
	}
}
```

#### `backend/core/middlewares/rate_limit.go` _(File Baru)_

```go
package middlewares

import (
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func AuthRateLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        10,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP() + ":" + c.Path()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return handlers.Fail(c, fiber.StatusTooManyRequests, "too many attempts, please try again in a minute")
		},
	})
}

func ApiRateLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        120,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return handlers.Fail(c, fiber.StatusTooManyRequests, "too many requests, please slow down")
		},
	})
}
```

---

### 10. Routes & Entrypoint

#### `backend/core/routes/api.go`

```go
package routes

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/middlewares"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
)

var URLV1 string = "/api/v1"

func RegisterAPIRoutes(
	router fiber.Router,
	uh *handlers.UserHandler,
	rh *handlers.RoomHandler,
	ch *handlers.CategoryHandler,
	ph *handlers.PaymentHandler,
	cih *handlers.CheckInHandler,
	coh *handlers.CheckOutHandler,
	us *services.UserService,
	cfg *configs.Config,
) {
	v1 := router.Group(URLV1, middlewares.ApiRateLimiter())
	{
		// auth
		v1.Post("/auth/login", middlewares.AuthRateLimiter(), uh.Login)
		v1.Post("/auth/register", middlewares.AuthRateLimiter(), uh.Register)
		v1.Post("/auth/register-admin", middlewares.ApiRequireAdmin(us, cfg), uh.RegisterByAdmin)
		v1.Post("/auth/logout", middlewares.ApiRequireLogin(us, cfg), uh.Logout)
		v1.Get("/auth/me", middlewares.ApiRequireLogin(us, cfg), uh.Me)
		v1.Post("/auth/me", middlewares.ApiRequireLogin(us, cfg), uh.Me)
		v1.Get("/auth/refresh", uh.Refresh)
		v1.Post("/auth/refresh", uh.Refresh)

		// users
		v1.Get("/users", middlewares.ApiRequireAdmin(us, cfg), uh.GetAllUsers)
		v1.Get("/users/:id", middlewares.ApiRequireLogin(us, cfg), uh.GetUserByID)
		v1.Put("/users/:id", middlewares.ApiRequireLogin(us, cfg), uh.UpdateUser)
		v1.Delete("/users/:id", middlewares.ApiRequireLogin(us, cfg), uh.DeleteUser)

		// rooms
		v1.Get("/rooms", rh.GetAllRoom)
		v1.Get("/rooms/:id", rh.GetRoomByID)
		v1.Post("/rooms", middlewares.ApiRequireAdmin(us, cfg), rh.NewRoom)
		v1.Put("/rooms/:id", middlewares.ApiRequireAdmin(us, cfg), rh.UpdateRoom)
		v1.Delete("/rooms/:id", middlewares.ApiRequireAdmin(us, cfg), rh.DeleteRoom)

		// categories
		v1.Get("/categories", ch.GetAllCategory)
		v1.Get("/categories/:id", ch.GetCategoryByID)
		v1.Post("/categories", middlewares.ApiRequireAdmin(us, cfg), ch.NewCategory)
		v1.Put("/categories/:id", middlewares.ApiRequireAdmin(us, cfg), ch.UpdateCategory)
		v1.Delete("/categories/:id", middlewares.ApiRequireAdmin(us, cfg), ch.DeleteCategory)

		// payments
		v1.Get("/payments", middlewares.ApiRequireAdmin(us, cfg), ph.GetAllPayment)
		v1.Get("/payments/:id", middlewares.ApiRequireAdmin(us, cfg), ph.GetPaymentByID)
		v1.Post("/payments", middlewares.ApiRequireUser(us, cfg), ph.NewPayment)
		v1.Delete("/payments/:id", middlewares.ApiRequireAdmin(us, cfg), ph.DeletePayment)

		// check-in
		v1.Get("/my-check-ins", middlewares.ApiRequireUser(us, cfg), cih.GetMyCheckIn)
		v1.Get("/my-check-ins/:id", middlewares.ApiRequireUser(us, cfg), cih.GetMyCheckInByID)
		v1.Post("/my-check-ins", middlewares.ApiRequireUser(us, cfg), cih.NewCheckIn)
		v1.Post("/check-ins", middlewares.ApiRequireUser(us, cfg), cih.NewCheckIn)
		v1.Get("/check-ins", middlewares.ApiRequireAdmin(us, cfg), cih.GetAllCheckIn)
		v1.Get("/check-ins/:id", middlewares.ApiRequireAdmin(us, cfg), cih.GetCheckInByID)
		v1.Delete("/check-ins/:id", middlewares.ApiRequireAdmin(us, cfg), cih.DeleteCheckIn)

		// check-out
		v1.Post("/check-outs", middlewares.ApiRequireLogin(us, cfg), coh.NewCheckOut)
		v1.Get("/my-check-outs", middlewares.ApiRequireUser(us, cfg), coh.GetMyCheckOut)
		v1.Get("/my-check-outs/:id", middlewares.ApiRequireUser(us, cfg), coh.GetMyCheckOutByID)
		v1.Get("/check-outs", middlewares.ApiRequireAdmin(us, cfg), coh.GetAllCheckOut)
		v1.Get("/check-outs/:id", middlewares.ApiRequireAdmin(us, cfg), coh.GetCheckOutByID)
		v1.Delete("/check-outs/:id", middlewares.ApiRequireAdmin(us, cfg), coh.DeleteCheckOut)

		// midtrans
		v1.Post("/midtrans/notify", ph.MidtransNotification)
	}
}
```

#### `backend/core/routes/view.go`

```go
package routes

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/middlewares"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
)

var (
	Layout       = "layouts/main"
	Auth         = "pages/auth"
	Home         = "pages/home"
	Rooms        = "pages/rooms"
	Reservations = "pages/reservations"
	Account      = "pages/account"
	Admin        = "pages/admin"
)

func RegisterViewRoutes(
	r fiber.Router,
	cfg *configs.Config,
	userService *services.UserService,
	userHandler *handlers.UserHandler,
) {
	fe := r.Group("/", middlewares.SetUserData(userService, cfg))
	{
		fe.Get("/api-playground", func(c *fiber.Ctx) error {
			return c.Render("playground/api", handlers.RenderData(c, "Api | Playground"))
		})

		// Public
		fe.Get("/", func(c *fiber.Ctx) error {
			return c.Render(
				Home+"/index",
				handlers.RenderData(c, "CheckInly | Hotel Butik di Jakarta Pusat"),
				Layout,
			)
		})

		fe.Get("/rooms", func(c *fiber.Ctx) error {
			return c.Render(
				Rooms+"/index",
				handlers.RenderData(c, "Daftar Kamar | CheckInly"),
				Layout,
			)
		})

		fe.Get("/rooms/reserved",
			middlewares.RequireLogin(userService, cfg, userHandler),
			func(c *fiber.Ctx) error {
				return c.Redirect("/my-reservation", fiber.StatusSeeOther)
			},
		)

		fe.Get("/rooms/:id", func(c *fiber.Ctx) error {
			data := handlers.RenderData(c, "Detail Kamar | CheckInly")
			data["RoomID"] = c.Params("id")
			return c.Render(Rooms+"/detail", data, Layout)
		})

		fe.Get("/login",
			middlewares.RedirectIfAuthed(userHandler, userService, cfg),
			func(c *fiber.Ctx) error {
				return c.Render(
					Auth+"/login",
					handlers.RenderData(c, "Masuk | CheckInly"),
					Layout,
				)
			},
		)

		fe.Get("/register",
			middlewares.RedirectIfAuthed(userHandler, userService, cfg),
			func(c *fiber.Ctx) error {
				return c.Render(
					Auth+"/register",
					handlers.RenderData(c, "Buat Akun | CheckInly"),
					Layout,
				)
			},
		)

		// Protected (Require Login)
		fe.Get("/rooms/:id/check-in",
			middlewares.RequireLogin(userService, cfg, userHandler),
			func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Form Pemesanan | CheckInly")
				data["RoomID"] = c.Params("id")
				return c.Render(Rooms+"/check-in", data, Layout)
			},
		)

		fe.Get("/my-reservation",
			middlewares.RequireLogin(userService, cfg, userHandler),
			func(c *fiber.Ctx) error {
				return c.Render(
					Reservations+"/index",
					handlers.RenderData(c, "Reservasi Saya | CheckInly"),
					Layout,
				)
			},
		)

		fe.Get("/my-check-ins/:id",
			middlewares.RequireLogin(userService, cfg, userHandler),
			func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Detail Reservasi | CheckInly")
				data["CheckInID"] = c.Params("id")
				return c.Render(Reservations+"/check-in-detail", data, Layout)
			},
		)

		fe.Get("/my-check-outs/:id",
			middlewares.RequireLogin(userService, cfg, userHandler),
			func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Detail Check-Out | CheckInly")
				data["CheckOutID"] = c.Params("id")
				return c.Render(Reservations+"/check-out-detail", data, Layout)
			},
		)

		fe.Get("/my-account",
			middlewares.RequireLogin(userService, cfg, userHandler),
			func(c *fiber.Ctx) error {
				return c.Render(
					Account+"/index",
					handlers.RenderData(c, "Akun Saya | CheckInly"),
					Layout,
				)
			},
		)

		// Admin only
		admin := fe.Group("/admin", middlewares.AdminOnly(userService, cfg, userHandler))
		{
			admin.Get("/", func(c *fiber.Ctx) error {
				return c.Render(
					Admin+"/index",
					handlers.RenderData(c, "Dashboard Admin | CheckInly"),
					Layout,
				)
			})
			admin.Get("/room/new", func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Tambah Kamar | Admin CheckInly")
				data["FormMode"] = "create"
				return c.Render(Admin+"/room-form", data, Layout)
			})
			admin.Get("/room/:id/edit", func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Edit Kamar | Admin CheckInly")
				data["FormMode"] = "edit"
				data["EntityID"] = c.Params("id")
				return c.Render(Admin+"/room-form", data, Layout)
			})
			admin.Get("/category/new", func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Tambah Kategori | Admin CheckInly")
				data["FormMode"] = "create"
				return c.Render(Admin+"/category-form", data, Layout)
			})
			admin.Get("/category/:id/edit", func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Edit Kategori | Admin CheckInly")
				data["FormMode"] = "edit"
				data["EntityID"] = c.Params("id")
				return c.Render(Admin+"/category-form", data, Layout)
			})
			admin.Get("/user/new", func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Tambah Pengguna | Admin CheckInly")
				data["FormMode"] = "create"
				return c.Render(Admin+"/user-form", data, Layout)
			})
			admin.Get("/user/:id/edit", func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Edit Pengguna | Admin CheckInly")
				data["FormMode"] = "edit"
				data["EntityID"] = c.Params("id")
				return c.Render(Admin+"/user-form", data, Layout)
			})
		}
	}
}
```

#### `main.go` (Sesuaikan pemanggilan `NewRoomService` dan `NewCheckInService`)

Perbarui inisialisasi `rs` dan `cis` di `main.go`:

```go
	// categories
	cr := repositories.NewCategoryRepo(db)
	cs := services.NewCategoryService(cr)
	ch := handlers.NewCategoryHandler(cs, "categories")

	// rooms
	rr := repositories.NewRoomRepo(db)
	rs := services.NewRoomService(rr, cr)
	rh := handlers.NewRoomHandler(rs, "rooms")

	// payments
	pr := repositories.NewPaymentRepo(db)
	pm := integrations.NewPaymentMidtrans(pr)
	ms := integrations.NewMidtransService(cfg, pm)
	ps := services.NewPaymentService(pr, ms)
	ph := handlers.NewPaymentHandler(ps, "payments", ms)

	// check-in
	cir := repositories.NewCheckInRepo(db)
	cis := services.NewCheckInService(cir, rr, pr)
	cih := handlers.NewCheckInHandler(cis, "check-in")
```

---

## Bagian 2: Shared Frontend (Globals, Navbar, Footer & Home CTA)

### 1. `frontend/static/js/globals.js`

Melengkapi interceptor auto-refresh, pemetaan pesan error termasuk `429 Too Many Requests` (rate limiter), dan formatter global (`formatIDR`, `formatUSD`, `formatDateID`, badge status).

```js
(() => {
  const ds = document.body?.dataset || {};
  window.currentUser = Object.freeze({
    isAuthed: ds.isAuthed === "true",
    id: ds.userId || "",
    username: ds.username || "",
    email: ds.email || "",
    phone: ds.phoneNum || "",
    role: ds.role || "",
  });

  if (!window.axios) {
    console.error("Axios belum berhasil dimuat");
    return;
  }

  const csrfToken = document
    .querySelector('meta[name="csrf-token"]')
    ?.getAttribute("content")
    ?.trim();

  const headers = { Accept: "application/json" };
  if (csrfToken) headers["X-CSRF-Token"] = csrfToken;

  window.api = window.axios.create({
    baseURL: "/api/v1",
    timeout: 15000,
    withCredentials: true,
    headers,
  });

  const refreshApi = window.axios.create({
    baseURL: "/api/v1",
    timeout: 10000,
    withCredentials: true,
    headers,
  });

  const AUTH_SKIP = /\/auth\/(login|register|refresh)(\?|$)/i;
  let refreshingPromise = null;

  window.api.interceptors.response.use(
    (response) => response,
    async (error) => {
      const config = error.config;
      if (
        !config ||
        config._retry ||
        !error.response ||
        error.response.status !== 401 ||
        AUTH_SKIP.test(config.url || "")
      ) {
        return Promise.reject(error);
      }

      config._retry = true;
      try {
        if (!refreshingPromise) {
          refreshingPromise = refreshApi.post("/auth/refresh").finally(() => {
            refreshingPromise = null;
          });
        }
        await refreshingPromise;
        return window.api(config);
      } catch (refreshError) {
        if (
          window.location.pathname !== "/login" &&
          window.currentUser.isAuthed
        ) {
          window.location.assign("/login");
        }
        return Promise.reject(error);
      }
    },
  );

  const FIELD_LABELS = {
    Identity: "Username/email",
    Username: "Username",
    Email: "Email",
    NoTelp: "Nomor telepon",
    Password: "Kata sandi",
    ConfirmPassword: "Konfirmasi kata sandi",
    Name: "Nama",
    Description: "Deskripsi",
    RoomNumber: "Nomor kamar",
    RoomStatus: "Status kamar",
    PricePerDay: "Harga per malam",
    CategoryID: "Kategori kamar",
    GrossAmount: "Total pembayaran",
    ReservationDuration: "Durasi menginap",
    RoomID: "Kamar",
    RoomsID: "Kamar",
    PaymentID: "Pembayaran",
    ThumbnailUrl: "URL foto",
  };

  function translateValidationPart(part) {
    const trimmed = part.trim();
    let m;
    if ((m = trimmed.match(/^(\w+) is required$/))) {
      return `${FIELD_LABELS[m[1]] || m[1]} wajib diisi.`;
    }
    if ((m = trimmed.match(/^(\w+) must be at least (\d+) characters$/))) {
      return `${FIELD_LABELS[m[1]] || m[1]} minimal ${m[2]} karakter.`;
    }
    if ((m = trimmed.match(/^(\w+) must be at most (\d+) characters$/))) {
      return `${FIELD_LABELS[m[1]] || m[1]} maksimal ${m[2]} karakter.`;
    }
    if ((m = trimmed.match(/^(\w+) must be greater than (\d+)$/))) {
      return `${FIELD_LABELS[m[1]] || m[1]} harus lebih dari ${m[2]}.`;
    }
    if ((m = trimmed.match(/^(\w+) must be a valid email$/))) {
      return `${FIELD_LABELS[m[1]] || m[1]} harus berupa email yang valid.`;
    }
    if ((m = trimmed.match(/^(\w+) must be a valid url$/))) {
      return `${FIELD_LABELS[m[1]] || m[1]} harus berupa URL yang valid.`;
    }
    if ((m = trimmed.match(/^(\w+) is invalid$/))) {
      return `${FIELD_LABELS[m[1]] || m[1]} tidak valid.`;
    }
    return trimmed;
  }

  window.getApiErrorMessage = (
    error,
    fallback = "Terjadi kesalahan. Silakan coba lagi.",
  ) => {
    if (!error) return fallback;
    if (error.code === "ECONNABORTED") {
      return "Server terlalu lama merespons. Coba lagi.";
    }
    if (!error.response) {
      return "Tidak dapat terhubung ke server. Periksa koneksi Anda lalu coba lagi.";
    }

    const status = error.response.status;
    const rawMsg = String(error.response.data?.message || "").trim();

    if (status === 429 || /too many/i.test(rawMsg)) {
      return "Terlalu banyak percobaan. Tunggu sebentar lalu coba kembali.";
    }
    if (rawMsg === "wrong identity or password") {
      return "Username/email atau kata sandi salah.";
    }
    if (
      rawMsg === "require login" ||
      rawMsg === "token specified is not valid"
    ) {
      return "Sesi Anda telah berakhir. Silakan masuk kembali.";
    }
    if (rawMsg === "require admin access") {
      return "Halaman ini khusus administrator.";
    }
    if (rawMsg === "require user access") {
      return "Fitur ini khusus akun tamu.";
    }
    if (rawMsg === "password and confirm password mismatch") {
      return "Konfirmasi kata sandi tidak sama.";
    }
    if (rawMsg.startsWith("duplicate value:")) {
      if (rawMsg.includes("room_number")) return "Nomor kamar sudah terdaftar.";
      if (rawMsg.includes("name")) return "Nama tersebut sudah terdaftar.";
      if (rawMsg.includes("payment_id"))
        return "Pembayaran ini sudah digunakan untuk check-in.";
      return "Username atau email sudah terdaftar.";
    }
    if (rawMsg.includes("still in use")) {
      if (rawMsg.includes("admin"))
        return "Akun administrator tidak dapat dihapus.";
      return "Data masih digunakan oleh entitas lain sehingga tidak dapat dihapus.";
    }
    if (rawMsg === "room is not available for reservation") {
      return "Maaf, kamar ini sedang tidak tersedia untuk dipesan.";
    }
    if (rawMsg === "data not found") {
      return "Data tidak ditemukan.";
    }
    if (rawMsg === "internal server error happened") {
      return "Terjadi kendala di server. Coba beberapa saat lagi.";
    }
    if (rawMsg === "Invalid body request") {
      return "Format data yang dikirim tidak valid.";
    }
    if (rawMsg) {
      return rawMsg.split(",").map(translateValidationPart).join(" ");
    }
    return fallback;
  };

  window.showToast = (message, type = "info") => {
    const existing = document.querySelector(".toast");
    if (existing) existing.remove();

    const toast = document.createElement("div");
    toast.className = `toast ${type === "error" ? "toast--error" : ""}`;
    toast.setAttribute("role", type === "error" ? "alert" : "status");
    toast.textContent = message;
    document.body.appendChild(toast);

    setTimeout(() => {
      toast.remove();
    }, 4000);
  };

  window.formatIDR = (amount) =>
    new Intl.NumberFormat("id-ID", {
      style: "currency",
      currency: "IDR",
      maximumFractionDigits: 0,
    }).format(Number(amount || 0));

  window.formatUSD = (amountIDR, usdRate) => {
    const usd = Number(amountIDR || 0) * Number(usdRate || 0);
    return new Intl.NumberFormat("en-US", {
      style: "currency",
      currency: "USD",
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    }).format(usd);
  };

  window.formatDateID = (isoString) => {
    if (!isoString) return "—";
    const date = new Date(isoString);
    if (Number.isNaN(date.getTime())) return "—";
    return new Intl.DateTimeFormat("id-ID", {
      day: "numeric",
      month: "short",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    }).format(date);
  };

  window.ROOM_STATUS_MAP = {
    available: { label: "Tersedia", cls: "badge--available" },
    occupied: { label: "Terisi", cls: "badge--occupied" },
    maintenance: { label: "Perawatan", cls: "badge--maintenance" },
  };

  window.PAYMENT_STATUS_MAP = {
    success: { label: "Lunas", cls: "badge--available" },
    settlement: { label: "Lunas", cls: "badge--available" },
    pending: { label: "Menunggu Pembayaran", cls: "badge--occupied" },
    challenge: { label: "Verifikasi", cls: "badge--occupied" },
    deny: { label: "Ditolak", cls: "badge--maintenance" },
    failure: { label: "Gagal / Kedaluwarsa", cls: "badge--maintenance" },
  };
})();
```

### 2. `frontend/view/layouts/navbar.html`

Menambahkan link `Kamar` (`/rooms`), `Reservasi Saya` (`/my-reservation`) untuk user, dan `Akun` (`/my-account`) untuk pengguna yang login.

```html
<header class="site-header" data-site-header>
  <div class="site-header__inner shell">
    <a class="brand" href="/" aria-label="CheckInly, kembali ke beranda">
      <span class="brand__mark" aria-hidden="true">
        <svg viewBox="0 0 24 24" fill="none">
          <path
            d="M4 20V9.5L12 4l8 5.5V20"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linejoin="round"
          />
          <path
            d="M9 20v-6h6v6"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linejoin="round"
          />
        </svg>
      </span>
      <span class="brand__name">Check<span>Inly</span></span>
    </a>

    <nav
      class="site-nav"
      id="site-nav"
      data-site-nav
      aria-label="Navigasi utama"
    >
      <a class="site-nav__link" href="/#beranda" data-nav-section="beranda"
        >Beranda</a
      >
      <a class="site-nav__link" href="/#tentang" data-nav-section="tentang"
        >Tentang</a
      >
      <a class="site-nav__link" href="/rooms" data-nav-path="/rooms">Kamar</a>
      <a class="site-nav__link" href="/#kontak" data-nav-section="kontak"
        >Kontak</a
      >
      {{ if eq .UserRole "user" }}
      <a
        class="site-nav__link"
        href="/my-reservation"
        data-nav-path="/my-reservation"
        >Reservasi Saya</a
      >
      {{ end }} {{ if eq .UserRole "admin" }}
      <a class="site-nav__link" href="/admin" data-nav-path="/admin"
        >Dashboard</a
      >
      {{ end }} {{ if not .IsAuthed }}
      <div class="site-nav__guest">
        <a class="button button--secondary" href="/register">Daftar</a>
        <a class="button button--primary" href="/login">Masuk</a>
      </div>
      {{ end }}
    </nav>

    <div class="site-header__actions">
      {{ if .IsAuthed }}
      <a
        class="account-chip"
        href="/my-account"
        aria-label="Kelola akun: {{ .Username }}"
        title="Pengaturan Akun"
      >
        <span class="account-chip__avatar" aria-hidden="true">
          <svg viewBox="0 0 24 24" fill="none">
            <circle
              cx="12"
              cy="8"
              r="4"
              stroke="currentColor"
              stroke-width="1.8"
            />
            <path
              d="M5 21v-1a7 7 0 0 1 14 0v1"
              stroke="currentColor"
              stroke-width="1.8"
              stroke-linecap="round"
            />
          </svg>
        </span>
        <span class="account-chip__text">
          <strong>{{ .Username }}</strong>
          <small>
            {{ if eq .UserRole "admin" }}Administrator{{ else if eq .UserRole
            "user" }}Tamu{{ else if eq .UserRole "cashier" }}Kasir{{ else }}{{
            .UserRole }}{{ end }}
          </small>
        </span>
      </a>
      <button
        class="icon-button"
        type="button"
        data-logout
        aria-label="Keluar dari akun"
        title="Keluar"
      >
        <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
          <path
            d="M15 4h3a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-3"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
          />
          <path
            d="M10 16l-4-4 4-4M6 12h10"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
          />
        </svg>
      </button>
      {{ else }}
      <div class="site-header__guest">
        <a class="button button--ghost" href="/register">Daftar</a>
        <a class="button button--primary" href="/login">Masuk</a>
      </div>
      {{ end }}

      <button
        class="icon-button nav-toggle"
        type="button"
        data-nav-toggle
        aria-controls="site-nav"
        aria-expanded="false"
        aria-label="Buka menu navigasi"
      >
        <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
          <path
            d="M4 7h16M4 12h16M4 17h16"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
          />
        </svg>
      </button>
    </div>
  </div>
</header>
```

### 3. Update CTA `href` di `frontend/view/pages/home/index.html`

Sesuai catatan pada `review-01.md` §18, ubah CTA `"Lihat daftar kamar"` di Hero, Tentang, dan CTA Penutup menjadi `href="/rooms"`.

---

## Bagian 3: Frontend Halaman Rooms & Check-In (`01_FE_ROOMS.md`)

### 1. CSS `frontend/static/css/pages/rooms/rooms.css`

```css
/* =========================================================
   /rooms, /rooms/:id, /rooms/:id/check-in
   ========================================================= */

.rooms-hero {
  position: relative;
  display: flex;
  min-height: 50svh;
  align-items: flex-end;
  overflow: hidden;
  color: #fff;
  background: #2b1d20;
  isolation: isolate;
}
.rooms-hero__photo {
  position: absolute;
  inset: 0;
  z-index: -2;
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.rooms-hero__scrim {
  position: absolute;
  inset: 0;
  z-index: -1;
  background: linear-gradient(
    0deg,
    rgba(26, 14, 17, 0.88) 0%,
    rgba(26, 14, 17, 0.45) 55%,
    rgba(26, 14, 17, 0.22) 100%
  );
}
.rooms-hero__content {
  padding-block: 72px 48px;
}
.rooms-hero__lead {
  max-width: 580px;
  margin-top: 12px;
  color: #efe6e7;
}

/* Toolbar: Filter + Kurs Dropdown */
.rooms-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 32px;
}
.rooms-currency {
  display: flex;
  align-items: center;
  gap: 12px;
}
.rooms-currency label {
  color: var(--muted);
  font-size: 14px;
  font-weight: 600;
  white-space: nowrap;
}
.rooms-currency .input {
  width: auto;
  min-width: 170px;
  min-height: 42px;
  padding: 8px 14px;
}
.rooms-currency__rate {
  color: var(--muted);
  font-size: 12px;
}

/* Grid 3x2 */
.rooms__grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 24px;
}
.room-card {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: #fff;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  transition:
    transform 0.25s,
    box-shadow 0.25s;
}
.room-card:not(.room-card--skeleton):hover {
  transform: translateY(-4px);
  box-shadow: var(--shadow);
}
.room-card__media {
  position: relative;
  aspect-ratio: 4 / 3;
  overflow: hidden;
  background: #efe9e8;
}
.room-card__media img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.room-card__media .badge {
  position: absolute;
  top: 12px;
  left: 12px;
  box-shadow: var(--shadow-sm);
}
.room-card__body {
  display: flex;
  flex: 1;
  flex-direction: column;
  padding: 24px;
}
.room-card__category {
  color: var(--accent-text);
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 0.1em;
  text-transform: uppercase;
}
.room-card__title {
  margin-top: 8px;
  font-size: 22px;
  font-weight: 800;
  letter-spacing: -0.02em;
}
.room-card__desc {
  display: -webkit-box;
  flex: 1;
  margin-top: 8px;
  overflow: hidden;
  color: var(--muted);
  font-size: 14px;
  line-height: 1.65;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  text-overflow: ellipsis;
}
.room-card__foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid var(--line);
}
.room-card__price {
  color: var(--muted);
  font-size: 13px;
}
.room-card__price strong {
  display: block;
  color: var(--ink);
  font-size: 18px;
}

/* Pagination */
.pagination {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-top: 40px;
  padding-top: 24px;
  border-top: 1px solid var(--line);
}
.pagination__info {
  color: var(--muted);
  font-size: 14px;
}
.pagination__controls {
  display: flex;
  gap: 8px;
}
.pagination__controls .button {
  min-height: 40px;
  padding-inline: 16px;
}

/* Chips */
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.chip {
  display: inline-flex;
  min-height: 40px;
  align-items: center;
  gap: 8px;
  padding: 0 16px;
  color: #4d4446;
  background: #fff;
  border: 1px solid var(--line);
  border-radius: 999px;
  font-size: 14px;
  font-weight: 600;
}
.chip[aria-pressed="true"] {
  color: #fff;
  background: var(--ink);
  border-color: var(--ink);
}

/* States */
.rooms__state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 56px 24px;
  text-align: center;
  background: var(--soft);
  border: 1px dashed #ddd2d3;
  border-radius: var(--radius);
}
.rooms__state-title {
  font-size: 18px;
  font-weight: 700;
}
.rooms__state-text {
  max-width: 460px;
  color: var(--muted);
}

/* Detail & Check-In Pages */
.breadcrumb {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 24px;
  color: var(--muted);
  font-size: 14px;
  font-weight: 600;
}
.breadcrumb:hover {
  color: var(--brand);
}
.detail-grid {
  display: grid;
  grid-template-columns: 1.1fr 0.9fr;
  gap: 48px;
  align-items: start;
}
.detail-media {
  overflow: hidden;
  border-radius: var(--radius-lg);
  border: 1px solid var(--line);
  aspect-ratio: 4 / 3;
  background: var(--soft);
}
.detail-media img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.detail-card {
  padding: 32px;
  background: #fff;
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-sm);
}
.detail-price {
  margin-block: 24px;
  padding: 20px;
  background: var(--soft);
  border-radius: var(--radius);
}
.detail-price span {
  display: block;
  color: var(--muted);
  font-size: 13px;
}
.detail-price strong {
  color: var(--brand);
  font-size: 28px;
  font-weight: 800;
}
.detail-meta {
  display: grid;
  gap: 12px;
  margin-bottom: 28px;
  padding-block: 20px;
  border-top: 1px solid var(--line);
  border-bottom: 1px solid var(--line);
}
.detail-meta div {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  font-size: 14px;
}
.detail-meta dt {
  color: var(--muted);
}
.detail-meta dd {
  margin: 0;
  font-weight: 700;
  text-align: right;
}

.checkin-grid {
  display: grid;
  grid-template-columns: 1.1fr 0.9fr;
  gap: 48px;
  align-items: start;
}
.checkin-form {
  display: grid;
  gap: 20px;
}
.summary-box {
  padding: 28px;
  background: var(--soft);
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
}
.summary-box__img {
  width: 100%;
  aspect-ratio: 16 / 9;
  object-fit: cover;
  border-radius: var(--radius);
  margin-bottom: 20px;
}
.summary-list {
  display: grid;
  gap: 12px;
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid var(--line);
}
.summary-list div {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  font-size: 14px;
}
.summary-total {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid #d9d0d1;
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-weight: 800;
  font-size: 18px;
}
.payment-fallback {
  margin-top: 20px;
  padding: 20px;
  background: #ecfdf3;
  border: 1px solid #abefc6;
  border-radius: var(--radius);
  display: grid;
  gap: 12px;
}

@media (max-width: 1024px) {
  .rooms__grid {
    grid-template-columns: repeat(2, 1fr);
  }
  .detail-grid,
  .checkin-grid {
    grid-template-columns: 1fr;
  }
}
@media (max-width: 640px) {
  .rooms__grid {
    grid-template-columns: 1fr;
  }
  .rooms-toolbar {
    align-items: stretch;
  }
  .rooms-currency {
    width: 100%;
    justify-content: space-between;
  }
}
```

### 2. Views: `frontend/view/pages/rooms/index.html`, `detail.html`, `check-in.html`

#### `frontend/view/pages/rooms/index.html`

```html
<link rel="stylesheet" href="/static/css/pages/rooms/rooms.css" />
<script defer src="/static/js/pages/rooms/rooms.js"></script>

<div data-navbar></div>

<main id="konten">
  <section class="rooms-hero" aria-labelledby="rooms-hero-title">
    <img
      class="rooms-hero__photo"
      src="/images/lobby-1920.jpg"
      srcset="/images/lobby-900.jpg 900w, /images/lobby-1920.jpg 1920w"
      alt="Interior lobi hotel CheckInly"
    />
    <div class="rooms-hero__scrim" aria-hidden="true"></div>
    <div class="rooms-hero__content shell">
      <p class="eyebrow eyebrow--light">Pilihan Akomodasi</p>
      <h1 class="heading" id="rooms-hero-title">Daftar Kamar CheckInly</h1>
      <p class="rooms-hero__lead">
        Pilih kamar yang sesuai dengan kebutuhan perjalanan Anda. Harga dapat
        ditampilkan dalam Rupiah atau Dolar AS.
      </p>
    </div>
  </section>

  <section class="section">
    <div class="shell">
      <div class="rooms-toolbar">
        <div
          class="chips"
          data-category-filter
          role="group"
          aria-label="Filter kategori kamar"
        >
          <button
            class="chip"
            type="button"
            data-category=""
            aria-pressed="true"
          >
            Semua
          </button>
        </div>

        <div class="rooms-currency">
          <label for="currency-select">Mata Uang:</label>
          <div>
            <select id="currency-select" class="input" data-currency-select>
              <option value="IDR" selected>IDR (Rupiah)</option>
              <option value="USD">USD (Dolar AS)</option>
            </select>
            <p class="rooms-currency__rate" data-rate-info hidden></p>
          </div>
        </div>
      </div>

      <div
        class="rooms__grid"
        data-room-grid
        aria-live="polite"
        aria-busy="true"
      ></div>

      <div class="rooms__state" data-room-state hidden>
        <p class="rooms__state-title" data-room-state-title></p>
        <p class="rooms__state-text" data-room-state-text></p>
        <button
          class="button button--secondary"
          type="button"
          data-room-retry
          hidden
        >
          Coba Lagi
        </button>
      </div>

      <div class="pagination" data-pagination hidden>
        <p class="pagination__info" data-pagination-info></p>
        <div class="pagination__controls">
          <button class="button button--secondary" type="button" data-prev-page>
            Sebelumnya
          </button>
          <button class="button button--secondary" type="button" data-next-page>
            Berikutnya
          </button>
        </div>
      </div>
    </div>
  </section>
</main>

<div data-footer></div>

<template id="tpl-room-card">
  <article class="room-card">
    <div class="room-card__media">
      <img data-room-img alt="" loading="lazy" />
      <span class="badge" data-room-status></span>
    </div>
    <div class="room-card__body">
      <p class="room-card__category" data-room-category></p>
      <h2 class="room-card__title" data-room-title></h2>
      <p class="room-card__desc" data-room-desc></p>
      <div class="room-card__foot">
        <p class="room-card__price">
          <strong data-room-price></strong>
          <span>/ malam</span>
        </p>
        <a class="button button--primary" data-room-detail>Detail</a>
      </div>
    </div>
  </article>
</template>
```

#### `frontend/view/pages/rooms/detail.html`

```html
<link rel="stylesheet" href="/static/css/pages/rooms/rooms.css" />
<script defer src="/static/js/pages/rooms/detail.js"></script>

<div data-navbar></div>

<main id="konten" class="section" data-room-id="{{ .RoomID }}">
  <div class="shell">
    <a class="breadcrumb" href="/rooms">← Kembali ke Daftar Kamar</a>

    <div class="alert alert--error" data-detail-alert role="alert" hidden>
      <p data-detail-alert-text></p>
    </div>

    <div class="detail-grid" data-detail-container hidden>
      <div class="detail-media">
        <img data-room-img src="/images/lobby-900.jpg" alt="Foto kamar" />
      </div>

      <div class="detail-card">
        <span class="badge" data-room-status></span>
        <p class="eyebrow" style="margin-top: 16px" data-room-category></p>
        <h1 class="heading" data-room-title></h1>
        <p class="body-copy" style="margin-top: 16px" data-room-desc></p>

        <div class="detail-price">
          <span>Harga per malam</span>
          <strong data-room-price></strong>
        </div>

        <dl class="detail-meta">
          <div>
            <dt>Nomor Kamar</dt>
            <dd data-room-number></dd>
          </div>
          <div>
            <dt>Kelas Kamar</dt>
            <dd data-room-cat-name></dd>
          </div>
          <div>
            <dt>Status Ketersediaan</dt>
            <dd data-room-status-text></dd>
          </div>
        </dl>

        <div data-detail-actions>
          <a
            class="button button--primary button--block"
            data-book-cta
            href="/rooms/{{ .RoomID }}/check-in"
          >
            Pesan Sekarang
          </a>
        </div>
      </div>
    </div>
  </div>
</main>

<div data-footer></div>
```

#### `frontend/view/pages/rooms/check-in.html`

```html
<link rel="stylesheet" href="/static/css/pages/rooms/rooms.css" />
{{ if .MidtransSnapURL }}
<script
  src="{{ .MidtransSnapURL }}"
  data-client-key="{{ .MidtransClientKey }}"
></script>
{{ end }}
<script defer src="/static/js/pages/rooms/check-in.js"></script>

<div data-navbar></div>

<main id="konten" class="section" data-room-id="{{ .RoomID }}">
  <div class="shell">
    <a class="breadcrumb" href="/rooms/{{ .RoomID }}"
      >← Kembali ke Detail Kamar</a
    >

    <header style="margin-bottom: 32px">
      <p class="eyebrow">Reservasi &amp; Pembayaran</p>
      <h1 class="heading">Formulir Check-In</h1>
      <p class="lead">
        Lengkapi detail tamu dan durasi menginap untuk melanjutkan pembayaran
        via Midtrans.
      </p>
    </header>

    <div class="alert alert--error" data-checkin-alert role="alert" hidden>
      <p data-checkin-alert-text></p>
    </div>

    <div class="checkin-grid" data-checkin-container hidden>
      <div class="detail-card">
        <form class="checkin-form" data-checkin-form novalidate>
          <div class="field">
            <label class="field__label" for="guest-name">Nama Tamu</label>
            <input
              class="input"
              id="guest-name"
              name="name"
              type="text"
              required
              maxlength="255"
              value="{{ .Username }}"
              placeholder="Nama lengkap tamu sesuai KTP"
            />
          </div>

          <div class="field">
            <label class="field__label" for="duration"
              >Durasi Menginap (Malam)</label
            >
            <input
              class="input"
              id="duration"
              name="reservation_duration"
              type="number"
              min="1"
              max="30"
              value="1"
              required
            />
          </div>

          <div class="field">
            <label class="field__label" for="note"
              >Catatan Tambahan (Opsional)</label
            >
            <textarea
              class="input"
              id="note"
              name="note"
              rows="3"
              placeholder="Misalnya: kamar bebas asap rokok, check-in malam, dll."
            ></textarea>
          </div>

          <button
            class="button button--primary button--block"
            type="submit"
            data-submit-btn
          >
            <span class="spinner" aria-hidden="true"></span>
            <span>Lanjutkan ke Pembayaran</span>
          </button>
        </form>

        <div class="payment-fallback" data-payment-box hidden>
          <strong>Reservasi berhasil dicatat!</strong>
          <p class="body-copy" style="font-size: 14px">
            Selesaikan pembayaran Anda melalui pop-up Midtrans. Jika jendela
            pembayaran tidak muncul, gunakan tautan cadangan di bawah ini:
          </p>
          <div style="display: flex; flex-wrap: wrap; gap: 12px">
            <button class="button button--primary" type="button" data-open-snap>
              Buka Pop-Up Midtrans
            </button>
            <a
              class="button button--secondary"
              data-redirect-link
              target="_blank"
              rel="noopener"
            >
              Buka Link Pembayaran
            </a>
            <a class="button button--ghost" href="/my-reservation">
              Lihat Reservasi Saya
            </a>
          </div>
        </div>
      </div>

      <aside class="summary-box">
        <img
          class="summary-box__img"
          data-summary-img
          src="/images/lobby-900.jpg"
          alt=""
        />
        <p class="room-card__category" data-summary-category></p>
        <h2 class="room-card__title" data-summary-title></h2>
        <div class="summary-list">
          <div>
            <span>Pemesan</span>
            <strong>{{ .Username }} ({{ .UserEmail }})</strong>
          </div>
          <div>
            <span>Harga per malam</span>
            <strong data-summary-price></strong>
          </div>
          <div>
            <span>Durasi</span>
            <strong data-summary-duration>1 malam</strong>
          </div>
        </div>
        <div class="summary-total">
          <span>Total Pembayaran</span>
          <span data-summary-total></span>
        </div>
      </aside>
    </div>
  </div>
</main>

<div data-footer></div>
```

### 3. JS `frontend/static/js/pages/rooms/rooms.js`, `detail.js`, `check-in.js`

#### `frontend/static/js/pages/rooms/rooms.js`

```js
(() => {
  const grid = document.querySelector("[data-room-grid]");
  const filterWrap = document.querySelector("[data-category-filter]");
  const currencySelect = document.querySelector("[data-currency-select]");
  const rateInfo = document.querySelector("[data-rate-info]");
  const stateBox = document.querySelector("[data-room-state]");
  const stateTitle = document.querySelector("[data-room-state-title]");
  const stateText = document.querySelector("[data-room-state-text]");
  const retryBtn = document.querySelector("[data-room-retry]");
  const paginationBox = document.querySelector("[data-pagination]");
  const pageInfo = document.querySelector("[data-pagination-info]");
  const prevBtn = document.querySelector("[data-prev-page]");
  const nextBtn = document.querySelector("[data-next-page]");
  const tpl = document.getElementById("tpl-room-card");

  const state = {
    page: 1,
    limit: 6,
    category: "",
    currency: "IDR",
    usdRate: null,
    rooms: [],
    meta: null,
  };

  function setState(title, text, showRetry = false) {
    stateBox.hidden = false;
    stateTitle.textContent = title;
    stateText.textContent = text;
    retryBtn.hidden = !showRetry;
  }

  function clearState() {
    stateBox.hidden = true;
  }

  function formatPrice(idr) {
    if (state.currency === "USD" && state.usdRate) {
      return window.formatUSD(idr, state.usdRate);
    }
    return window.formatIDR(idr);
  }

  function renderRooms() {
    grid.innerHTML = "";
    grid.setAttribute("aria-busy", "false");

    if (!state.rooms.length) {
      paginationBox.hidden = true;
      setState(
        "Kamar tidak ditemukan",
        "Belum ada kamar tersedia untuk kategori yang dipilih.",
      );
      return;
    }

    clearState();
    const frag = document.createDocumentFragment();

    state.rooms.forEach((room) => {
      const node = tpl.content.cloneNode(true);
      const img = node.querySelector("[data-room-img]");
      const statusEl = node.querySelector("[data-room-status]");
      const catEl = node.querySelector("[data-room-category]");
      const titleEl = node.querySelector("[data-room-title]");
      const descEl = node.querySelector("[data-room-desc]");
      const priceEl = node.querySelector("[data-room-price]");
      const detailLink = node.querySelector("[data-room-detail]");

      img.src = room.thumbnail_url || "/images/lobby-900.jpg";
      img.alt = `Kamar ${room.room_number}`;
      img.onerror = () => {
        img.src = "/images/lobby-900.jpg";
      };

      const st = window.ROOM_STATUS_MAP[room.room_status] || {
        label: room.room_status,
        cls: "badge--maintenance",
      };
      statusEl.textContent = st.label;
      statusEl.className = `badge ${st.cls}`;

      catEl.textContent = room.category?.name || "Kamar Hotel";
      titleEl.textContent = `Kamar ${room.room_number}`;
      descEl.textContent = room.description || "";
      priceEl.textContent = formatPrice(room.price_per_day);
      detailLink.href = `/rooms/${room.id}`;

      frag.appendChild(node);
    });

    grid.appendChild(frag);
    renderPagination();
  }

  function renderPagination() {
    if (!state.meta || state.meta.total_row <= state.limit) {
      paginationBox.hidden = true;
      return;
    }
    paginationBox.hidden = false;
    pageInfo.textContent = `Halaman ${state.meta.page} dari ${state.meta.total_page} (${state.meta.total_row} kamar)`;
    prevBtn.disabled = state.meta.page <= 1;
    nextBtn.disabled = state.meta.page >= state.meta.total_page;
  }

  async function loadCategories() {
    try {
      const res = await window.api.get("/categories", {
        params: { page: 1, limit: 50 },
      });
      const categories = res.data?.data || [];
      categories.forEach((cat) => {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "chip";
        btn.dataset.category = cat.name;
        btn.setAttribute("aria-pressed", "false");
        btn.textContent = cat.name;
        filterWrap.appendChild(btn);
      });
    } catch {
      // Abaikan jika gagal memuat chip tambahan
    }
  }

  async function loadRooms() {
    clearState();
    grid.setAttribute("aria-busy", "true");
    try {
      const res = await window.api.get("/rooms", {
        params: {
          page: state.page,
          limit: state.limit,
          category: state.category || undefined,
        },
      });
      state.rooms = res.data?.data || [];
      state.meta = res.data?.meta || null;
      renderRooms();
    } catch (err) {
      grid.innerHTML = "";
      grid.setAttribute("aria-busy", "false");
      paginationBox.hidden = true;
      setState(
        "Gagal memuat daftar kamar",
        window.getApiErrorMessage(err),
        true,
      );
    }
  }

  async function ensureUSDRate() {
    if (state.usdRate) return true;
    try {
      const resp = await window.axios.get(
        "https://api.frankfurter.dev/v1/latest?base=IDR&symbols=USD",
        { timeout: 8000 },
      );
      const usd = resp.data?.rates?.USD;
      if (!usd) throw new Error("Rate kosong");
      state.usdRate = usd;
      const idrPerUsd = Math.round(1 / usd).toLocaleString("id-ID");
      rateInfo.textContent = `1 USD ≈ Rp ${idrPerUsd} (Frankfurter)`;
      rateInfo.hidden = false;
      return true;
    } catch {
      window.showToast("Gagal mengambil kurs USD dari Frankfurter.", "error");
      currencySelect.value = "IDR";
      state.currency = "IDR";
      return false;
    }
  }

  filterWrap.addEventListener("click", (e) => {
    const btn = e.target.closest("[data-category]");
    if (!btn) return;
    filterWrap
      .querySelectorAll("[data-category]")
      .forEach((el) => el.setAttribute("aria-pressed", "false"));
    btn.setAttribute("aria-pressed", "true");
    state.category = btn.dataset.category || "";
    state.page = 1;
    loadRooms();
  });

  currencySelect.addEventListener("change", async () => {
    state.currency = currencySelect.value;
    if (state.currency === "USD") {
      const ok = await ensureUSDRate();
      if (!ok) return;
    } else {
      rateInfo.hidden = true;
    }
    renderRooms();
  });

  prevBtn.addEventListener("click", () => {
    if (state.page > 1) {
      state.page -= 1;
      loadRooms();
    }
  });

  nextBtn.addEventListener("click", () => {
    if (state.meta && state.page < state.meta.total_page) {
      state.page += 1;
      loadRooms();
    }
  });

  retryBtn.addEventListener("click", loadRooms);

  loadCategories();
  loadRooms();
})();
```

#### `frontend/static/js/pages/rooms/detail.js`

```js
(() => {
  const main = document.querySelector("[data-room-id]");
  const roomId = main?.dataset.roomId;
  const alertBox = document.querySelector("[data-detail-alert]");
  const alertText = document.querySelector("[data-detail-alert-text]");
  const container = document.querySelector("[data-detail-container]");

  async function init() {
    try {
      const res = await window.api.get(`/rooms/${roomId}`);
      const room = res.data?.data;
      if (!room) throw new Error("Data kamar tidak ditemukan");

      const img = container.querySelector("[data-room-img]");
      img.src = room.thumbnail_url || "/images/lobby-900.jpg";
      img.alt = `Kamar ${room.room_number}`;
      img.onerror = () => {
        img.src = "/images/lobby-900.jpg";
      };

      const st = window.ROOM_STATUS_MAP[room.room_status] || {
        label: room.room_status,
        cls: "badge--maintenance",
      };
      const statusBadge = container.querySelector("[data-room-status]");
      statusBadge.textContent = st.label;
      statusBadge.className = `badge ${st.cls}`;

      container.querySelector("[data-room-category]").textContent =
        room.category?.name || "Kamar Hotel";
      container.querySelector("[data-room-title]").textContent =
        `Kamar ${room.room_number}`;
      container.querySelector("[data-room-desc]").textContent =
        room.description;
      container.querySelector("[data-room-price]").textContent =
        window.formatIDR(room.price_per_day);
      container.querySelector("[data-room-number]").textContent =
        `#${room.room_number}`;
      container.querySelector("[data-room-cat-name]").textContent =
        room.category?.name || "—";
      container.querySelector("[data-room-status-text]").textContent = st.label;

      const cta = container.querySelector("[data-book-cta]");
      if (room.room_status !== "available") {
        cta.setAttribute("aria-disabled", "true");
        cta.removeAttribute("href");
        cta.textContent = "Kamar Tidak Tersedia";
      } else if (!window.currentUser.isAuthed) {
        cta.href = "/login";
        cta.textContent = "Masuk untuk Memesan";
      } else if (window.currentUser.role === "admin") {
        cta.href = `/admin/room/${room.id}/edit`;
        cta.textContent = "Edit Kamar (Admin)";
      }

      container.hidden = false;
    } catch (err) {
      alertBox.hidden = false;
      alertText.textContent = window.getApiErrorMessage(err);
    }
  }

  if (roomId) init();
})();
```

#### `frontend/static/js/pages/rooms/check-in.js`

```js
(() => {
  const main = document.querySelector("[data-room-id]");
  const roomId = main?.dataset.roomId;
  const alertBox = document.querySelector("[data-checkin-alert]");
  const alertText = document.querySelector("[data-checkin-alert-text]");
  const container = document.querySelector("[data-checkin-container]");
  const form = document.querySelector("[data-checkin-form]");
  const durationInput = document.getElementById("duration");
  const submitBtn = document.querySelector("[data-submit-btn]");
  const paymentBox = document.querySelector("[data-payment-box]");
  const openSnapBtn = document.querySelector("[data-open-snap]");
  const redirectLink = document.querySelector("[data-redirect-link]");

  let room = null;
  let currentPayment = null;

  function showAlert(msg) {
    alertBox.hidden = false;
    alertText.textContent = msg;
  }

  function updateSummary() {
    if (!room) return;
    const days = Math.max(1, Number(durationInput.value || 1));
    container.querySelector("[data-summary-duration]").textContent =
      `${days} malam`;
    container.querySelector("[data-summary-total]").textContent =
      window.formatIDR(room.price_per_day * days);
  }

  function openMidtransSnap(payment) {
    if (window.snap && payment?.midtrans_token) {
      window.snap.pay(payment.midtrans_token, {
        onSuccess: () => {
          window.showToast(
            "Pembayaran berhasil! Mengalihkan ke reservasi Anda...",
          );
          window.location.assign("/my-reservation");
        },
        onPending: () => {
          window.showToast("Menunggu pembayaran selesai.");
        },
        onError: () => {
          window.showToast(
            "Pembayaran gagal. Anda dapat mencoba lewat link cadangan.",
            "error",
          );
        },
      });
    } else if (payment?.redirect_url) {
      window.open(payment.redirect_url, "_blank", "noopener");
    }
  }

  async function init() {
    try {
      const res = await window.api.get(`/rooms/${roomId}`);
      room = res.data?.data;
      if (!room) throw new Error("Kamar tidak ditemukan");

      const img = container.querySelector("[data-summary-img]");
      img.src = room.thumbnail_url || "/images/lobby-900.jpg";
      img.onerror = () => {
        img.src = "/images/lobby-900.jpg";
      };
      container.querySelector("[data-summary-category]").textContent =
        room.category?.name || "Kamar Hotel";
      container.querySelector("[data-summary-title]").textContent =
        `Kamar ${room.room_number}`;
      container.querySelector("[data-summary-price]").textContent =
        window.formatIDR(room.price_per_day);

      updateSummary();
      container.hidden = false;

      if (room.room_status !== "available") {
        showAlert("Kamar ini sedang tidak tersedia untuk reservasi.");
        submitBtn.disabled = true;
      }
    } catch (err) {
      showAlert(window.getApiErrorMessage(err));
    }
  }

  durationInput.addEventListener("input", updateSummary);

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    alertBox.hidden = true;

    const name = form.name.value.trim();
    const duration = Number(form.reservation_duration.value);
    const note = form.note.value.trim() || null;

    if (!name || duration < 1) {
      showAlert("Nama tamu dan durasi minimal 1 malam wajib diisi.");
      return;
    }

    submitBtn.disabled = true;
    submitBtn.classList.add("is-loading");

    try {
      // Langkah 1: Buat Payment di backend -> dapat payment.id, midtrans_token & redirect_url
      const payRes = await window.api.post("/payments", {
        gross_amount: room.price_per_day,
        reservation_duration: duration,
      });
      currentPayment = payRes.data?.data;
      if (!currentPayment?.id) {
        throw new Error("Gagal membuat transaksi pembayaran.");
      }

      // Langkah 2: Catat Check-In dengan payment_id
      await window.api.post("/check-ins", {
        name,
        note,
        reservation_duration: duration,
        room_id: room.id,
        payment_id: currentPayment.id,
      });

      form.hidden = true;
      paymentBox.hidden = false;
      if (currentPayment.redirect_url) {
        redirectLink.href = currentPayment.redirect_url;
      } else {
        redirectLink.hidden = true;
      }
      openMidtransSnap(currentPayment);
    } catch (err) {
      showAlert(window.getApiErrorMessage(err));
      submitBtn.disabled = false;
      submitBtn.classList.remove("is-loading");
    }
  });

  openSnapBtn.addEventListener("click", () => {
    if (currentPayment) openMidtransSnap(currentPayment);
  });

  if (roomId) init();
})();
```

---

## Bagian 4: Frontend Reservasi Saya & Akun (`02_FE_MY_RESERVATIONS.md` & `/my-account`)

### 1. CSS `frontend/static/css/pages/reservations/reservations.css`

```css
/* =========================================================
   /my-reservation, /my-check-ins/:id, /my-check-outs/:id
   ========================================================= */

.res-hero {
  position: relative;
  display: flex;
  min-height: 34svh;
  align-items: flex-end;
  overflow: hidden;
  color: #fff;
  background: #2b1d20;
  isolation: isolate;
}
.res-hero__photo {
  position: absolute;
  inset: 0;
  z-index: -2;
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.res-hero__scrim {
  position: absolute;
  inset: 0;
  z-index: -1;
  background: linear-gradient(
    0deg,
    rgba(26, 14, 17, 0.88) 0%,
    rgba(26, 14, 17, 0.45) 60%,
    rgba(26, 14, 17, 0.2) 100%
  );
}
.res-hero__content {
  padding-block: 56px 36px;
}

.res-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 32px;
}
.res-tab {
  min-height: 42px;
  padding: 0 18px;
  background: #fff;
  border: 1px solid var(--line);
  border-radius: 999px;
  font-size: 14px;
  font-weight: 700;
  color: var(--muted);
}
.res-tab[aria-selected="true"] {
  color: #fff;
  background: var(--brand);
  border-color: var(--brand);
}

.res-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 24px;
}
.res-card {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: #fff;
  border: 1px solid var(--line);
  border-radius: var(--radius);
}
.res-card__media {
  position: relative;
  aspect-ratio: 4 / 3;
  background: var(--soft);
}
.res-card__media img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.res-card__media .badge {
  position: absolute;
  top: 12px;
  left: 12px;
}
.res-card__body {
  display: flex;
  flex: 1;
  flex-direction: column;
  padding: 24px;
}
.res-card__desc {
  display: -webkit-box;
  flex: 1;
  margin-top: 8px;
  overflow: hidden;
  color: var(--muted);
  font-size: 14px;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  text-overflow: ellipsis;
}
.res-card__foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid var(--line);
}

.checkout-panel {
  margin-top: 24px;
  padding: 24px;
  background: var(--soft);
  border: 1px solid var(--line);
  border-radius: var(--radius);
  display: grid;
  gap: 16px;
}

@media (max-width: 1024px) {
  .res-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
@media (max-width: 640px) {
  .res-grid {
    grid-template-columns: 1fr;
  }
}
```

### 2. Views: `frontend/view/pages/reservations/` (`index.html`, `check-in-detail.html`, `check-out-detail.html`) & `account/index.html`

#### `frontend/view/pages/reservations/index.html`

```html
<link rel="stylesheet" href="/static/css/pages/rooms/rooms.css" />
<link rel="stylesheet" href="/static/css/pages/reservations/reservations.css" />
<script defer src="/static/js/pages/reservations/reservations.js"></script>

<div data-navbar></div>

<main id="konten">
  <section class="res-hero" aria-labelledby="res-hero-title">
    <img class="res-hero__photo" src="/images/lobby-1920.jpg" alt="" />
    <div class="res-hero__scrim" aria-hidden="true"></div>
    <div class="res-hero__content shell">
      <p class="eyebrow eyebrow--light">Riwayat &amp; Status</p>
      <h1 class="heading" id="res-hero-title">Reservasi Saya</h1>
    </div>
  </section>

  <section class="section">
    <div class="shell">
      <div class="res-tabs" role="tablist" aria-label="Filter reservasi">
        <button
          class="res-tab"
          type="button"
          role="tab"
          data-tab="success"
          aria-selected="true"
        >
          Sedang Direservasi
        </button>
        <button
          class="res-tab"
          type="button"
          role="tab"
          data-tab="pending"
          aria-selected="false"
        >
          Menunggu Pembayaran
        </button>
        <button
          class="res-tab"
          type="button"
          role="tab"
          data-tab="checkout"
          aria-selected="false"
        >
          Riwayat Check-Out
        </button>
      </div>

      <div class="res-grid" data-res-grid aria-live="polite"></div>

      <div class="rooms__state" data-res-state hidden>
        <p class="rooms__state-title" data-res-state-title></p>
        <p class="rooms__state-text" data-res-state-text></p>
        <a class="button button--primary" href="/rooms">Cari Kamar</a>
      </div>

      <div class="pagination" data-pagination hidden>
        <p class="pagination__info" data-pagination-info></p>
        <div class="pagination__controls">
          <button class="button button--secondary" type="button" data-prev-page>
            Sebelumnya
          </button>
          <button class="button button--secondary" type="button" data-next-page>
            Berikutnya
          </button>
        </div>
      </div>
    </div>
  </section>
</main>

<div data-footer></div>
```

#### `frontend/view/pages/reservations/check-in-detail.html`

```html
<link rel="stylesheet" href="/static/css/pages/rooms/rooms.css" />
<link rel="stylesheet" href="/static/css/pages/reservations/reservations.css" />
{{ if .MidtransSnapURL }}
<script
  src="{{ .MidtransSnapURL }}"
  data-client-key="{{ .MidtransClientKey }}"
></script>
{{ end }}
<script defer src="/static/js/pages/reservations/check-in-detail.js"></script>

<div data-navbar></div>

<main id="konten" class="section" data-checkin-id="{{ .CheckInID }}">
  <div class="shell">
    <a class="breadcrumb" href="/my-reservation">← Kembali ke Reservasi Saya</a>

    <div class="alert alert--error" data-ci-alert role="alert" hidden>
      <p data-ci-alert-text></p>
    </div>

    <div class="detail-grid" data-ci-container hidden>
      <div class="detail-media">
        <img data-ci-img src="/images/lobby-900.jpg" alt="Foto kamar" />
      </div>

      <div class="detail-card">
        <span class="badge" data-ci-payment-badge></span>
        <p class="eyebrow" style="margin-top: 16px" data-ci-category></p>
        <h1 class="heading" data-ci-title></h1>
        <p class="body-copy" style="margin-top: 12px" data-ci-desc></p>

        <dl class="detail-meta" style="margin-top: 24px">
          <div>
            <dt>Nama Tamu</dt>
            <dd data-ci-guest></dd>
          </div>
          <div>
            <dt>Durasi Menginap</dt>
            <dd data-ci-duration></dd>
          </div>
          <div>
            <dt>Tanggal Check-In</dt>
            <dd data-ci-date></dd>
          </div>
          <div>
            <dt>Total Pembayaran</dt>
            <dd data-ci-total></dd>
          </div>
          <div>
            <dt>Catatan</dt>
            <dd data-ci-note></dd>
          </div>
        </dl>

        <div data-pay-action hidden style="display: grid; gap: 12px">
          <button
            class="button button--primary button--block"
            type="button"
            data-pay-now
          >
            Selesaikan Pembayaran
          </button>
          <a
            class="button button--secondary button--block"
            data-pay-link
            target="_blank"
            rel="noopener"
          >
            Buka Link Midtrans
          </a>
        </div>

        <form class="checkout-panel" data-checkout-form hidden>
          <div class="field">
            <label class="field__label" for="checkout-note"
              >Catatan Check-Out (Opsional)</label
            >
            <textarea
              class="input"
              id="checkout-note"
              name="note"
              rows="2"
              placeholder="Misalnya: kunci sudah diserahkan di resepsionis."
            ></textarea>
          </div>
          <button
            class="button button--primary button--block"
            type="submit"
            data-checkout-btn
          >
            <span class="spinner" aria-hidden="true"></span>
            <span>Check Out Sekarang</span>
          </button>
        </form>
      </div>
    </div>
  </div>
</main>

<div data-footer></div>
```

#### `frontend/view/pages/reservations/check-out-detail.html`

Sesuai `02_FE_MY_RESERVATIONS.md` langkah 5: hanya menampilkan detail check-out dan tombol kembali (`Kembali`), tanpa CTA lainnya.

```html
<link rel="stylesheet" href="/static/css/pages/rooms/rooms.css" />
<link rel="stylesheet" href="/static/css/pages/reservations/reservations.css" />
<script defer src="/static/js/pages/reservations/check-out-detail.js"></script>

<div data-navbar></div>

<main id="konten" class="section" data-checkout-id="{{ .CheckOutID }}">
  <div class="shell">
    <div class="alert alert--error" data-co-alert role="alert" hidden>
      <p data-co-alert-text></p>
    </div>

    <div class="detail-grid" data-co-container hidden>
      <div class="detail-media">
        <img data-co-img src="/images/lobby-900.jpg" alt="Foto kamar" />
      </div>

      <div class="detail-card">
        <span class="badge" data-co-status-badge></span>
        <p class="eyebrow" style="margin-top: 16px" data-co-category></p>
        <h1 class="heading" data-co-title></h1>
        <p class="body-copy" style="margin-top: 12px" data-co-desc></p>

        <dl class="detail-meta" style="margin-top: 24px">
          <div>
            <dt>Waktu Check-Out</dt>
            <dd data-co-date></dd>
          </div>
          <div>
            <dt>Keterlambatan</dt>
            <dd data-co-late></dd>
          </div>
          <div>
            <dt>Catatan Check-Out</dt>
            <dd data-co-note></dd>
          </div>
        </dl>

        <a
          class="button button--secondary button--block"
          href="/my-reservation"
        >
          ← Kembali
        </a>
      </div>
    </div>
  </div>
</main>

<div data-footer></div>
```

#### `frontend/view/pages/account/index.html`

```html
<link rel="stylesheet" href="/static/css/pages/rooms/rooms.css" />
<script defer src="/static/js/pages/account/account.js"></script>

<div data-navbar></div>

<main id="konten" class="section">
  <div class="shell" style="max-width: 680px">
    <p class="eyebrow">Pengaturan Akun</p>
    <h1 class="heading">Akun Saya</h1>
    <p class="lead" style="margin-top: 8px">
      Perbarui informasi profil Anda atau kelola status akun.
    </p>

    <div class="detail-card" style="margin-top: 32px">
      <div
        class="alert"
        data-account-alert
        role="alert"
        hidden
        style="margin-bottom: 20px"
      >
        <p data-account-alert-text></p>
      </div>

      <form class="checkin-form" data-account-form novalidate>
        <div class="field">
          <label class="field__label" for="acc-username">Username</label>
          <input
            class="input"
            id="acc-username"
            name="username"
            type="text"
            required
            minlength="3"
            maxlength="32"
            value="{{ .Username }}"
          />
        </div>
        <div class="field">
          <label class="field__label" for="acc-email">Email</label>
          <input
            class="input"
            id="acc-email"
            name="email"
            type="email"
            required
            value="{{ .UserEmail }}"
          />
        </div>
        <div class="field">
          <label class="field__label" for="acc-telp">Nomor Telepon</label>
          <input
            class="input"
            id="acc-telp"
            name="no_telp"
            type="tel"
            required
            minlength="8"
            maxlength="20"
            value="{{ .UserNoTelp }}"
          />
        </div>
        <div class="field">
          <label class="field__label" for="acc-password"
            >Kata Sandi Baru (Opsional)</label
          >
          <input
            class="input"
            id="acc-password"
            name="password"
            type="password"
            minlength="8"
            placeholder="Kosongkan jika tidak ingin mengganti"
          />
        </div>
        <button class="button button--primary" type="submit" data-save-btn>
          Simpan Perubahan
        </button>
      </form>

      {{ if ne .UserRole "admin" }}
      <div
        style="margin-top: 32px; padding-top: 24px; border-top: 1px solid var(--line)"
      >
        <h2 style="font-size: 16px; font-weight: 700; color: var(--danger)">
          Zona Berbahaya
        </h2>
        <p class="body-copy" style="font-size: 14px; margin: 8px 0 16px">
          Menghapus akun akan mengakhiri sesi Anda secara permanen.
        </p>
        <button
          class="button button--secondary"
          type="button"
          data-delete-account
          style="color: var(--danger); border-color: #fecdca"
        >
          Hapus Akun Saya
        </button>
      </div>
      {{ end }}
    </div>
  </div>
</main>

<div data-footer></div>
```

### 3. JS: `reservations.js`, `check-in-detail.js`, `check-out-detail.js`, `account.js`

#### `frontend/static/js/pages/reservations/reservations.js`

```js
(() => {
  const tabsWrap = document.querySelector(".res-tabs");
  const grid = document.querySelector("[data-res-grid]");
  const stateBox = document.querySelector("[data-res-state]");
  const stateTitle = document.querySelector("[data-res-state-title]");
  const stateText = document.querySelector("[data-res-state-text]");
  const paginationBox = document.querySelector("[data-pagination]");
  const pageInfo = document.querySelector("[data-pagination-info]");
  const prevBtn = document.querySelector("[data-prev-page]");
  const nextBtn = document.querySelector("[data-next-page]");

  const state = {
    tab: "success", // "success" | "pending" | "checkout"
    page: 1,
    limit: 6,
    meta: null,
  };

  function createCard({
    imgUrl,
    badgeText,
    badgeCls,
    category,
    title,
    desc,
    priceLabel,
    priceVal,
    href,
  }) {
    const card = document.createElement("article");
    card.className = "res-card";

    const media = document.createElement("div");
    media.className = "res-card__media";
    const img = document.createElement("img");
    img.src = imgUrl || "/images/lobby-900.jpg";
    img.alt = title;
    img.loading = "lazy";
    img.onerror = () => {
      img.src = "/images/lobby-900.jpg";
    };
    const badge = document.createElement("span");
    badge.className = `badge ${badgeCls}`;
    badge.textContent = badgeText;
    media.append(img, badge);

    const body = document.createElement("div");
    body.className = "res-card__body";
    const catEl = document.createElement("p");
    catEl.className = "room-card__category";
    catEl.textContent = category;
    const titleEl = document.createElement("h2");
    titleEl.className = "room-card__title";
    titleEl.textContent = title;
    const descEl = document.createElement("p");
    descEl.className = "res-card__desc";
    descEl.textContent = desc;

    const foot = document.createElement("div");
    foot.className = "res-card__foot";
    const price = document.createElement("p");
    price.className = "room-card__price";
    const strong = document.createElement("strong");
    strong.textContent = priceVal;
    const span = document.createElement("span");
    span.textContent = priceLabel;
    price.append(strong, span);

    const link = document.createElement("a");
    link.className = "button button--primary";
    link.href = href;
    link.textContent = "Detail";

    foot.append(price, link);
    body.append(catEl, titleEl, descEl, foot);
    card.append(media, body);
    return card;
  }

  function renderPagination() {
    if (!state.meta || state.meta.total_row <= state.limit) {
      paginationBox.hidden = true;
      return;
    }
    paginationBox.hidden = false;
    pageInfo.textContent = `Halaman ${state.meta.page} dari ${state.meta.total_page} (${state.meta.total_row} data)`;
    prevBtn.disabled = state.meta.page <= 1;
    nextBtn.disabled = state.meta.page >= state.meta.total_page;
  }

  async function loadList() {
    grid.innerHTML = "";
    stateBox.hidden = true;
    try {
      let items = [];
      if (state.tab === "checkout") {
        const res = await window.api.get("/my-check-outs", {
          params: { page: state.page, limit: state.limit },
        });
        items = res.data?.data || [];
        state.meta = res.data?.meta || null;

        if (!items.length) {
          stateBox.hidden = false;
          stateTitle.textContent = "Belum ada riwayat check-out";
          stateText.textContent =
            "Kamar yang sudah selesai di-check-out akan muncul di sini.";
          paginationBox.hidden = true;
          return;
        }

        const frag = document.createDocumentFragment();
        items.forEach((co) => {
          const late = co.days_late > 0;
          frag.appendChild(
            createCard({
              imgUrl: co.room?.thumbnail_url,
              badgeText: late
                ? `Terlambat ${co.days_late} hari`
                : "Selesai Check-Out",
              badgeCls: late ? "badge--occupied" : "badge--available",
              category: co.room?.category?.name || "Check-Out",
              title: `Kamar ${co.room?.room_number || "-"}`,
              desc:
                co.note || co.room?.description || "Check-out telah dicatat.",
              priceLabel: window.formatDateID(co.created_at),
              priceVal: window.formatIDR(co.room?.price_per_day || 0),
              href: `/my-check-outs/${co.id}`,
            }),
          );
        });
        grid.appendChild(frag);
      } else {
        const res = await window.api.get("/my-check-ins", {
          params: { page: state.page, limit: state.limit, status: state.tab },
        });
        items = res.data?.data || [];
        state.meta = res.data?.meta || null;

        if (!items.length) {
          stateBox.hidden = false;
          stateTitle.textContent =
            state.tab === "pending"
              ? "Tidak ada tagihan menunggu pembayaran"
              : "Belum ada kamar yang sedang direservasi";
          stateText.textContent =
            "Pilih kamar favorit Anda untuk membuat reservasi baru.";
          paginationBox.hidden = true;
          return;
        }

        const frag = document.createDocumentFragment();
        items.forEach((ci) => {
          const paySt = window.PAYMENT_STATUS_MAP[ci.payment?.status] || {
            label: ci.payment?.status || "Pending",
            cls: "badge--occupied",
          };
          frag.appendChild(
            createCard({
              imgUrl: ci.room?.thumbnail_url,
              badgeText: paySt.label,
              badgeCls: paySt.cls,
              category: ci.room?.category?.name || "Reservasi",
              title: `Kamar ${ci.room?.room_number || "-"}`,
              desc: ci.note || ci.room?.description || `Atas nama ${ci.name}`,
              priceLabel: `${ci.reservation_duration} malam`,
              priceVal: window.formatIDR(ci.payment?.gross_amount || 0),
              href: `/my-check-ins/${ci.id}`,
            }),
          );
        });
        grid.appendChild(frag);
      }

      renderPagination();
    } catch (err) {
      paginationBox.hidden = true;
      stateBox.hidden = false;
      stateTitle.textContent = "Gagal memuat reservasi";
      stateText.textContent = window.getApiErrorMessage(err);
    }
  }

  tabsWrap.addEventListener("click", (e) => {
    const btn = e.target.closest("[data-tab]");
    if (!btn) return;
    tabsWrap
      .querySelectorAll("[data-tab]")
      .forEach((el) => el.setAttribute("aria-selected", "false"));
    btn.setAttribute("aria-selected", "true");
    state.tab = btn.dataset.tab;
    state.page = 1;
    loadList();
  });

  prevBtn.addEventListener("click", () => {
    if (state.page > 1) {
      state.page -= 1;
      loadList();
    }
  });
  nextBtn.addEventListener("click", () => {
    if (state.meta && state.page < state.meta.total_page) {
      state.page += 1;
      loadList();
    }
  });

  loadList();
})();
```

#### `frontend/static/js/pages/reservations/check-in-detail.js`

```js
(() => {
  const main = document.querySelector("[data-checkin-id]");
  const checkInId = main?.dataset.checkinId;
  const alertBox = document.querySelector("[data-ci-alert]");
  const alertText = document.querySelector("[data-ci-alert-text]");
  const container = document.querySelector("[data-ci-container]");
  const payAction = document.querySelector("[data-pay-action]");
  const payNowBtn = document.querySelector("[data-pay-now]");
  const payLink = document.querySelector("[data-pay-link]");
  const checkoutForm = document.querySelector("[data-checkout-form]");
  const checkoutBtn = document.querySelector("[data-checkout-btn]");

  let checkInData = null;

  async function init() {
    try {
      const res = await window.api.get(`/my-check-ins/${checkInId}`);
      checkInData = res.data?.data;
      if (!checkInData) throw new Error("Data tidak ditemukan");

      const img = container.querySelector("[data-ci-img]");
      img.src = checkInData.room?.thumbnail_url || "/images/lobby-900.jpg";
      img.onerror = () => {
        img.src = "/images/lobby-900.jpg";
      };

      const st = window.PAYMENT_STATUS_MAP[checkInData.payment?.status] || {
        label: checkInData.payment?.status || "Pending",
        cls: "badge--occupied",
      };
      const badge = container.querySelector("[data-ci-payment-badge]");
      badge.textContent = st.label;
      badge.className = `badge ${st.cls}`;

      container.querySelector("[data-ci-category]").textContent =
        checkInData.room?.category?.name || "Reservasi Kamar";
      container.querySelector("[data-ci-title]").textContent =
        `Kamar ${checkInData.room?.room_number || "-"}`;
      container.querySelector("[data-ci-desc]").textContent =
        checkInData.room?.description || "";
      container.querySelector("[data-ci-guest]").textContent = checkInData.name;
      container.querySelector("[data-ci-duration]").textContent =
        `${checkInData.reservation_duration} malam`;
      container.querySelector("[data-ci-date]").textContent =
        window.formatDateID(checkInData.created_at);
      container.querySelector("[data-ci-total]").textContent = window.formatIDR(
        checkInData.payment?.gross_amount || 0,
      );
      container.querySelector("[data-ci-note]").textContent =
        checkInData.note || "—";

      const pStatus = checkInData.payment?.status;
      if (pStatus === "pending") {
        payAction.hidden = false;
        if (checkInData.payment?.redirect_url) {
          payLink.href = checkInData.payment.redirect_url;
        } else {
          payLink.hidden = true;
        }
      } else if (
        (pStatus === "success" || pStatus === "settlement") &&
        checkInData.room?.room_status === "occupied"
      ) {
        checkoutForm.hidden = false;
      }

      container.hidden = false;
    } catch (err) {
      alertBox.hidden = false;
      alertText.textContent = window.getApiErrorMessage(err);
    }
  }

  payNowBtn.addEventListener("click", () => {
    const token = checkInData?.payment?.midtrans_token;
    const url = checkInData?.payment?.redirect_url;
    if (window.snap && token) {
      window.snap.pay(token, {
        onSuccess: () => window.location.reload(),
        onPending: () => window.showToast("Menunggu penyelesaian pembayaran."),
        onError: () => window.showToast("Pembayaran gagal.", "error"),
      });
    } else if (url) {
      window.open(url, "_blank", "noopener");
    }
  });

  checkoutForm.addEventListener("submit", async (e) => {
    e.preventDefault();
    alertBox.hidden = true;
    checkoutBtn.disabled = true;
    checkoutBtn.classList.add("is-loading");

    try {
      const note = checkoutForm.note.value.trim() || null;
      await window.api.post("/check-outs", {
        rooms_id: checkInData.room_id,
        note,
      });
      window.showToast("Check-out berhasil dicatat!");
      window.location.assign("/my-reservation");
    } catch (err) {
      alertBox.hidden = false;
      alertText.textContent = window.getApiErrorMessage(err);
      checkoutBtn.disabled = false;
      checkoutBtn.classList.remove("is-loading");
    }
  });

  if (checkInId) init();
})();
```

#### `frontend/static/js/pages/reservations/check-out-detail.js`

```js
(() => {
  const main = document.querySelector("[data-checkout-id]");
  const checkOutId = main?.dataset.checkoutId;
  const alertBox = document.querySelector("[data-co-alert]");
  const alertText = document.querySelector("[data-co-alert-text]");
  const container = document.querySelector("[data-co-container]");

  async function init() {
    try {
      const res = await window.api.get(`/my-check-outs/${checkOutId}`);
      const co = res.data?.data;
      if (!co) throw new Error("Data check-out tidak ditemukan");

      const img = container.querySelector("[data-co-img]");
      img.src = co.room?.thumbnail_url || "/images/lobby-900.jpg";
      img.onerror = () => {
        img.src = "/images/lobby-900.jpg";
      };

      const late = co.days_late > 0;
      const badge = container.querySelector("[data-co-status-badge]");
      badge.textContent = late
        ? "Check-Out Terlambat"
        : "Check-Out Tepat Waktu";
      badge.className = `badge ${late ? "badge--occupied" : "badge--available"}`;

      container.querySelector("[data-co-category]").textContent =
        co.room?.category?.name || "Riwayat Check-Out";
      container.querySelector("[data-co-title]").textContent =
        `Kamar ${co.room?.room_number || "-"}`;
      container.querySelector("[data-co-desc]").textContent =
        co.room?.description || "";
      container.querySelector("[data-co-date]").textContent =
        window.formatDateID(co.created_at);
      container.querySelector("[data-co-late]").textContent =
        co.days_late > 0 ? `${co.days_late} hari` : "Tidak terlambat";
      container.querySelector("[data-co-note]").textContent = co.note || "—";

      container.hidden = false;
    } catch (err) {
      alertBox.hidden = false;
      alertText.textContent = window.getApiErrorMessage(err);
    }
  }

  if (checkOutId) init();
})();
```

#### `frontend/static/js/pages/account/account.js`

```js
(() => {
  const form = document.querySelector("[data-account-form]");
  const alertBox = document.querySelector("[data-account-alert]");
  const alertText = document.querySelector("[data-account-alert-text]");
  const saveBtn = document.querySelector("[data-save-btn]");
  const deleteBtn = document.querySelector("[data-delete-account]");

  function showAlert(msg, type = "error") {
    alertBox.hidden = false;
    alertBox.className = `alert ${type === "success" ? "alert--success" : "alert--error"}`;
    alertText.textContent = msg;
  }

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    alertBox.hidden = true;
    saveBtn.disabled = true;

    const payload = {
      username: form.username.value.trim(),
      email: form.email.value.trim(),
      no_telp: form.no_telp.value.trim(),
    };
    const pwd = form.password.value.trim();
    if (pwd) payload.password = pwd;

    try {
      await window.api.put(`/users/${window.currentUser.id}`, payload);
      showAlert("Profil berhasil diperbarui.", "success");
      form.password.value = "";
    } catch (err) {
      showAlert(window.getApiErrorMessage(err));
    } finally {
      saveBtn.disabled = false;
    }
  });

  if (deleteBtn) {
    deleteBtn.addEventListener("click", async () => {
      if (!window.confirm("Yakin ingin menghapus akun Anda secara permanen?"))
        return;
      try {
        await window.api.delete(`/users/${window.currentUser.id}`);
        window.location.assign("/login");
      } catch (err) {
        showAlert(window.getApiErrorMessage(err));
      }
    });
  }
})();
```

---

## Bagian 5: Frontend Admin Dashboard & Form CRUD (`03_FE_ADMIN_DASHBOARD.md`)

### 1. CSS `frontend/static/css/pages/admin/admin.css`

```css
/* =========================================================
   /admin & /admin/* — Dashboard Admin Berbasis Hash
   ========================================================= */
.admin {
  min-height: calc(100vh - var(--header-h) - 120px);
  background: var(--soft);
}
.admin__layout {
  display: grid;
  grid-template-columns: 240px minmax(0, 1fr);
  gap: 32px;
  align-items: start;
}
.admin__sidebar {
  position: sticky;
  top: calc(var(--header-h) + 24px);
  padding: 16px;
  background: #fff;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  display: grid;
  gap: 6px;
}
.admin__nav-link {
  display: flex;
  align-items: center;
  padding: 10px 14px;
  border-radius: var(--radius-sm);
  font-size: 14px;
  font-weight: 600;
  color: var(--muted);
  transition:
    background-color 0.2s,
    color 0.2s;
}
.admin__nav-link:hover {
  background: var(--soft);
  color: var(--ink);
}
.admin__nav-link.is-active {
  background: var(--brand);
  color: #fff;
}

.admin__card {
  padding: 28px;
  background: #fff;
  border: 1px solid var(--line);
  border-radius: var(--radius);
}
.admin__toolbar {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
  margin-bottom: 24px;
}
.admin__controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
}
.admin__limit {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  color: var(--muted);
}
.admin__limit select {
  width: auto;
  min-height: 40px;
  padding: 6px 12px;
}

.table-wrap {
  overflow-x: auto;
  border: 1px solid var(--line);
  border-radius: var(--radius-sm);
}
.admin-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
  text-align: left;
}
.admin-table th,
.admin-table td {
  padding: 14px 16px;
  border-bottom: 1px solid var(--line);
  vertical-align: middle;
}
.admin-table th {
  background: var(--soft);
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--muted);
  white-space: nowrap;
}
.admin-table tr:last-child td {
  border-bottom: 0;
}
.table-actions {
  display: flex;
  gap: 8px;
  white-space: nowrap;
}
.table-actions .button {
  min-height: 34px;
  padding: 0 12px;
  font-size: 13px;
}

.admin-form {
  display: grid;
  gap: 20px;
  max-width: 640px;
}

@media (max-width: 960px) {
  .admin__layout {
    grid-template-columns: 1fr;
  }
  .admin__sidebar {
    position: static;
    display: flex;
    flex-wrap: wrap;
  }
}
```

### 2. Views Admin (`frontend/view/pages/admin/`)

#### `frontend/view/pages/admin/index.html`

```html
<link rel="stylesheet" href="/static/css/pages/rooms/rooms.css" />
<link rel="stylesheet" href="/static/css/pages/admin/admin.css" />
<script defer src="/static/js/pages/admin/admin.js"></script>

<div data-navbar></div>

<main id="konten" class="admin section">
  <div class="shell">
    <header style="margin-bottom: 32px">
      <p class="eyebrow">Dashboard Admin</p>
      <h1 class="heading">Panel Manajemen CheckInly</h1>
      <p class="lead">
        Masuk sebagai <strong>{{ .Username }}</strong> (Administrator)
      </p>
    </header>

    <div class="admin__layout">
      <aside class="admin__sidebar" aria-label="Menu Admin">
        <a class="admin__nav-link" href="#rooms" data-hash-link="rooms"
          >Kamar</a
        >
        <a
          class="admin__nav-link"
          href="#categories"
          data-hash-link="categories"
          >Kategori</a
        >
        <a class="admin__nav-link" href="#users" data-hash-link="users"
          >Pengguna</a
        >
        <a class="admin__nav-link" href="#check-ins" data-hash-link="check-ins"
          >Check-In</a
        >
        <a
          class="admin__nav-link"
          href="#check-outs"
          data-hash-link="check-outs"
          >Check-Out</a
        >
        <a class="admin__nav-link" href="#payments" data-hash-link="payments"
          >Pembayaran</a
        >
        <a class="admin__nav-link" href="#account" data-hash-link="account"
          >Akun Admin</a
        >
      </aside>

      <section class="admin__card" data-admin-content>
        <div class="admin__toolbar">
          <div>
            <h2 style="font-size: 22px; font-weight: 800" data-section-title>
              Daftar Kamar
            </h2>
          </div>
          <div class="admin__controls">
            <div class="admin__limit" data-limit-wrap>
              <label for="limit-select">Baris:</label>
              <select id="limit-select" class="input" data-limit-select>
                <option value="5">5</option>
                <option value="10" selected>10</option>
                <option value="25">25</option>
                <option value="50">50</option>
              </select>
            </div>
            <a
              class="button button--primary"
              href="/admin/room/new"
              data-create-cta
              hidden
            >
              + Tambah
            </a>
          </div>
        </div>

        <div
          class="alert"
          data-admin-alert
          role="alert"
          hidden
          style="margin-bottom: 20px"
        >
          <p data-admin-alert-text></p>
        </div>

        <div class="table-wrap" data-table-wrap>
          <table class="admin-table">
            <thead data-table-head></thead>
            <tbody data-table-body></tbody>
          </table>
        </div>

        <div data-account-panel hidden>
          <form class="admin-form" data-admin-account-form novalidate>
            <div class="field">
              <label class="field__label" for="adm-username">Username</label>
              <input
                class="input"
                id="adm-username"
                name="username"
                type="text"
                required
                minlength="3"
                maxlength="32"
                value="{{ .Username }}"
              />
            </div>
            <div class="field">
              <label class="field__label" for="adm-email">Email</label>
              <input
                class="input"
                id="adm-email"
                name="email"
                type="email"
                required
                value="{{ .UserEmail }}"
              />
            </div>
            <div class="field">
              <label class="field__label" for="adm-telp">Nomor Telepon</label>
              <input
                class="input"
                id="adm-telp"
                name="no_telp"
                type="tel"
                required
                minlength="8"
                maxlength="20"
                value="{{ .UserNoTelp }}"
              />
            </div>
            <div class="field">
              <label class="field__label" for="adm-password"
                >Kata Sandi Baru (Opsional)</label
              >
              <input
                class="input"
                id="adm-password"
                name="password"
                type="password"
                minlength="8"
                placeholder="Kosongkan jika tidak mengubah kata sandi"
              />
            </div>
            <div style="display: flex; flex-wrap: wrap; gap: 12px">
              <button class="button button--primary" type="submit">
                Simpan Profil Admin
              </button>
              <a class="button button--secondary" href="/admin/user/new"
                >+ Tambah Admin / Pengguna Baru</a
              >
            </div>
          </form>
        </div>

        <div class="pagination" data-pagination hidden>
          <p class="pagination__info" data-pagination-info></p>
          <div class="pagination__controls">
            <button
              class="button button--secondary"
              type="button"
              data-prev-page
            >
              Sebelumnya
            </button>
            <button
              class="button button--secondary"
              type="button"
              data-next-page
            >
              Berikutnya
            </button>
          </div>
        </div>
      </section>
    </div>
  </div>
</main>

<div data-footer></div>
```

#### `frontend/view/pages/admin/room-form.html`

```html
<link rel="stylesheet" href="/static/css/pages/admin/admin.css" />
<script defer src="/static/js/pages/admin/room-form.js"></script>

<div data-navbar></div>

<main
  id="konten"
  class="admin section"
  data-mode="{{ .FormMode }}"
  data-entity-id="{{ .EntityID }}"
>
  <div class="shell" style="max-width: 720px">
    <a
      class="button button--secondary"
      href="/admin#rooms"
      style="margin-bottom: 24px"
      >← Kembali ke Daftar Kamar</a
    >
    <div class="admin__card">
      <h1 class="heading" style="margin-bottom: 24px">
        {{ if eq .FormMode "edit" }}Edit Kamar{{ else }}Tambah Kamar Baru{{ end
        }}
      </h1>

      <div
        class="alert alert--error"
        data-form-alert
        role="alert"
        hidden
        style="margin-bottom: 20px"
      >
        <p data-form-alert-text></p>
      </div>

      <form class="admin-form" data-room-form novalidate>
        <div class="field">
          <label class="field__label" for="room-number">Nomor Kamar</label>
          <input
            class="input"
            id="room-number"
            name="room_number"
            type="number"
            required
          />
        </div>
        <div class="field">
          <label class="field__label" for="room-category">Kategori Kamar</label>
          <select
            class="input"
            id="room-category"
            name="category_id"
            required
          ></select>
        </div>
        <div class="field">
          <label class="field__label" for="room-status">Status Kamar</label>
          <select class="input" id="room-status" name="room_status" required>
            <option value="available">Tersedia (available)</option>
            <option value="occupied">Terisi (occupied)</option>
            <option value="maintenance">Perawatan (maintenance)</option>
          </select>
        </div>
        <div class="field">
          <label class="field__label" for="room-price"
            >Harga per Malam (IDR)</label
          >
          <input
            class="input"
            id="room-price"
            name="price_per_day"
            type="number"
            min="1"
            required
          />
        </div>
        <div class="field">
          <label class="field__label" for="room-thumb"
            >URL Foto Thumbnail (Opsional)</label
          >
          <input
            class="input"
            id="room-thumb"
            name="thumbnail_url"
            type="url"
            placeholder="https://..."
          />
        </div>
        <div class="field">
          <label class="field__label" for="room-desc">Deskripsi</label>
          <textarea
            class="input"
            id="room-desc"
            name="description"
            rows="4"
            required
          ></textarea>
        </div>
        <button class="button button--primary" type="submit" data-submit-btn>
          Simpan Kamar
        </button>
      </form>
    </div>
  </div>
</main>

<div data-footer></div>
```

#### `frontend/view/pages/admin/category-form.html`

```html
<link rel="stylesheet" href="/static/css/pages/admin/admin.css" />
<script defer src="/static/js/pages/admin/category-form.js"></script>

<div data-navbar></div>

<main
  id="konten"
  class="admin section"
  data-mode="{{ .FormMode }}"
  data-entity-id="{{ .EntityID }}"
>
  <div class="shell" style="max-width: 720px">
    <a
      class="button button--secondary"
      href="/admin#categories"
      style="margin-bottom: 24px"
    >
      ← Kembali ke Kategori
    </a>

    <div class="admin__card">
      <h1 class="heading" style="margin-bottom: 24px">
        {{ if eq .FormMode "edit" }}Edit Kategori{{ else }}Tambah Kategori
        Baru{{ end }}
      </h1>

      <div
        class="alert alert--error"
        data-form-alert
        role="alert"
        hidden
        style="margin-bottom: 20px"
      >
        <p data-form-alert-text></p>
      </div>

      <form class="admin-form" data-category-form novalidate>
        <div class="field">
          <label class="field__label" for="cat-name">Nama Kategori</label>
          <input
            class="input"
            id="cat-name"
            name="name"
            type="text"
            required
            maxlength="200"
          />
        </div>
        <div class="field">
          <label class="field__label" for="cat-desc">Deskripsi</label>
          <textarea
            class="input"
            id="cat-desc"
            name="description"
            rows="4"
            required
          ></textarea>
        </div>
        <button class="button button--primary" type="submit" data-submit-btn>
          Simpan Kategori
        </button>
      </form>
    </div>
  </div>
</main>

<div data-footer></div>
```

2. `frontend/view/pages/admin/user-form.html`

```html
<link rel="stylesheet" href="/static/css/pages/admin/admin.css" />
<script defer src="/static/js/pages/admin/user-form.js"></script>

<div data-navbar></div>

<main id="konten" class="admin section" data-mode="{{ .FormMode }}" data-entity-id="{{ .EntityID }}">
  <div class="shell" style="max-width: 720px">
    <a class="button button--secondary" href="/admin#users" style="margin-bottom: 24px">← Kembali ke Daftar Pengguna</a>
    <div class="admin__card">
      <h1 class="heading" style="margin-bottom: 24px">
        {{ if eq .FormMode "edit" }}Edit Pengguna{{ else }}Tambah Pengguna / Admin Baru{{ end }}
      </h1>

      <div class="alert alert--error" data-form-alert role="alert" hidden style="margin-bottom: 20px">
        <p data-form-alert-text></p>
      </div>

      <form class="admin-form" data-user-form novalidate>
        <div class="field">
          <label class="field__label" for="usr-username">Username</label>
          <input class="input" id="usr-username" name="username" type="text" required minlength="3" maxlength="32" />
        </div>
        <div class="field">
          <label class="field__label" for="usr-email">Email</label>
          <input class="input" id="usr-email" name="email" type="email" required />
        </div>
        <div class="field">
          <label class="field__label" for="usr-telp">Nomor Telepon</label>
          <input class="input" id="usr-telp" name="no_telp" type="tel" required minlength="8" maxlength="20" />
        </div>
        <div class="field">
          <label class="field__label" for="usr-role">Peran</label>
          <select class="input" id="usr-role" name="role" required>
            <option value="user">Tamu (user)</option>
            <option value="cashier">Kasir (cashier)</option>
            <option value="admin">Administrator (admin)</option>
          </select>
        </div>
        <div class="field">
          <label class="field__label" for="usr-password">
            {{ if eq .FormMode "edit" }}Kata Sandi Baru (Opsional){{ else }}Kata Sandi{{ end }}
          </label>
          <input
            class="input"
            id="usr-password"
            name="password"
            type="password"
            minlength="8"
            {{ if ne .FormMode "edit" }}required{{ end }}
          />
        </div>
        {{ if ne .FormMode "edit" }}
        <div class="field">
          <label class="field__label" for="usr-confirm">Konfirmasi Kata Sandi</label>
          <input class="input" id="usr-confirm" name="confirm_password" type="password" minlength="8" required />
        </div>
        {{ end }}
        <button class="button button--primary" type="submit" data-submit-btn>
          Simpan Pengguna
        </button>
      </form>
    </div>
  </div>
</main>

<div data-footer></div>
```

3. frontend/static/js/pages/admin/admin.js

```js
(() => {
  const sidebarLinks = document.querySelectorAll("[data-hash-link]");
  const titleEl = document.querySelector("[data-section-title]");
  const limitWrap = document.querySelector("[data-limit-wrap]");
  const limitSelect = document.querySelector("[data-limit-select]");
  const createCta = document.querySelector("[data-create-cta]");
  const alertBox = document.querySelector("[data-admin-alert]");
  const alertText = document.querySelector("[data-admin-alert-text]");
  const tableWrap = document.querySelector("[data-table-wrap]");
  const thead = document.querySelector("[data-table-head]");
  const tbody = document.querySelector("[data-table-body]");
  const accountPanel = document.querySelector("[data-account-panel]");
  const accountForm = document.querySelector("[data-admin-account-form]");
  const paginationBox = document.querySelector("[data-pagination]");
  const pageInfo = document.querySelector("[data-pagination-info]");
  const prevBtn = document.querySelector("[data-prev-page]");
  const nextBtn = document.querySelector("[data-next-page]");

  const HASH_ALIASES = {
    "": "rooms",
    room: "rooms",
    rooms: "rooms",
    category: "categories",
    categories: "categories",
    user: "users",
    users: "users",
    "check-in": "check-ins",
    "check-ins": "check-ins",
    "check-out": "check-outs",
    "check-outs": "check-outs",
    payment: "payments",
    payments: "payments",
    account: "account",
  };

  const SECTION_CONFIG = {
    rooms: {
      title: "Daftar Kamar",
      endpoint: "/rooms",
      createHref: "/admin/room/new",
      createLabel: "+ Tambah Kamar",
      columns: ["No. Kamar", "Kategori", "Status", "Harga / Malam", "Aksi"],
      renderRow: (r) => [
        `#${r.room_number}`,
        r.category?.name || "—",
        r.room_status,
        window.formatIDR(r.price_per_day),
        {
          editHref: `/admin/room/${r.id}/edit`,
          deleteEndpoint: `/rooms/${r.id}`,
        },
      ],
    },
    categories: {
      title: "Daftar Kategori Kamar",
      endpoint: "/categories",
      createHref: "/admin/category/new",
      createLabel: "+ Tambah Kategori",
      columns: ["Nama Kategori", "Deskripsi", "Aksi"],
      renderRow: (c) => [
        c.name,
        c.description || "—",
        {
          editHref: `/admin/category/${c.id}/edit`,
          deleteEndpoint: `/categories/${c.id}`,
        },
      ],
    },
    users: {
      title: "Daftar Pengguna",
      endpoint: "/users",
      createHref: "/admin/user/new",
      createLabel: "+ Tambah Pengguna",
      columns: ["Username", "Email", "No. Telp", "Peran", "Aksi"],
      renderRow: (u) => [
        u.username,
        u.email,
        u.no_telp || "—",
        u.role,
        {
          editHref: `/admin/user/${u.id}/edit`,
          deleteEndpoint: u.role === "admin" ? null : `/users/${u.id}`,
        },
      ],
    },
    "check-ins": {
      title: "Daftar Check-In",
      endpoint: "/check-ins",
      columns: [
        "Nama Tamu",
        "Kamar",
        "Durasi",
        "Total",
        "Status Bayar",
        "Aksi",
      ],
      renderRow: (ci) => [
        ci.name,
        ci.room?.room_number ? `#${ci.room.room_number}` : "—",
        `${ci.reservation_duration} malam`,
        window.formatIDR(ci.payment?.gross_amount || 0),
        ci.payment?.status || "pending",
        { deleteEndpoint: `/check-ins/${ci.id}` },
      ],
    },
    "check-outs": {
      title: "Daftar Check-Out",
      endpoint: "/check-outs",
      columns: ["Kamar", "Terlambat", "Catatan", "Waktu Check-Out", "Aksi"],
      renderRow: (co) => [
        co.room?.room_number ? `#${co.room.room_number}` : "—",
        co.days_late > 0 ? `${co.days_late} hari` : "Tepat waktu",
        co.note || "—",
        window.formatDateID(co.created_at),
        { deleteEndpoint: `/check-outs/${co.id}` },
      ],
    },
    payments: {
      title: "Daftar Pembayaran",
      endpoint: "/payments",
      columns: ["Order / ID", "Tipe", "Total", "Status", "Waktu Bayar", "Aksi"],
      renderRow: (p) => [
        p.id.slice(0, 8) + "…",
        p.payment_type || "—",
        window.formatIDR(p.gross_amount),
        p.status,
        window.formatDateID(p.paid_at),
        { deleteEndpoint: `/payments/${p.id}` },
      ],
    },
    account: {
      title: "Pengaturan Akun Administrator",
    },
  };

  const state = {
    section: "rooms",
    page: 1,
    limit: 10,
    meta: null,
  };

  function showAlert(msg, type = "error") {
    alertBox.hidden = false;
    alertBox.className = `alert ${type === "success" ? "alert--success" : "alert--error"}`;
    alertText.textContent = msg;
  }

  function resolveSectionFromHash() {
    const raw = window.location.hash.replace(/^#/, "").toLowerCase();
    return HASH_ALIASES[raw] || "rooms";
  }

  function buildActionsCell(actionCfg) {
    const td = document.createElement("td");
    const wrap = document.createElement("div");
    wrap.className = "table-actions";

    if (actionCfg.editHref) {
      const edit = document.createElement("a");
      edit.className = "button button--secondary";
      edit.href = actionCfg.editHref;
      edit.textContent = "Edit";
      wrap.appendChild(edit);
    }

    if (actionCfg.deleteEndpoint) {
      const del = document.createElement("button");
      del.type = "button";
      del.className = "button button--secondary";
      del.style.color = "var(--danger)";
      del.textContent = "Delete";
      del.addEventListener("click", async () => {
        if (!window.confirm("Yakin ingin menghapus data ini?")) return;
        try {
          await window.api.delete(actionCfg.deleteEndpoint);
          window.showToast("Data berhasil dihapus.");
          loadSectionData();
        } catch (err) {
          showAlert(window.getApiErrorMessage(err));
        }
      });
      wrap.appendChild(del);
    }

    td.appendChild(wrap);
    return td;
  }

  function renderTable(cfg, rows) {
    thead.innerHTML = "";
    tbody.innerHTML = "";

    const trHead = document.createElement("tr");
    cfg.columns.forEach((col) => {
      const th = document.createElement("th");
      th.textContent = col;
      trHead.appendChild(th);
    });
    thead.appendChild(trHead);

    if (!rows.length) {
      const tr = document.createElement("tr");
      const td = document.createElement("td");
      td.colSpan = cfg.columns.length;
      td.style.textAlign = "center";
      td.style.color = "var(--muted)";
      td.textContent = "Belum ada data.";
      tr.appendChild(td);
      tbody.appendChild(tr);
      return;
    }

    rows.forEach((item) => {
      const tr = document.createElement("tr");
      const cells = cfg.renderRow(item);
      cells.forEach((cell, idx) => {
        if (idx === cells.length - 1 && typeof cell === "object") {
          tr.appendChild(buildActionsCell(cell));
        } else {
          const td = document.createElement("td");
          td.textContent = String(cell);
          tr.appendChild(td);
        }
      });
      tbody.appendChild(tr);
    });
  }

  function renderPagination() {
    if (!state.meta || state.meta.total_row <= state.limit) {
      paginationBox.hidden = true;
      return;
    }
    paginationBox.hidden = false;
    pageInfo.textContent = `Halaman ${state.meta.page} dari ${state.meta.total_page} (Total ${state.meta.total_row} baris)`;
    prevBtn.disabled = state.meta.page <= 1;
    nextBtn.disabled = state.meta.page >= state.meta.total_page;
  }

  async function loadSectionData() {
    alertBox.hidden = true;
    state.section = resolveSectionFromHash();
    const cfg = SECTION_CONFIG[state.section];

    sidebarLinks.forEach((link) => {
      link.classList.toggle(
        "is-active",
        link.dataset.hashLink === state.section,
      );
    });
    titleEl.textContent = cfg.title;

    if (state.section === "account") {
      tableWrap.hidden = true;
      limitWrap.hidden = true;
      createCta.hidden = true;
      paginationBox.hidden = true;
      accountPanel.hidden = false;
      return;
    }

    accountPanel.hidden = true;
    tableWrap.hidden = false;
    limitWrap.hidden = false;

    if (cfg.createHref) {
      createCta.hidden = false;
      createCta.href = cfg.createHref;
      createCta.textContent = cfg.createLabel;
    } else {
      createCta.hidden = true;
    }

    try {
      const res = await window.api.get(cfg.endpoint, {
        params: { page: state.page, limit: state.limit },
      });
      const rows = res.data?.data || [];
      state.meta = res.data?.meta || null;
      renderTable(cfg, rows);
      renderPagination();
    } catch (err) {
      renderTable(cfg, []);
      paginationBox.hidden = true;
      showAlert(window.getApiErrorMessage(err));
    }
  }

  window.addEventListener("hashchange", () => {
    state.page = 1;
    loadSectionData();
  });

  limitSelect.addEventListener("change", () => {
    state.limit = Number(limitSelect.value || 10);
    state.page = 1;
    loadSectionData();
  });

  prevBtn.addEventListener("click", () => {
    if (state.page > 1) {
      state.page -= 1;
      loadSectionData();
    }
  });
  nextBtn.addEventListener("click", () => {
    if (state.meta && state.page < state.meta.total_page) {
      state.page += 1;
      loadSectionData();
    }
  });

  if (accountForm) {
    accountForm.addEventListener("submit", async (e) => {
      e.preventDefault();
      alertBox.hidden = true;
      const payload = {
        username: accountForm.username.value.trim(),
        email: accountForm.email.value.trim(),
        no_telp: accountForm.no_telp.value.trim(),
      };
      const pwd = accountForm.password.value.trim();
      if (pwd) payload.password = pwd;

      try {
        await window.api.put(`/users/${window.currentUser.id}`, payload);
        showAlert("Profil administrator berhasil diperbarui.", "success");
        accountForm.password.value = "";
      } catch (err) {
        showAlert(window.getApiErrorMessage(err));
      }
    });
  }

  loadSectionData();
})();
```

4. frontend/static/js/pages/admin/room-form.js

```js
(() => {
  const main = document.querySelector("[data-mode]");
  const mode = main?.dataset.mode;
  const entityId = main?.dataset.entityId;
  const form = document.querySelector("[data-room-form]");
  const categorySelect = document.getElementById("room-category");
  const alertBox = document.querySelector("[data-form-alert]");
  const alertText = document.querySelector("[data-form-alert-text]");
  const submitBtn = document.querySelector("[data-submit-btn]");

  function showError(msg) {
    alertBox.hidden = false;
    alertText.textContent = msg;
  }

  async function init() {
    try {
      const catRes = await window.api.get("/categories", {
        params: { page: 1, limit: 100 },
      });
      const categories = catRes.data?.data || [];
      categories.forEach((cat) => {
        const opt = document.createElement("option");
        opt.value = cat.id;
        opt.textContent = cat.name;
        categorySelect.appendChild(opt);
      });

      if (mode === "edit" && entityId) {
        const roomRes = await window.api.get(`/rooms/${entityId}`);
        const room = roomRes.data?.data;
        if (room) {
          form.room_number.value = room.room_number;
          form.category_id.value = room.category_id;
          form.room_status.value = room.room_status;
          form.price_per_day.value = room.price_per_day;
          form.thumbnail_url.value = room.thumbnail_url || "";
          form.description.value = room.description || "";
        }
      }
    } catch (err) {
      showError(window.getApiErrorMessage(err));
    }
  }

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    alertBox.hidden = true;
    submitBtn.disabled = true;

    const thumb = form.thumbnail_url.value.trim();
    const payload = {
      room_number: Number(form.room_number.value),
      category_id: form.category_id.value,
      room_status: form.room_status.value,
      price_per_day: Number(form.price_per_day.value),
      thumbnail_url: thumb || null,
      description: form.description.value.trim(),
    };

    try {
      if (mode === "edit" && entityId) {
        await window.api.put(`/rooms/${entityId}`, payload);
      } else {
        await window.api.post("/rooms", payload);
      }
      window.location.assign("/admin#rooms");
    } catch (err) {
      showError(window.getApiErrorMessage(err));
      submitBtn.disabled = false;
    }
  });

  init();
})();
```

5. frontend/static/js/pages/admin/category-form.js

```js
(() => {
  const main = document.querySelector("[data-mode]");
  const mode = main?.dataset.mode;
  const entityId = main?.dataset.entityId;
  const form = document.querySelector("[data-category-form]");
  const alertBox = document.querySelector("[data-form-alert]");
  const alertText = document.querySelector("[data-form-alert-text]");
  const submitBtn = document.querySelector("[data-submit-btn]");

  function showError(msg) {
    alertBox.hidden = false;
    alertText.textContent = msg;
  }

  async function init() {
    if (mode !== "edit" || !entityId) return;
    try {
      const res = await window.api.get(`/categories/${entityId}`);
      const cat = res.data?.data;
      if (cat) {
        form.name.value = cat.name;
        form.description.value = cat.description || "";
      }
    } catch (err) {
      showError(window.getApiErrorMessage(err));
    }
  }

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    alertBox.hidden = true;
    submitBtn.disabled = true;

    const payload = {
      name: form.name.value.trim(),
      description: form.description.value.trim(),
    };

    try {
      if (mode === "edit" && entityId) {
        await window.api.put(`/categories/${entityId}`, payload);
      } else {
        await window.api.post("/categories", payload);
      }
      window.location.assign("/admin#categories");
    } catch (err) {
      showError(window.getApiErrorMessage(err));
      submitBtn.disabled = false;
    }
  });

  init();
})();
```

6. frontend/static/js/pages/admin/user-form.js

```js
(() => {
  const main = document.querySelector("[data-mode]");
  const mode = main?.dataset.mode;
  const entityId = main?.dataset.entityId;
  const form = document.querySelector("[data-user-form]");
  const alertBox = document.querySelector("[data-form-alert]");
  const alertText = document.querySelector("[data-form-alert-text]");
  const submitBtn = document.querySelector("[data-submit-btn]");

  function showError(msg) {
    alertBox.hidden = false;
    alertText.textContent = msg;
  }

  async function init() {
    if (mode !== "edit" || !entityId) return;
    try {
      const res = await window.api.get(`/users/${entityId}`);
      const user = res.data?.data;
      if (user) {
        form.username.value = user.username;
        form.email.value = user.email;
        form.no_telp.value = user.no_telp || "";
        form.role.value = user.role;
      }
    } catch (err) {
      showError(window.getApiErrorMessage(err));
    }
  }

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    alertBox.hidden = true;
    submitBtn.disabled = true;

    try {
      if (mode === "edit" && entityId) {
        const payload = {
          username: form.username.value.trim(),
          email: form.email.value.trim(),
          no_telp: form.no_telp.value.trim(),
          role: form.role.value,
        };
        const pwd = form.password.value.trim();
        if (pwd) payload.password = pwd;
        await window.api.put(`/users/${entityId}`, payload);
      } else {
        const payload = {
          username: form.username.value.trim(),
          email: form.email.value.trim(),
          no_telp: form.no_telp.value.trim(),
          role: form.role.value,
          password: form.password.value,
          confirm_password: form.confirm_password.value,
        };
        if (payload.password !== payload.confirm_password) {
          throw new Error("Konfirmasi kata sandi tidak sama.");
        }
        await window.api.post("/auth/register-admin", payload);
      }
      window.location.assign("/admin#users");
    } catch (err) {
      showError(
        err instanceof Error && !err.response
          ? err.message
          : window.getApiErrorMessage(err),
      );
      submitBtn.disabled = false;
    }
  });

  init();
})();
```

# Fix Bugs (JANGAN ASAL COPAS, DIBACA)

## Fix Admin tidak boleh edit akun User, cuma Delete

Berikut adalah perbaikan pada **backend** dan **frontend** agar **admin tidak dapat mengedit akun `user` biasa** (maupun akun `admin` lain dari menu manajemen pengguna), dan hanya diizinkan untuk **menghapus** akun non-admin.

---

## 1. Perbaikan Backend

### A. `backend/core/models/errors.go`

Tambahkan sentinel error yang membungkus `ErrForbidden` agar `handleError` otomatis mengembalikan HTTP `403 Forbidden`:

```go
	ErrForbidden      = errors.New("you do not have permission to access this resource")
	ErrCannotEditUser = fmt.Errorf("%w: administrator is not allowed to edit user account", ErrForbidden)
```

### B. `backend/core/services/user_service.go` (`UpdateUser`)

Perbarui `UpdateUser` agar menolak jika `admin` mencoba mengedit akun `user` biasa (atau akun `admin` lain selain dirinya sendiri), sementara pengguna tetap bisa mengedit akunnya sendiri (`actor.ID == id`):

```go
func (s *UserService) UpdateUser(id uuid.UUID, actor *dto.UserServiceResponse, data dto.UpdateUserPayload) (*dto.UserServiceResponse, error) {
	current, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if actor.ID != id {
		if actor.Role != "admin" {
			return nil, models.ErrForbidden
		}
		// Admin tidak berhak mengedit akun user biasa (maupun akun admin lain)
		if current.Role == "user" || current.Role == "admin" {
			return nil, models.ErrCannotEditUser
		}
	}

	email := strings.TrimSpace(data.Email)
	if existing, err := s.repo.FindByEmailOrUsername(email); err == nil && existing.ID != id {
		return nil, models.ErrDuplicateValue("email")
	} else if err != nil && !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	username := strings.TrimSpace(data.Username)
	if existing, err := s.repo.FindByEmailOrUsername(username); err == nil && existing.ID != id {
		return nil, models.ErrDuplicateValue("username")
	} else if err != nil && !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	updateEntity := &entities.User{
		Username: username,
		Email:    email,
		NoTelp:   strings.TrimSpace(data.NoTelp),
		Role:     current.Role,
	}

	// Hanya admin yang sedang mengedit staf non-user/non-admin lain yang boleh mengubah role
	if actor.Role == "admin" && actor.ID != id && data.Role != nil && *data.Role != "" {
		updateEntity.Role = *data.Role
	}

	if data.Password != nil && strings.TrimSpace(*data.Password) != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(*data.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		updateEntity.Password = string(hash)
	}

	updated, err := s.repo.Replace(id, updateEntity)
	if err != nil {
		return nil, err
	}
	return maps.UserEntityToDto(updated), nil
}
```

### C. `backend/core/routes/view.go` (Route `/admin/user/:id/edit`)

Lindungi halaman edit pengguna agar langsung me-redirect ke `/admin#users` jika targetnya adalah akun `user` biasa atau `admin` lain:

Tambahkan import `"github.com/google/uuid"` di `backend/core/routes/view.go`, lalu perbarui route `/user/:id/edit`:

```go
			admin.Get("/user/:id/edit", func(c *fiber.Ctx) error {
				id, err := uuid.Parse(c.Params("id"))
				if err != nil {
					return c.Redirect("/admin#users", fiber.StatusSeeOther)
				}

				target, err := userService.GetUser(id)
				if err != nil || target == nil {
					return c.Redirect("/admin#users", fiber.StatusSeeOther)
				}

				actor := handlers.GetUserFromLocals(c)
				if target.Role == "user" || (target.Role == "admin" && (actor == nil || target.ID != actor.ID)) {
					return c.Redirect("/admin#users", fiber.StatusSeeOther)
				}

				data := handlers.RenderData(c, "Edit Pengguna | Admin CheckInly")
				data["FormMode"] = "edit"
				data["EntityID"] = c.Params("id")
				return c.Render(Admin+"/user-form", data, Layout)
			})
```

---

## 2. Perbaikan Frontend

### A. `frontend/static/js/globals.js`

Tambahkan pemetaan pesan `ErrForbidden` / `ErrCannotEditUser` di dalam `window.getApiErrorMessage`:

```js
if (rawMsg.includes("administrator is not allowed to edit user account")) {
  return "Administrator tidak berhak mengedit akun pengguna biasa.";
}
if (status === 403 || rawMsg.includes("permission to access")) {
  return "Anda tidak memiliki izin untuk melakukan tindakan ini.";
}
```

### B. `frontend/static/js/pages/admin/admin.js`

Hilangkan tombol `Edit` untuk akun `user` biasa (hanya tampilkan tombol `Delete`), dan hilangkan tombol `Edit` untuk `admin` lain (karena profil admin sendiri dikelola di tab `#account`):

```js
    users: {
      title: "Daftar Pengguna",
      endpoint: "/users",
      createHref: "/admin/user/new",
      createLabel: "+ Tambah Pengguna",
      columns: ["Username", "Email", "No. Telp", "Peran", "Aksi"],
      renderRow: (u) => {
        const canEdit = u.role === "cashier";
        const canDelete = u.role !== "admin";
        return [
          u.username,
          u.email,
          u.no_telp || "—",
          u.role,
          {
            editHref: canEdit ? `/admin/user/${u.id}/edit` : null,
            deleteEndpoint: canDelete ? `/users/${u.id}` : null,
          },
        ];
      },
    },
```

Dan perbarui `buildActionsCell` di `admin.js` agar baris tanpa aksi menampilkan `"—"`:

```js
function buildActionsCell(actionCfg) {
  const td = document.createElement("td");
  if (!actionCfg.editHref && !actionCfg.deleteEndpoint) {
    td.textContent = "—";
    td.style.color = "var(--muted)";
    return td;
  }

  const wrap = document.createElement("div");
  wrap.className = "table-actions";

  if (actionCfg.editHref) {
    const edit = document.createElement("a");
    edit.className = "button button--secondary";
    edit.href = actionCfg.editHref;
    edit.textContent = "Edit";
    wrap.appendChild(edit);
  }

  if (actionCfg.deleteEndpoint) {
    const del = document.createElement("button");
    del.type = "button";
    del.className = "button button--secondary";
    del.style.color = "var(--danger)";
    del.textContent = "Delete";
    del.addEventListener("click", async () => {
      if (!window.confirm("Yakin ingin menghapus data ini?")) return;
      try {
        await window.api.delete(actionCfg.deleteEndpoint);
        window.showToast("Data berhasil dihapus.");
        loadSectionData();
      } catch (err) {
        showAlert(window.getApiErrorMessage(err));
      }
    });
    wrap.appendChild(del);
  }

  td.appendChild(wrap);
  return td;
}
```

### C. `frontend/static/js/pages/admin/user-form.js`

Tambahkan penjagaan di sisi klien saat mode `edit` apabila halaman tetap terbuka untuk role `user` (atau `admin` lain):

```js
async function init() {
  if (mode !== "edit" || !entityId) return;
  try {
    const res = await window.api.get(`/users/${entityId}`);
    const user = res.data?.data;
    if (user) {
      if (
        user.role === "user" ||
        (user.role === "admin" && user.id !== window.currentUser.id)
      ) {
        showError("Administrator tidak berhak mengedit akun pengguna biasa.");
        form.hidden = true;
        return;
      }
      form.username.value = user.username;
      form.email.value = user.email;
      form.no_telp.value = user.no_telp || "";
      form.role.value = user.role;
    }
  } catch (err) {
    showError(window.getApiErrorMessage(err));
  }
}
```

---

## Ringkasan Hak Akses Setelah Perbaikan

| Aktor     | Target            | Edit (`PUT /api/v1/users/:id`)             | Hapus (`DELETE /api/v1/users/:id`) | UI `/admin#users`            |
| --------- | ----------------- | ------------------------------------------ | ---------------------------------- | ---------------------------- |
| **Admin** | Akun `user` biasa | **Ditolak (`403 Forbidden`)**              | **Boleh (`200 OK`)**               | Hanya tombol **Delete**      |
| **Admin** | Akun `admin` lain | **Ditolak (`403 Forbidden`)**              | **Ditolak (`409 Conflict`)**       | `—` (tanpa aksi)             |
| **Admin** | Dirinya sendiri   | **Boleh** (via `#account` / `/my-account`) | **Ditolak**                        | `—` (kelola di `#account`)   |
| **Admin** | Akun `cashier`    | **Boleh**                                  | **Boleh**                          | Tombol **Edit** & **Delete** |
| **User**  | Dirinya sendiri   | **Boleh** (via `/my-account`)              | **Boleh** (via `/my-account`)      | Tidak bisa akses `/admin`    |

Setelah file diperbarui, jalankan `go build ./...` untuk memastikan tidak ada error kompilasi sebelum mengemas proyek ke `.zip`.

## Toggle Password

Berikut pembaruan untuk menambahkan tombol toggle **show/hide password** menggunakan komponen `.field__control`, `.input--with-action`, dan `.input-action` yang sudah tersedia di `globals.css` (konsisten dengan halaman `/login` dan `/register`), diterapkan di:

- **Edit/Tambah User Admin** (`frontend/view/pages/admin/user-form.html`)
- **Edit Akun Saya (`/my-account`)** (`frontend/view/pages/account/index.html`)
- **Edit Akun Admin (`/admin#account`)** (`frontend/view/pages/admin/index.html`)

---

## 1. Tambahkan Helper di `frontend/static/js/globals.js`

Tambahkan fungsi `window.initPasswordToggles` di bagian akhir IIFE `globals.js` (tidak dipanggil otomatis di `globals.js` agar tidak bentrok dengan listener milik `auth.js` di `/login` dan `/register`):

```js
window.initPasswordToggles = (root = document) => {
  root.querySelectorAll("[data-password-toggle]").forEach((btn) => {
    if (btn.dataset.toggleBound === "true") return;
    btn.dataset.toggleBound = "true";

    btn.addEventListener("click", () => {
      const input = document.getElementById(btn.dataset.passwordToggle);
      if (!input) return;

      const show = input.type === "password";
      input.type = show ? "text" : "password";
      btn.setAttribute("aria-pressed", String(show));
      btn.setAttribute(
        "aria-label",
        show ? "Sembunyikan kata sandi" : "Tampilkan kata sandi",
      );

      const eyeOpen = btn.querySelector("[data-eye-open]");
      const eyeClosed = btn.querySelector("[data-eye-closed]");
      if (eyeOpen) eyeOpen.hidden = show;
      if (eyeClosed) eyeClosed.hidden = !show;
    });
  });
};
```

---

## 2. Perbarui View HTML

### A. `frontend/view/pages/admin/user-form.html`

Ganti bagian input password (dan konfirmasi password) dengan markup berikut:

```html
        <div class="field">
          <label class="field__label" for="usr-password">
            {{ if eq .FormMode "edit" }}Kata Sandi Baru (Opsional){{ else }}Kata Sandi{{ end }}
          </label>
          <div class="field__control">
            <input
              class="input input--with-action"
              id="usr-password"
              name="password"
              type="password"
              autocomplete="new-password"
              placeholder="{{ if eq .FormMode "edit" }}Kosongkan jika tidak ingin mengganti{{ else }}Minimal 8 karakter{{ end }}"
              minlength="8"
              {{ if ne .FormMode "edit" }}required{{ end }}
            />
            <button
              class="input-action"
              type="button"
              data-password-toggle="usr-password"
              aria-label="Tampilkan kata sandi"
              aria-pressed="false"
            >
              <svg data-eye-open viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <path
                  d="M2.75 12s3.25-6 9.25-6 9.25 6 9.25 6-3.25 6-9.25 6-9.25-6-9.25-6Z"
                  stroke="currentColor"
                  stroke-width="1.6"
                />
                <circle cx="12" cy="12" r="2.5" stroke="currentColor" stroke-width="1.6" />
              </svg>
              <svg data-eye-closed viewBox="0 0 24 24" fill="none" aria-hidden="true" hidden>
                <path
                  d="m3 3 18 18M10.6 6.2A9.8 9.8 0 0 1 12 6c6 0 9.25 6 9.25 6a15.8 15.8 0 0 1-3.1 3.7M6.2 6.3C3.9 7.8 2.75 12 2.75 12s3.25 6 9.25 6c1.2 0 2.3-.25 3.3-.65"
                  stroke="currentColor"
                  stroke-width="1.6"
                  stroke-linecap="round"
                />
              </svg>
            </button>
          </div>
        </div>

        {{ if ne .FormMode "edit" }}
        <div class="field">
          <label class="field__label" for="usr-confirm">Konfirmasi Kata Sandi</label>
          <div class="field__control">
            <input
              class="input input--with-action"
              id="usr-confirm"
              name="confirm_password"
              type="password"
              autocomplete="new-password"
              placeholder="Ketik ulang kata sandi"
              minlength="8"
              required
            />
            <button
              class="input-action"
              type="button"
              data-password-toggle="usr-confirm"
              aria-label="Tampilkan konfirmasi kata sandi"
              aria-pressed="false"
            >
              <svg data-eye-open viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <path
                  d="M2.75 12s3.25-6 9.25-6 9.25 6 9.25 6-3.25 6-9.25 6-9.25-6-9.25-6Z"
                  stroke="currentColor"
                  stroke-width="1.6"
                />
                <circle cx="12" cy="12" r="2.5" stroke="currentColor" stroke-width="1.6" />
              </svg>
              <svg data-eye-closed viewBox="0 0 24 24" fill="none" aria-hidden="true" hidden>
                <path
                  d="m3 3 18 18M10.6 6.2A9.8 9.8 0 0 1 12 6c6 0 9.25 6 9.25 6a15.8 15.8 0 0 1-3.1 3.7M6.2 6.3C3.9 7.8 2.75 12 2.75 12s3.25 6 9.25 6c1.2 0 2.3-.25 3.3-.65"
                  stroke="currentColor"
                  stroke-width="1.6"
                  stroke-linecap="round"
                />
              </svg>
            </button>
          </div>
        </div>
        {{ end }}
```

### B. `frontend/view/pages/account/index.html`

Ganti bagian input `#acc-password`:

```html
<div class="field">
  <label class="field__label" for="acc-password"
    >Kata Sandi Baru (Opsional)</label
  >
  <div class="field__control">
    <input
      class="input input--with-action"
      id="acc-password"
      name="password"
      type="password"
      autocomplete="new-password"
      minlength="8"
      placeholder="Kosongkan jika tidak ingin mengganti"
    />
    <button
      class="input-action"
      type="button"
      data-password-toggle="acc-password"
      aria-label="Tampilkan kata sandi"
      aria-pressed="false"
    >
      <svg data-eye-open viewBox="0 0 24 24" fill="none" aria-hidden="true">
        <path
          d="M2.75 12s3.25-6 9.25-6 9.25 6 9.25 6-3.25 6-9.25 6-9.25-6-9.25-6Z"
          stroke="currentColor"
          stroke-width="1.6"
        />
        <circle
          cx="12"
          cy="12"
          r="2.5"
          stroke="currentColor"
          stroke-width="1.6"
        />
      </svg>
      <svg
        data-eye-closed
        viewBox="0 0 24 24"
        fill="none"
        aria-hidden="true"
        hidden
      >
        <path
          d="m3 3 18 18M10.6 6.2A9.8 9.8 0 0 1 12 6c6 0 9.25 6 9.25 6a15.8 15.8 0 0 1-3.1 3.7M6.2 6.3C3.9 7.8 2.75 12 2.75 12s3.25 6 9.25 6c1.2 0 2.3-.25 3.3-.65"
          stroke="currentColor"
          stroke-width="1.6"
          stroke-linecap="round"
        />
      </svg>
    </button>
  </div>
</div>
```

### C. `frontend/view/pages/admin/index.html` (Tab `#account`)

Ganti bagian input `#adm-password`:

```html
<div class="field">
  <label class="field__label" for="adm-password"
    >Kata Sandi Baru (Opsional)</label
  >
  <div class="field__control">
    <input
      class="input input--with-action"
      id="adm-password"
      name="password"
      type="password"
      autocomplete="new-password"
      minlength="8"
      placeholder="Kosongkan jika tidak mengubah kata sandi"
    />
    <button
      class="input-action"
      type="button"
      data-password-toggle="adm-password"
      aria-label="Tampilkan kata sandi"
      aria-pressed="false"
    >
      <svg data-eye-open viewBox="0 0 24 24" fill="none" aria-hidden="true">
        <path
          d="M2.75 12s3.25-6 9.25-6 9.25 6 9.25 6-3.25 6-9.25 6-9.25-6-9.25-6Z"
          stroke="currentColor"
          stroke-width="1.6"
        />
        <circle
          cx="12"
          cy="12"
          r="2.5"
          stroke="currentColor"
          stroke-width="1.6"
        />
      </svg>
      <svg
        data-eye-closed
        viewBox="0 0 24 24"
        fill="none"
        aria-hidden="true"
        hidden
      >
        <path
          d="m3 3 18 18M10.6 6.2A9.8 9.8 0 0 1 12 6c6 0 9.25 6 9.25 6a15.8 15.8 0 0 1-3.1 3.7M6.2 6.3C3.9 7.8 2.75 12 2.75 12s3.25 6 9.25 6c1.2 0 2.3-.25 3.3-.65"
          stroke="currentColor"
          stroke-width="1.6"
          stroke-linecap="round"
        />
      </svg>
    </button>
  </div>
</div>
```

---

## 3. Panggil `window.initPasswordToggles()` di Script Halaman

Tambahkan baris berikut di masing-masing file JS:

1. **`frontend/static/js/pages/admin/user-form.js`** (sebelum `init();`):
   ```js
   if (window.initPasswordToggles) window.initPasswordToggles(form);
   ```
2. **`frontend/static/js/pages/account/account.js`** (sebelum `form.addEventListener(...)`):
   ```js
   if (window.initPasswordToggles) window.initPasswordToggles(form);
   ```
3. **`frontend/static/js/pages/admin/admin.js`** (di dalam `if (accountForm)`):
   ```js
   if (accountForm) {
     if (window.initPasswordToggles) window.initPasswordToggles(accountForm);
     // ... event listener submit
   }
   ```
