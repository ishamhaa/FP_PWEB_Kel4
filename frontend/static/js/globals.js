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
