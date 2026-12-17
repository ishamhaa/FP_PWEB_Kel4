(() => {
  const form = document.querySelector("[data-account-form]");
  const alertBox = document.querySelector("[data-account-alert]");
  const alertText = document.querySelector("[data-account-alert-text]");
  const saveBtn = document.querySelector("[data-save-btn]");
  const deleteBtn = document.querySelector("[data-delete-account]");

  function showAlert(msg, type = "error") {
    alertBox.hidden = false;
    alertBox.className = `alert ${type === "success" ? "alert--success" : "alert--error"}`;
    alertText.textContent = msg;
  }

  if (window.initPasswordToggles) window.initPasswordToggles(form);

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    alertBox.hidden = true;
    saveBtn.disabled = true;

    const payload = {
      username: form.username.value.trim(),
      email: form.email.value.trim(),
      no_telp: form.no_telp.value.trim(),
    };
    const pwd = form.password.value.trim();
    if (pwd) payload.password = pwd;

    try {
      await window.api.put(`/users/${window.currentUser.id}`, payload);
      showAlert("Profil berhasil diperbarui.", "success");
      form.password.value = "";
    } catch (err) {
      showAlert(window.getApiErrorMessage(err));
    } finally {
      saveBtn.disabled = false;
    }
  });

  if (deleteBtn) {
    deleteBtn.addEventListener("click", async () => {
      if (!window.confirm("Yakin ingin menghapus akun Anda secara permanen?"))
        return;
      try {
        await window.api.delete(`/users/${window.currentUser.id}`);
        window.location.assign("/login");
      } catch (err) {
        showAlert(window.getApiErrorMessage(err));
      }
    });
  }
})();
