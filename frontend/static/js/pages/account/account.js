
(() => {
  "use strict";

  const form = document.querySelector("[data-account-form]");
  const alertBox = document.querySelector("[data-account-alert]");
  const alertText = document.querySelector("[data-account-alert-text]");
  const saveBtn = document.querySelector("[data-save-btn]");
  const deleteBtn = document.querySelector("[data-delete-account]");

  if (!form || !window.currentUser?.id) return;

  function showAlert(message, type = "error") {
    alertBox.hidden = false;
    alertBox.className =
      type === "success"
        ? "alert alert--success"
        : "alert alert--error";

    alertText.textContent = message;
  }

  if (window.initPasswordToggles) {
    window.initPasswordToggles(form);
  }

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    alertBox.hidden = true;
    saveBtn.disabled = true;

    const payload = {
      username: form.username.value.trim(),
      email: form.email.value.trim(),
      no_telp: form.no_telp.value.trim(),
    };

    const password = form.password.value.trim();

    if (password) {
      payload.password = password;
    }

    try {
      await window.api.put(
        `/users/${window.currentUser.id}`,
        payload,
      );

      showAlert("Profil berhasil diperbarui.", "success");
      form.password.value = "";
    } catch (error) {
      showAlert(window.getApiErrorMessage(error));
    } finally {
      saveBtn.disabled = false;
    }
  });

  if (deleteBtn) {
    deleteBtn.addEventListener("click", async () => {
      const confirmed = window.confirm(
        "Yakin ingin menghapus akun Anda secara permanen?",
      );

      if (!confirmed) return;

      deleteBtn.disabled = true;

      try {
        await window.api.delete(
          `/users/${window.currentUser.id}`,
        );

        window.location.assign("/login");
      } catch (error) {
        showAlert(window.getApiErrorMessage(error));
        deleteBtn.disabled = false;
      }
    });
  }
})();
