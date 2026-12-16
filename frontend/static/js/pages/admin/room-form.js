(() => {
  const main = document.querySelector("[data-mode]");
  const mode = main?.dataset.mode;
  const entityId = main?.dataset.entityId;
  const form = document.querySelector("[data-room-form]");
  const categorySelect = document.getElementById("room-category");
  const alertBox = document.querySelector("[data-form-alert]");
  const alertText = document.querySelector("[data-form-alert-text]");
  const submitBtn = document.querySelector("[data-submit-btn]");

  function showError(msg) {
    alertBox.hidden = false;
    alertText.textContent = msg;
  }

  async function init() {
    try {
      const catRes = await window.api.get("/categories", {
        params: { page: 1, limit: 100 },
      });
      const categories = catRes.data?.data || [];
      categories.forEach((cat) => {
        const opt = document.createElement("option");
        opt.value = cat.id;
        opt.textContent = cat.name;
        categorySelect.appendChild(opt);
      });

      if (mode === "edit" && entityId) {
        const roomRes = await window.api.get(`/rooms/${entityId}`);
        const room = roomRes.data?.data;
        if (room) {
          form.room_number.value = room.room_number;
          form.category_id.value = room.category_id;
          form.room_status.value = room.room_status;
          form.price_per_day.value = room.price_per_day;
          form.thumbnail_url.value = room.thumbnail_url || "";
          form.description.value = room.description || "";
        }
      }
    } catch (err) {
      showError(window.getApiErrorMessage(err));
    }
  }

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    alertBox.hidden = true;
    submitBtn.disabled = true;

    const thumb = form.thumbnail_url.value.trim();
    const payload = {
      room_number: Number(form.room_number.value),
      category_id: form.category_id.value,
      room_status: form.room_status.value,
      price_per_day: Number(form.price_per_day.value),
      thumbnail_url: thumb || null,
      description: form.description.value.trim(),
    };

    try {
      if (mode === "edit" && entityId) {
        await window.api.put(`/rooms/${entityId}`, payload);
      } else {
        await window.api.post("/rooms", payload);
      }
      window.location.assign("/admin#rooms");
    } catch (err) {
      showError(window.getApiErrorMessage(err));
      submitBtn.disabled = false;
    }
  });

  init();
})();
