# API Docs

Projek ini memiliki playground api di [api.html](../../frontend/view/playground/api.html) dan dirender pada `/api-playground`. Perhatikan bahwa API berjalan pada `/api/v1` diikuti nama endpointnya

## General Response Body

Aplikasi mengirim response dalam 2 bentuk:

### Success

```json
{
    "success": true,
    "status": 200,
    "message": "fetched rooms successfully",
    "data": { ... }, // diisi data custom
    "meta": {
        "limit": 1,
        "page": 1,
        "total_row": 7,
        "query": { ... }, // diisi data query param
        "total_page": 7
    }
}
```

### Error

```json
{
  "success": false,
  "status": 401,
  "message": "require login"
}
```

## Daftar API Endpoint

### 1. Autentikasi

<!-- TODO -->


### 2. Kategori Kamar

Semua endpoint di bawah path `/api/v1/categories`.

#### GET /categories

Melihat semua kategori kamar. **Publik**, tidak perlu login.

Response:
```json
{
  "success": true,
  "status": 200,
  "message": "fetched categories successfully",
  "data": [
    {
      "id": "0080841c-2594-4908-9205-b30d4c707f74",
      "name": "Deluxe Room",
      "description": "Kamar dengan ruang lebih luas..."
    }
  ],
  "meta": { "limit": 10, "page": 1, "total_row": 3, "total_page": 1 }
}
```

#### GET /categories/:id

Melihat satu kategori berdasarkan ID. **Publik**, tidak perlu login.

#### POST /categories

Membuat kategori baru. **Khusus admin** (butuh login sebagai admin).

Request body:
```json
{
  "name": "Family Room",
  "description": "Kamar luas untuk keluarga."
}
```

Response sukses: `201 Created`.

Error yang mungkin muncul:
- `422 Unprocessable Entity` — `name` kosong.
- `409 Conflict` — nama kategori sudah dipakai kategori lain.

#### PUT /categories/:id

Mengubah data kategori. **Khusus admin**. Body sama seperti `POST`. Response sukses: `200 OK`.

#### DELETE /categories/:id

Menghapus kategori. **Khusus admin**. Response sukses: `200 OK`.

Error:
- `409 Conflict` — kategori masih dipakai oleh salah satu kamar (tidak bisa dihapus selama masih ada `room` dengan `category_id` itu).
