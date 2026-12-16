(() => {
  "use strict";

  /* ---------- Cuaca ---------- */
  const cuacaEl = document.getElementById("cuaca-hotel");
  if (cuacaEl) {
    window.api
      .get("/weather")
      .then((response) => {
        const { temperature, wind_speed, condition } = response.data.data;
        cuacaEl.innerHTML = `
          <dt>Cuaca saat ini</dt>
          <dd>${condition}, ${temperature}°C (angin ${wind_speed} km/j)</dd>
        `;
      })
      .catch(() => {
        cuacaEl.innerHTML = `<dt>Cuaca saat ini</dt><dd>Tidak tersedia</dd>`;
      });
  }

  /* ---------- Kelola Kategori ---------- */
  const tbody = document.getElementById("kategori-tbody");
  const form = document.getElementById("form-kategori");
  const formError = document.getElementById("kategori-form-error");
  if (!tbody || !form) return;

  const escapeHtml = (text) =>
    String(text).replace(
      /[&<>"']/g,
      (c) =>
        ({
          "&": "&amp;",
          "<": "&lt;",
          ">": "&gt;",
          '"': "&quot;",
          "'": "&#39;",
        })[c],
    );

  const showFormError = (message) => {
    formError.textContent = message;
    formError.hidden = !message;
  };

  const renderRow = (category) => {
    const tr = document.createElement("tr");
    tr.dataset.id = category.id;
    tr.innerHTML = `
      <td data-field="name">${escapeHtml(category.name)}</td>
      <td data-field="description">${escapeHtml(category.description)}</td>
      <td class="kategori-table__actions">
        <button type="button" class="button button--ghost" data-action="edit">Edit</button>
        <button type="button" class="button button--ghost" data-action="delete">Hapus</button>
      </td>
    `;
    return tr;
  };

  const loadCategories = () => {
    tbody.innerHTML = `<tr><td colspan="3">Memuat...</td></tr>`;
    window.api
      .get("/categories", { params: { page: 1, limit: 100 } })
      .then((response) => {
        const categories = response.data.data || [];
        tbody.innerHTML = "";
        if (categories.length === 0) {
          tbody.innerHTML = `<tr><td colspan="3">Belum ada kategori.</td></tr>`;
          return;
        }
        categories.forEach((category) => tbody.appendChild(renderRow(category)));
      })
      .catch(() => {
        tbody.innerHTML = `<tr><td colspan="3">Gagal memuat kategori.</td></tr>`;
      });
  };

  form.addEventListener("submit", (event) => {
    event.preventDefault();
    showFormError("");

    const name = form.elements.name.value.trim();
    const description = form.elements.description.value.trim();

    window.api
      .post("/categories", { name, description })
      .then(() => {
        form.reset();
        loadCategories();
      })
      .catch((error) => {
        const message =
          error.response?.data?.message || "Gagal menambah kategori.";
        showFormError(message);
      });
  });

  const startEdit = (tr) => {
    const name = tr.querySelector('[data-field="name"]').textContent;
    const description = tr.querySelector('[data-field="description"]').textContent;

    tr.querySelector('[data-field="name"]').innerHTML =
      `<input class="input" type="text" value="${escapeHtml(name)}" data-edit="name" maxlength="200" />`;
    tr.querySelector('[data-field="description"]').innerHTML =
      `<input class="input" type="text" value="${escapeHtml(description)}" data-edit="description" />`;
    tr.querySelector(".kategori-table__actions").innerHTML = `
      <button type="button" class="button button--primary" data-action="save">Simpan</button>
      <button type="button" class="button button--ghost" data-action="cancel">Batal</button>
    `;
  };

  const saveEdit = (tr) => {
    const id = tr.dataset.id;
    const name = tr.querySelector('[data-edit="name"]').value.trim();
    const description = tr.querySelector('[data-edit="description"]').value.trim();

    window.api
      .put(`/categories/${id}`, { name, description })
      .then(() => loadCategories())
      .catch((error) => {
        const message =
          error.response?.data?.message || "Gagal menyimpan perubahan.";
        alert(message);
      });
  };

  tbody.addEventListener("click", (event) => {
    const button = event.target.closest("button[data-action]");
    if (!button) return;
    const tr = button.closest("tr");

    if (button.dataset.action === "delete") {
      if (!confirm("Hapus kategori ini?")) return;
      window.api
        .delete(`/categories/${tr.dataset.id}`)
        .then(() => loadCategories())
        .catch((error) => {
          const message =
            error.response?.data?.message || "Gagal menghapus kategori.";
          alert(message);
        });
      return;
    }
    if (button.dataset.action === "edit") return startEdit(tr);
    if (button.dataset.action === "save") return saveEdit(tr);
    if (button.dataset.action === "cancel") return loadCategories();
  });

  loadCategories();
})();