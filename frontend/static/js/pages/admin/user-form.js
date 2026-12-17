(() => {
  const main = document.querySelector("[data-mode]");
  const mode = main?.dataset.mode;
  const entityId = main?.dataset.entityId;
  const form = document.querySelector("[data-user-form]");
  const alertBox = document.querySelector("[data-form-alert]");
  const alertText = document.querySelector("[data-form-alert-text]");
  const submitBtn = document.querySelector("[data-submit-btn]");

  function showError(msg) {
    alertBox.hidden = false;
    alertText.textContent = msg;
  }

  if (window.initPasswordToggles) window.initPasswordToggles(form);

  async function init() {
    if (mode !== "edit" || !entityId) return;
    try {
      const res = await window.api.get(`/users/${entityId}`);
      const user = res.data?.data;
      if (user) {
        if (
          user.role === "user" ||
          (user.role === "admin" && user.id !== window.currentUser.id)
        ) {
          showError("Administrator tidak berhak mengedit akun pengguna biasa.");
          form.hidden = true;
          return;
        }
        form.username.value = user.username;
        form.email.value = user.email;
        form.no_telp.value = user.no_telp || "";
        form.role.value = user.role;
      }
    } catch (err) {
      showError(window.getApiErrorMessage(err));
    }
  }

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    alertBox.hidden = true;
    submitBtn.disabled = true;

    try {
      if (mode === "edit" && entityId) {
        const payload = {
          username: form.username.value.trim(),
          email: form.email.value.trim(),
          no_telp: form.no_telp.value.trim(),
          role: form.role.value,
        };
        const pwd = form.password.value.trim();
        if (pwd) payload.password = pwd;
        await window.api.put(`/users/${entityId}`, payload);
      } else {
        const payload = {
          username: form.username.value.trim(),
          email: form.email.value.trim(),
          no_telp: form.no_telp.value.trim(),
          role: form.role.value,
          password: form.password.value,
          confirm_password: form.confirm_password.value,
        };
        if (payload.password !== payload.confirm_password) {
          throw new Error("Konfirmasi kata sandi tidak sama.");
        }
        await window.api.post("/auth/register-admin", payload);
      }
      window.location.assign("/admin#users");
    } catch (err) {
      showError(
        err instanceof Error && !err.response
          ? err.message
          : window.getApiErrorMessage(err),
      );
      submitBtn.disabled = false;
    }
  });

  init();
})();
