/**
 * auth.js — logic /login dan /register (view/pages/auth/*.html).
 *
 * LOGIN    : POST /api/v1/auth/login  { identity, password }
 *            → selalu redirect ke response.data.data.redirect_url
 *              (backend: admin → "/admin", lainnya → "/").
 * REGISTER : POST /api/v1/auth/register { username, email, no_telp, password, confirm_password }
 *            → lalu login otomatis dan redirect ke redirect_url yang sama.
 */
(() => {
  "use strict";

  /* ---------- Toggle tampilkan kata sandi ---------- */
  document.querySelectorAll("[data-password-toggle]").forEach((button) => {
    button.addEventListener("click", () => {
      const input = document.getElementById(button.dataset.passwordToggle);
      if (!(input instanceof HTMLInputElement)) return;
      const show = input.type === "password";
      input.type = show ? "text" : "password";
      button.setAttribute("aria-pressed", String(show));
      button.setAttribute(
        "aria-label",
        show ? "Sembunyikan kata sandi" : "Tampilkan kata sandi",
      );
      button.querySelector("[data-eye-open]")?.toggleAttribute("hidden", show);
      button
        .querySelector("[data-eye-closed]")
        ?.toggleAttribute("hidden", !show);
    });
  });

  /* ---------- Helper form ---------- */
  const fieldMessage = (input, form) => {
    const label = input.dataset.label || input.name;
    const v = input.validity;
    if (input.type === "checkbox" && v.valueMissing)
      return "Anda perlu menyetujui syarat & ketentuan.";
    if (v.valueMissing) return `${label} wajib diisi.`;
    if (v.typeMismatch && input.type === "email")
      return "Format email belum benar.";
    if (v.tooShort) return `${label} minimal ${input.minLength} karakter.`;
    if (v.tooLong) return `${label} maksimal ${input.maxLength} karakter.`;
    if (v.patternMismatch) return `${label} hanya angka (8–16 digit).`;
    if (input.dataset.match) {
      const other = form.querySelector(`[name="${input.dataset.match}"]`);
      if (other && other.value !== input.value)
        return "Konfirmasi kata sandi tidak sama.";
    }
    return "";
  };

  const setFieldError = (input, message) => {
    const error = document.getElementById(`${input.id || input.name}-error`);
    input.setAttribute("aria-invalid", message ? "true" : "false");
    if (error) {
      error.textContent = message;
      error.hidden = !message;
    }
  };

  const validate = (form) => {
    let firstInvalid = null;
    form.querySelectorAll("input[name]").forEach((input) => {
      const message = fieldMessage(input, form);
      setFieldError(input, message);
      if (message && !firstInvalid) firstInvalid = input;
    });
    firstInvalid?.focus();
    return !firstInvalid;
  };

  const clearOnInput = (form) => {
    form.addEventListener("input", (event) => {
      const input = event.target;
      if (
        input instanceof HTMLInputElement &&
        input.getAttribute("aria-invalid") === "true"
      ) {
        setFieldError(input, fieldMessage(input, form));
      }
    });
  };

  const alertBox = (form) => {
    const box = form.querySelector("[data-form-alert]");
    const text = form.querySelector("[data-form-alert-text]");
    return {
      show(message, type = "error") {
        if (!box || !text) return;
        box.className = `alert alert--${type}`;
        text.textContent = message;
        box.hidden = false;
      },
      hide() {
        if (box) box.hidden = true;
      },
    };
  };

  const setLoading = (form, loading, label) => {
    const button = form.querySelector('button[type="submit"]');
    if (!(button instanceof HTMLButtonElement)) return;
    button.disabled = loading;
    button.classList.toggle("is-loading", loading);
    const labelEl = button.querySelector("[data-button-label]");
    if (labelEl && label) labelEl.textContent = label;
  };

  const ensureApi = (alert) => {
    if (window.api) return true;
    alert.show(
      "Layanan belum siap. Periksa koneksi internet lalu muat ulang halaman.",
    );
    return false;
  };

  /** Login lalu SELALU ikuti redirect_url dari backend. */
  const loginAndRedirect = async (identity, password) => {
    const response = await window.api.post("/auth/login", {
      identity,
      password,
    });
    const redirectURL = response.data?.data?.redirect_url;
    window.location.assign(redirectURL || "/");
  };

  /* ---------- LOGIN ---------- */
  const loginForm = document.querySelector("[data-login-form]");
  if (loginForm instanceof HTMLFormElement) {
    const alert = alertBox(loginForm);
    clearOnInput(loginForm);

    loginForm.addEventListener("submit", async (event) => {
      event.preventDefault();
      alert.hide();
      if (!validate(loginForm) || !ensureApi(alert)) return;

      const data = new FormData(loginForm);
      setLoading(loginForm, true, "Memproses…");
      try {
        await loginAndRedirect(
          String(data.get("identity")).trim(),
          String(data.get("password")),
        );
        // Biarkan tombol tetap loading selama browser berpindah halaman.
      } catch (error) {
        alert.show(window.getApiErrorMessage(error, "Gagal masuk. Coba lagi."));
        setLoading(loginForm, false, "Masuk");
      }
    });
  }

  /* ---------- REGISTER ---------- */
  const registerForm = document.querySelector("[data-register-form]");
  if (registerForm instanceof HTMLFormElement) {
    const alert = alertBox(registerForm);
    clearOnInput(registerForm);

    registerForm.addEventListener("submit", async (event) => {
      event.preventDefault();
      alert.hide();
      if (!validate(registerForm) || !ensureApi(alert)) return;

      const data = new FormData(registerForm);
      const payload = {
        username: String(data.get("username")).trim(),
        email: String(data.get("email")).trim(),
        no_telp: String(data.get("no_telp")).trim(),
        password: String(data.get("password")),
        confirm_password: String(data.get("confirm_password")),
      };

      setLoading(registerForm, true, "Membuat akun…");
      try {
        await window.api.post("/auth/register", payload);
      } catch (error) {
        alert.show(
          window.getApiErrorMessage(error, "Gagal membuat akun. Coba lagi."),
        );
        setLoading(registerForm, false, "Buat akun");
        return;
      }

      alert.show("Akun berhasil dibuat. Sedang memasukkan Anda…", "success");
      try {
        await loginAndRedirect(payload.username, payload.password);
      } catch {
        // Akun sudah dibuat; jika login otomatis gagal, arahkan ke halaman masuk.
        window.location.assign("/login");
      }
    });
  }
})();
