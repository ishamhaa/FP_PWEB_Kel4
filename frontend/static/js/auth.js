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
  loginForm.addEventListener("click", async (e) => {
    e.preventDefault();

    const formData = new FormData(loginForm);

    try {
      const resp = await window.api.post("/auth/login", {
        email: formData.get("email"),
        password: formData.get("password"),
      });

      console.log(resp.data);
    } catch (err) {
      console.error(err.response?.data ?? err.message);
    }
  });
})();
