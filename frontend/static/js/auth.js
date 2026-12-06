(() => {
  "use strict";

  document.querySelectorAll("[data-password-toggle]").forEach((button) => {
    button.addEventListener("click", () => {
      const inputId = button.dataset.passwordToggle;
      const input = document.getElementById(inputId);

      if (!(input instanceof HTMLInputElement)) return;

      const shouldShow = input.type === "password";
      input.type = shouldShow ? "text" : "password";
      button.setAttribute("aria-pressed", String(shouldShow));
      button.setAttribute(
        "aria-label",
        shouldShow ? "Sembunyikan password" : "Tampilkan password",
      );

      const eyeOpen = button.querySelector("[data-eye-open]");
      const eyeClosed = button.querySelector("[data-eye-closed]");
      eyeOpen?.classList.toggle("hidden", shouldShow);
      eyeClosed?.classList.toggle("hidden", !shouldShow);
    });
  });

  const registerForm = document.querySelector("[data-register-form]");
  if (registerForm instanceof HTMLFormElement) {
    const password = registerForm.querySelector("#password");
    const confirmation = registerForm.querySelector("[data-confirm-password]");
    const errorMessage = registerForm.querySelector("[data-password-error]");

    if (
      password instanceof HTMLInputElement &&
      confirmation instanceof HTMLInputElement &&
      errorMessage instanceof HTMLElement
    ) {
      const validateConfirmation = () => {
        const hasValue = confirmation.value.length > 0;
        const matches = password.value === confirmation.value;

        confirmation.setCustomValidity(
          hasValue && !matches ? "Password tidak sama." : "",
        );
        errorMessage.classList.toggle("hidden", !hasValue || matches);
        return !hasValue || matches;
      };

      password.addEventListener("input", validateConfirmation);
      confirmation.addEventListener("input", validateConfirmation);
      registerForm.addEventListener("submit", (event) => {
        if (!validateConfirmation()) {
          event.preventDefault();
          confirmation.reportValidity();
        }
      });
    }
  }

  const loginForm = document.querySelector("[data-login-form]");

  if (loginForm instanceof HTMLFormElement) {
    const errorContainer = loginForm.querySelector("[data-login-error]");
    const errorMessage = loginForm.querySelector("[data-login-error-message]");
    const submitButton = loginForm.querySelector('button[type="submit"]');

    const showError = (message) => {
      if (!(errorContainer instanceof HTMLElement)) return;
      if (!(errorMessage instanceof HTMLElement)) return;

      errorMessage.textContent = message;
      errorContainer.classList.remove("hidden");
    };

    const hideError = () => {
      errorContainer?.classList.add("hidden");
    };

    loginForm.addEventListener("submit", async (e) => {
      e.preventDefault();
      hideError();

      const formData = new FormData(loginForm);

      const payload = {
        identity: formData.get("identity"),
        password: formData.get("password"),
      };

      if (submitButton instanceof HTMLButtonElement) {
        submitButton.disabled = true;
        submitButton.classList.add("opacity-60", "cursor-not-allowed");
      }

      try {
        const resp = await window.api.post("/auth/login", payload);
        const redirectURL = resp.data.data.redirect_url;
        window.location.assign(redirectURL);
      } catch (err) {
        const response = err.response?.data;

        showError(response?.message);
      } finally {
        if (submitButton instanceof HTMLButtonElement) {
          submitButton.disabled = false;
          submitButton.classList.remove("opacity-60", "cursor-not-allowed");
        }
      }
    });
  }

  document.addEventListener("click", async (e) => {
    const target = e.target;
    if (!(target instanceof Element)) return;

    const logoutBtn = target.closest("[btn-logout]");
    if (!logoutBtn) return;

    e.preventDefault();

    try {
      const res = await window.api.post("/auth/logout");
      console.log("Logout success:", res?.data);
      window.location.assign("/login");
    } catch (err) {
      console.error("Logout failed:", err?.response?.data || err);
    }
  });
})();
