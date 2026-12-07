# Tailwind And Axios

Dokumentasi implementasi tailwind dan axios.

## Import CDN Tailwind dan Axios

Dilakukan di [main.html](../frontend/view/layouts/main.html)

Untuk tailwind bisa langsung dipakai pada class html.

## Implementasi Axios

Axios disetup di [globals.js](../frontend/static/js/globals.js).

```js
(() => {
  if (!window.axios) {
    console.error("Axios belum berhasil dimuat");
    return;
  }

  const csrfToken = document
    .querySelector('meta[name="csrf-token"]')
    ?.getAttribute("content");

  window.api = window.axios.create({
    baseURL: "/api/v1",
    timeout: 10000,
    withCredentials: true,
    headers: {
      Accept: "applications/json",
      "X-CSRF-Token": csrfToken,
    },
  });
})();
```

Lalu penggunaannya seperti ini:

```js
//...
try {
  const resp = await window.api.post("/auth/login", payload); // payload adalah isi data jsonnya. Kalo login adalah "identity" dan "password"
  const redirectURL = resp.data.data.redirect_url; // hasil data responsenya di resp.data.data
  window.location.assign(redirectURL); // redirect setelah login, admin ke /admin, user biasa ke /
} catch (err) {
  const response = err.response?.data; // ambil message error
  showError(response?.message); // set error message ui.
} finally {
  if (submitButton instanceof HTMLButtonElement) {
    submitButton.disabled = false;
    submitButton.classList.remove("opacity-60", "cursor-not-allowed");
  }
}
//...
```
