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
    if (rawMsg.includes("administrator is not allowed to edit user account")) {
      return "Administrator tidak berhak mengedit akun pengguna biasa.";
    }
    if (status === 403 || rawMsg.includes("permission to access")) {
      return "Anda tidak memiliki izin untuk melakukan tindakan ini.";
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
