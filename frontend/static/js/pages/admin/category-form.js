(() => {
  const main = document.querySelector("[data-mode]");
  const mode = main?.dataset.mode;
  const entityId = main?.dataset.entityId;
  const form = document.querySelector("[data-category-form]");
  const alertBox = document.querySelector("[data-form-alert]");
  const alertText = document.querySelector("[data-form-alert-text]");
  const submitBtn = document.querySelector("[data-submit-btn]");

  function showError(msg) {
    alertBox.hidden = false;
    alertText.textContent = msg;
  }

  async function init() {
    if (mode !== "edit" || !entityId) return;
    try {
      const res = await window.api.get(`/categories/${entityId}`);
      const cat = res.data?.data;
      if (cat) {
        form.name.value = cat.name;
        form.description.value = cat.description || "";
      }
    } catch (err) {
      showError(window.getApiErrorMessage(err));
    }
  }

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    alertBox.hidden = true;
    submitBtn.disabled = true;

    const payload = {
      name: form.name.value.trim(),
      description: form.description.value.trim(),
    };

    try {
      if (mode === "edit" && entityId) {
        await window.api.put(`/categories/${entityId}`, payload);
      } else {
        await window.api.post("/categories", payload);
      }
      window.location.assign("/admin#categories");
    } catch (err) {
      showError(window.getApiErrorMessage(err));
      submitBtn.disabled = false;
    }
  });

  init();
})();
