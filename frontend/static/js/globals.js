(() => {
  if (!window.axios) {
    console.error("Axios belum berhasil dimuat");
    return;
  }

  const csrfToken = document
    .querySelector('meta[name="csrf-token"]')
    ?.getAttribute("content");

  const api = window.axios.create({
    baseURL: "/api/v1",
    timeout: 10000,
    withCredentials: true,
    headers: {
      Accept: "application/json",
      "X-CSRF-Token": csrfToken,
    },
  });

  // Instance khusus untuk refresh token.
  // Tidak menggunakan interceptor api agar tidak terjadi infinite loop.
  const refreshApi = window.axios.create({
    baseURL: "/api/v1",
    timeout: 10000,
    withCredentials: true,
    headers: {
      Accept: "application/json",
      "X-CSRF-Token": csrfToken,
    },
  });

  let isRefreshing = false;
  let failedQueue = [];

  const processQueue = (error) => {
    failedQueue.forEach((promise) => {
      if (error) {
        promise.reject(error);
      } else {
        promise.resolve();
      }
    });

    failedQueue = [];
  };

  api.interceptors.response.use(
    (response) => response,

    async (error) => {
      const originalRequest = error.config;

      if (
        error.response?.status !== 401 ||
        !originalRequest ||
        originalRequest._retry ||
        originalRequest.url?.includes("/auth/refresh") ||
        originalRequest.url?.includes("/auth/login")
      ) {
        return Promise.reject(error);
      }

      // Tandai request agar tidak diulang terus-menerus.
      originalRequest._retry = true;

      // Jika refresh sedang berlangsung, antrekan request.
      if (isRefreshing) {
        return new Promise((resolve, reject) => {
          failedQueue.push({ resolve, reject });
        }).then(() => api(originalRequest));
      }

      isRefreshing = true;

      try {
        await refreshApi.post("/auth/refresh");

        // Refresh berhasil, lanjutkan request yang gagal.
        processQueue(null);

        return api(originalRequest);
      } catch (refreshError) {
        processQueue(refreshError);

        // Refresh gagal, sesi sudah tidak bisa dipulihkan.
        window.location.href = "/login";

        return Promise.reject(refreshError);
      } finally {
        isRefreshing = false;
      }
    },
  );

  window.api = api;
})();
