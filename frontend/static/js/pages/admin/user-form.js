(() => {
  "use strict";

  const main = document.querySelector("[data-mode]");
  const form = document.querySelector("[data-user-form]");
  const alertBox = document.querySelector("[data-form-alert]");
  const alertText = document.querySelector("[data-form-alert-text]");
  const submitBtn = document.querySelector("[data-submit-btn]");

  if (!main || !form || !alertBox || !alertText || !submitBtn) return;

  const mode = main.dataset.mode;
  const entityId = main.dataset.entityId;

  const showError = (message) => {
    alertText.textContent = message;
    alertBox.hidden = !message;
  };

  const getErrorMessage = (error) => {
    return (
      error.response?.data?.message ||
      error.message ||
      "Terjadi kesalahan. Silakan coba lagi."
    );
  };

  const initEditForm = async () => {
    if (mode !== "edit" || !entityId) return;

    try {
      const response = await window.api.get(`/users/${entityId}`);
      const user = response.data?.data;

      if (!user) {
        throw new Error("Data pengguna tidak ditemukan.");
      }

      form.elements.username.value = user.username || "";
      form.elements.email.value = user.email || "";
      form.elements.no_telp.value = user.no_telp || "";

      const roleField = document.querySelector("[data-role-field]");
      const currentRoleField = document.querySelector(
        "[data-current-role-field]",
      );
      const currentRole = document.querySelector("[data-current-role]");

      if (roleField) roleField.hidden = true;

      if (currentRoleField && currentRole) {
        currentRole.textContent = user.role || "-";
        currentRoleField.hidden = false;
      }
    } catch (error) {
      showError(getErrorMessage(error));
      form.hidden = true;
    }
  };

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    showError("");

    submitBtn.disabled = true;

    const username = form.elements.username.value.trim();
    const email = form.elements.email.value.trim();
    const noTelp = form.elements.no_telp.value.trim();
    const password = form.elements.password.value;

    try {
      if (mode === "edit") {
        const payload = {
          username,
          email,
          no_telp: noTelp,
        };

        if (password) {
          payload.password = password;
        }

        await window.api.put(`/users/${entityId}`, payload);
      } else {
        const confirmPassword = form.elements.confirm_password.value;

        if (password !== confirmPassword) {
          throw new Error("Konfirmasi kata sandi tidak sama.");
        }

        const payload = {
          username,
          email,
          no_telp: noTelp,
          role: form.elements.role.value,
          password,
          confirm_password: confirmPassword,
        };

        await window.api.post("/auth/register-admin", payload);
      }

      window.location.assign("/admin#users");
    } catch (error) {
      showError(getErrorMessage(error));
      submitBtn.disabled = false;
    }
  });

  initEditForm();
})();