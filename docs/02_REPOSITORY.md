# REPOSITORY

Dokumentasi implementasi repository di projek ini.

> [!NOTE]
> This was AI generated

## Paradigma

Sama seperti handlers atau services, paradigmanya oop.

## Kontrak

Perhatikan bahwa setiap operasi pada repository wajib menjaga konsistensi data sesuai kontrak response:

1. **Create**: Menerima pointer struct entity (`*entities.<NamaEntity>`). GORM akan otomatis mengisi field hasil generate database (`ID`, `CreatedAt`, `UpdatedAt`) langsung ke pointer tersebut.
2. **Read (All / List)**: Wajib mengembalikan slice entity, total seluruh baris (`int64`), dan `error`. Total baris digunakan untuk menyusun `meta` pagination.
3. **Read (Single / By ID / Unique Field)**: Mengembalikan pointer entity (`*entities.<NamaEntity>`) dan `error`. Jika record tidak ditemukan (`gorm.ErrRecordNotFound`), wajib dikonversi menjadi `models.ErrNotFound`.
4. **Update & Delete**: Wajib menggunakan `Clauses(clause.Returning{})` agar mengembalikan data terbaru setelah diupdate atau data terakhir sebelum dihapus, serta mengecek `RowsAffected == 0` untuk mengembalikan `models.ErrNotFound`.

## Code Layout

Semua file repository diletakkan di [repositories/](../backend/core/repositories/) dengan format nama file `<nama_table_singular>_repository.go` (contoh: `user_repository.go`).

1. Nama kelasnya `<nama_table_singular>Repo`. Konstruktornya `New<nama_kelas>` semua pascal case. Contoh pada user repository, nama kelasnya `UserRepo`, nama konstruktornya `NewUserRepo`.
2. Buat struct penyimpan `*gorm.DB`, method konstruktor, dan method CRUD-nya. Contoh pada user repository:

```go
type UserRepo struct {
  db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo

func (r *UserRepo) Create(u *entities.User) error

func (r *UserRepo) FindAll(limit, page int) ([]entities.User, int64, error)

func (r *UserRepo) FindByID(id uuid.UUID) (*entities.User, error)

func (r *UserRepo) FindByEmailOrUsername(identity string) (*entities.User, error)

func (r *UserRepo) Replace(id uuid.UUID, data *entities.User) (*entities.User, error)

func (r *UserRepo) Delete(id uuid.UUID) (*entities.User, error)
```

3. Tinggal ikuti flow.

## Flow

> [!NOTE]
> Query spesifik (seperti `FindByEmailOrUsername`) disesuaikan dengan kebutuhan pengecekan masing-masing tabel di layer service.

1. **Create**: Passing pointer entity ke `r.db.Create(...)` agar nilai hasil insert langsung ter-update pada struct pemanggil.

```go
// user_repository.go
func (r *UserRepo) Create(u *entities.User) error {
  return r.db.Create(u).Error
}

```

2. **Read All (Pagination)**: Hitung total seluruh baris dengan `Count(&total)` terlebih dahulu, lalu ambil data sesuai `Limit` dan `Offset` menggunakan `utils.GetOffset(limit, page)`.

```go
// user_repository.go
func (r *UserRepo) FindAll(limit, page int) ([]entities.User, int64, error) {
  users := []entities.User{}
  var total int64
  err := r.db.Model(&entities.User{}).Count(&total).Error
  if err != nil {
    return nil, 0, err
  }

  err = r.db.Order("id DESC").Limit(limit).Offset(utils.GetOffset(limit, page)).Find(&users).Error
  if err != nil {
    return nil, 0, err
  }
  return users, total, nil
}

```

3. **Read Single Data**: Tangkap `gorm.ErrRecordNotFound` dan ubah menjadi `models.ErrNotFound`.

```go
// user_repository.go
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

```

4. **Update & Delete**: Gunakan `Clauses(clause.Returning{})` untuk mengembalikan state data terbaru/terakhir, dan cek `resp.RowsAffected == 0` untuk mengembalikan `models.ErrNotFound`.

```go
// user_repository.go
func (r *UserRepo) Replace(id uuid.UUID, data *entities.User) (*entities.User, error) {
  var user entities.User
  resp := r.db.Model(&user).Clauses(clause.Returning{}).Where("id = ?", id).Updates(data)
  err := resp.Error
  if err != nil {
    return nil, err
  }
  if resp.RowsAffected == 0 {
    return nil, models.ErrNotFound
  }
  return &user, nil
}

func (r *UserRepo) Delete(id uuid.UUID) (*entities.User, error) {
  var user entities.User
  resp := r.db.Clauses(clause.Returning{}).Delete(&user, id)
  if resp.Error != nil {
    return nil, resp.Error
  }
  if resp.RowsAffected == 0 {
    return nil, models.ErrNotFound
  }
  return &user, nil
}

```

Perhatikan bahwa repository **tidak boleh** menerima atau mengembalikan DTO maupun HTTP status code. Semua parameter dan return value wajib menggunakan tipe data primitive (`uuid.UUID`, `int`, `string`) atau struct dari `entities`.
