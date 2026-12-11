/**
 * globals.js — dimuat di semua halaman (layouts/main.html).
 *
 * Menyediakan:
 *  - window.api               : instance axios (baseURL /api/v1, cookie ikut terkirim)
 *  - window.getApiErrorMessage: mengubah error axios menjadi pesan bahasa Indonesia
 *  - window.showToast         : notifikasi singkat
 *  - window.currentUser       : data user dari atribut data-* pada <body>
 */
(() => {
  "use strict";

  /* ---------- Data user dari server (handlers.RenderData) ---------- */
  const ds = document.body.dataset;
  window.currentUser = Object.freeze({
    isAuthed: ds.isAuthed === "true",
    id: ds.userId || "",
    username: ds.username || "",
    email: ds.email || "",
    phone: ds.phoneNum || "",
    role: ds.role || "",
  });

  /* ---------- Toast ---------- */
  let toastTimer = 0;
  window.showToast = (message, type = "info") => {
    document.querySelector(".toast")?.remove();
    clearTimeout(toastTimer);
    const toast = document.createElement("div");
    toast.className = type === "error" ? "toast toast--error" : "toast";
    toast.setAttribute("role", type === "error" ? "alert" : "status");
    toast.textContent = message;
    document.body.append(toast);
    toastTimer = setTimeout(() => toast.remove(), 4000);
  };

  /* ---------- Pesan error API -> bahasa Indonesia ---------- */
  const FIELD_LABEL = {
    Identity: "Username/email",
    Password: "Kata sandi",
    ConfirmPassword: "Konfirmasi kata sandi",
    Username: "Username",
    Email: "Email",
    NoTelp: "Nomor telepon",
  };
  const KNOWN_MESSAGE = {
    "wrong identity or password": "Username/email atau kata sandi salah.",
    "require login": "Sesi Anda telah berakhir. Silakan masuk kembali.",
    "token specified is not valid":
      "Sesi Anda telah berakhir. Silakan masuk kembali.",
    "require admin access": "Halaman ini khusus administrator.",
    "require user access": "Fitur ini khusus akun tamu.",
    "password and confirm password mismatch":
      "Konfirmasi kata sandi tidak sama.",
    "data not found": "Data tidak ditemukan.",
    "internal server error happened":
      "Terjadi kendala di server. Coba beberapa saat lagi.",
    "Invalid body request": "Format data yang dikirim tidak valid.",
  };

  const translateValidation = (part) => {
    const p = part.trim();
    let m = p.match(/^(\w+) is required$/);
    if (m) return `${FIELD_LABEL[m[1]] || m[1]} wajib diisi`;
    m = p.match(/^(\w+) must be at least (\d+) characters$/);
    if (m) return `${FIELD_LABEL[m[1]] || m[1]} minimal ${m[2]} karakter`;
    m = p.match(/^(\w+) must be at most (\d+) characters$/);
    if (m) return `${FIELD_LABEL[m[1]] || m[1]} maksimal ${m[2]} karakter`;
    m = p.match(/^(\w+) is invalid$/);
    if (m) return `${FIELD_LABEL[m[1]] || m[1]} tidak valid`;
    return null;
  };

  window.getApiErrorMessage = (
    error,
    fallback = "Terjadi kesalahan. Coba lagi.",
  ) => {
    if (!error?.response) {
      if (error?.code === "ECONNABORTED")
        return "Server terlalu lama merespons. Coba lagi.";
      return "Tidak dapat terhubung ke server. Periksa koneksi Anda lalu coba lagi.";
    }
    const message = error.response.data?.message;
    if (typeof message !== "string" || !message) return fallback;
    if (KNOWN_MESSAGE[message]) return KNOWN_MESSAGE[message];
    if (message.startsWith("duplicate value"))
      return "Username atau email sudah terdaftar.";
    const parts = message.split(",").map(translateValidation);
    if (parts.every(Boolean)) {
      const text = parts.join(", ");
      return text.charAt(0).toUpperCase() + text.slice(1) + ".";
    }
    return message;
  };

  /* ---------- Axios ---------- */
  if (!window.axios) {
    console.error("[globals] Axios belum berhasil dimuat dari CDN.");
    return;
  }

  // Meta csrf bisa kosong jika middleware CSRF belum aktif; jangan kirim header kosong.
  const csrfRaw =
    document
      .querySelector('meta[name="csrf-token"]')
      ?.getAttribute("content")
      ?.trim() || "";
  const csrfToken = csrfRaw && !/^<.*>$/.test(csrfRaw) ? csrfRaw : "";

  const baseConfig = {
    baseURL: "/api/v1",
    timeout: 10000,
    withCredentials: true,
    headers: { Accept: "application/json" },
  };
  if (csrfToken) baseConfig.headers["X-CSRF-Token"] = csrfToken;

  const api = window.axios.create(baseConfig);
  // Instance terpisah untuk refresh agar tidak terkena interceptor (hindari loop).
  const refreshApi = window.axios.create(baseConfig);

  // Endpoint yang 401-nya bukan karena access token kedaluwarsa.
  const NO_REFRESH = ["/auth/login", "/auth/register", "/auth/refresh"];

  let isRefreshing = false;
  let queue = [];
  const flushQueue = (error) => {
    queue.forEach(({ resolve, reject }) => (error ? reject(error) : resolve()));
    queue = [];
  };

  api.interceptors.response.use(
    (response) => response,
    async (error) => {
      const original = error.config;
      const skip =
        error.response?.status !== 401 ||
        !original ||
        original._retry ||
        NO_REFRESH.some((url) => original.url?.includes(url));
      if (skip) return Promise.reject(error);

      original._retry = true;

      if (isRefreshing) {
        return new Promise((resolve, reject) =>
          queue.push({ resolve, reject }),
        ).then(() => api(original));
      }

      isRefreshing = true;
      try {
        await refreshApi.post("/auth/refresh");
        flushQueue(null);
        return api(original);
      } catch (refreshError) {
        flushQueue(refreshError);
        if (window.location.pathname !== "/login")
          window.location.assign("/login");
        return Promise.reject(refreshError);
      } finally {
        isRefreshing = false;
      }
    },
  );

  window.api = api;
})();
