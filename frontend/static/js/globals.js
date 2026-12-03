(() => {
  if (!window.axios) {
    console.error("Axios belum berhasil dimuat");
    return;
  }

  window.api = window.axios.create({
    baseURL: "/api/v1",
    timeout: 10000,
    withCredentials: true,
    headers: {
      Accept: "applications/json",
    },
  });
})();
