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
