# SERVICES

Dokumentasi implementasi service di projek ini

## Paradigma

Sama seperti handlers atau repository, paradigmanya oop.

## Code Layout

Kurang lebih sama seperti repository:

1. Nama kelasnya `<nama_table_singular>Service`. Konstruktornya `New<nama_kelas>` semua pascal case. Contoh pada user service, nama kelasnya `UserService`, nama konstruktornya `NewUserService`
2. Buat method konstruktor dan method2nya, sama seperti repository. Contoh pada user service:

```go
func NewUserService(repo *repositories.UserRepo, cfg *configs.Config) *UserService

func (s *UserService) RegisterUser(data dto.RegisterUserPayload) (*dto.UserServiceResponse, error)

func (s *UserService) Login(data dto.LoginPayload) (*dto.UserServiceResponse, string, string, error)

func (s *UserService) Refresh(refreshToken string) (string, string, error)

func (s *UserService) GetUser(id uuid.UUID) (*dto.UserServiceResponse, error)
```

3. Tinggal ikuti flow.

## Flow

> [!NOTE]
> Flow tidak sama setiap tabel. Sesuaikan kebutuhan proses bisnis masing-masing

1. Setiap service yang menerima input data wajib melakukan pengecekan database.
2. Pengecekan yang dapat dilakukan adalah duplicate value terutama untuk field `name`. Contohnya pada user dibutuhkan check duplicate pada field `username` atau `email` karena tidak boleh mendaftar >1 akun dalam 1 username atau email.

```go
// user_service.go
func (s *UserService) RegisterUser(data dto.RegisterUserPayload) (*dto.UserServiceResponse, error) {
	email := strings.TrimSpace(data.Email)
    // cek apakah ada email yang terdaftar di database (db) menggunakan function user_repository.go
	_, err := s.repo.FindByEmailOrUsername(email)
    // tidak ada error berarti email yang dicari ada di db => duplicate value email
	if err == nil {
		return nil, models.ErrDuplicateValue("email")
	}
    // sama seperti email
	username := strings.TrimSpace(data.Username)
	_, err = s.repo.FindByEmailOrUsername(username)
	if err == nil {
		return nil, models.ErrDuplicateValue("username")
	}
    //...
}
```

3. Setelah dicek maka panggil function dari repository

```go
// user_service.go
func (s *UserService) RegisterUser(data dto.RegisterUserPayload) (*dto.UserServiceResponse, error) {
    //...
    // ubah data dari dto menjadi entity
    u := &entities.User{
		Username: username,
		Email:    email,
		Role:     data.Role,
		Password: string(hash),
	}
    // repository untuk masukin data user baru
	err = s.repo.Create(u)
	if err != nil {
		return nil, err
	}
    // kembalikan data yang dimasukkan di database sebagai reponse pada handler.
	return &dto.UserServiceResponse{
		Username: u.Username,
		Email:    u.Email,
		Role:     u.Role,
	}, nil
}
```

Perhatikan wajib mengubah data dari dto ke tipe entity karena database ditetapkan berdasarkan entity, bukan dto. Semua entity sudah ada karena semua tabel sudah dibuat. Tinggal dto saja.
