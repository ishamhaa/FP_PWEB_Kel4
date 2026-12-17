
(() => {
  "use strict";

  /* ---------- Helper ---------- */
  const escapeHtml = (text) =>
    String(text ?? "").replace(
      /[&<>"']/g,
      (character) =>
        ({
          "&": "&amp;",
          "<": "&lt;",
          ">": "&gt;",
          '"': "&quot;",
          "'": "&#39;",
        })[character],
    );

  /* ---------- Cuaca ---------- */
  const cuacaEl = document.getElementById("cuaca-hotel");

  if (cuacaEl) {
    window.api
      .get("/weather")
      .then((response) => {
        const { temperature, wind_speed, condition } = response.data.data;

        cuacaEl.innerHTML = `
          <dt>Cuaca saat ini</dt>
          <dd>${escapeHtml(condition)}, ${escapeHtml(temperature)}°C (angin ${escapeHtml(wind_speed)} km/j)</dd>
        `;
      })
      .catch(() => {
        cuacaEl.innerHTML = `
          <dt>Cuaca saat ini</dt>
          <dd>Tidak tersedia</dd>
        `;
      });
  }

  /* ---------- Kelola Kategori ---------- */
  const tbody = document.getElementById("kategori-tbody");
  const form = document.getElementById("form-kategori");
  const formError = document.getElementById("kategori-form-error");

  if (tbody && form) {
    const showFormError = (message) => {
      if (!formError) return;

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

          categories.forEach((category) => {
            tbody.appendChild(renderRow(category));
          });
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
          showFormError(
            error.response?.data?.message || "Gagal menambah kategori.",
          );
        });
    });

    const startEdit = (tr) => {
      const name = tr.querySelector('[data-field="name"]').textContent;
      const description = tr.querySelector(
        '[data-field="description"]',
      ).textContent;

      tr.querySelector('[data-field="name"]').innerHTML = `
        <input
          class="input"
          type="text"
          value="${escapeHtml(name)}"
          data-edit="name"
          maxlength="200"
        />
      `;

      tr.querySelector('[data-field="description"]').innerHTML = `
        <input
          class="input"
          type="text"
          value="${escapeHtml(description)}"
          data-edit="description"
        />
      `;

      tr.querySelector(".kategori-table__actions").innerHTML = `
        <button type="button" class="button button--primary" data-action="save">Simpan</button>
        <button type="button" class="button button--ghost" data-action="cancel">Batal</button>
      `;
    };

    const saveEdit = (tr) => {
      const id = tr.dataset.id;
      const name = tr.querySelector('[data-edit="name"]').value.trim();
      const description = tr.querySelector(
        '[data-edit="description"]',
      ).value.trim();

      window.api
        .put(`/categories/${id}`, { name, description })
        .then(loadCategories)
        .catch((error) => {
          alert(
            error.response?.data?.message ||
              "Gagal menyimpan perubahan kategori.",
          );
        });
    };

    tbody.addEventListener("click", (event) => {
      const button = event.target.closest("button[data-action]");
      if (!button) return;

      const tr = button.closest("tr");
      if (!tr) return;

      if (button.dataset.action === "delete") {
        if (!confirm("Hapus kategori ini?")) return;

        window.api
          .delete(`/categories/${tr.dataset.id}`)
          .then(loadCategories)
          .catch((error) => {
            alert(
              error.response?.data?.message || "Gagal menghapus kategori.",
            );
          });

        return;
      }

      if (button.dataset.action === "edit") return startEdit(tr);
      if (button.dataset.action === "save") return saveEdit(tr);
      if (button.dataset.action === "cancel") return loadCategories();
    });

    loadCategories();
  }

  /* ---------- Kelola Kamar ---------- */
  const roomTbody = document.getElementById("room-tbody");
  const roomForm = document.getElementById("form-room");
  const roomFormError = document.getElementById("room-form-error");
  const roomCategorySelect = document.getElementById("room-category");

  if (roomTbody && roomForm) {
    const statusOptions = ["available", "occupied", "maintenance"];
    let categoryList = [];

    const showRoomFormError = (message) => {
      if (!roomFormError) return;

      roomFormError.textContent = message;
      roomFormError.hidden = !message;
    };

    const loadCategoryOptions = () =>
      window.api
        .get("/categories", { params: { page: 1, limit: 100 } })
        .then((response) => {
          categoryList = response.data.data || [];

          if (roomCategorySelect) {
            roomCategorySelect.innerHTML =
              `<option value="">Pilih kategori</option>` +
              categoryList
                .map(
                  (category) =>
                    `<option value="${escapeHtml(category.id)}">${escapeHtml(category.name)}</option>`,
                )
                .join("");
          }
        });

    const renderRoomRow = (room) => {
      const tr = document.createElement("tr");
      tr.dataset.id = room.id;
      tr.dataset.raw = JSON.stringify(room);

      tr.innerHTML = `
        <td data-field="room_number">${escapeHtml(room.room_number)}</td>
        <td data-field="category_id">${escapeHtml(room.category?.name || "-")}</td>
        <td data-field="room_status">${escapeHtml(room.room_status)}</td>
        <td data-field="price_per_day">${escapeHtml(room.price_per_day)}</td>
        <td class="kategori-table__actions">
          <button type="button" class="button button--ghost" data-action="edit">Edit</button>
          <button type="button" class="button button--ghost" data-action="delete">Hapus</button>
        </td>
      `;

      return tr;
    };

    const loadRooms = () => {
      roomTbody.innerHTML = `<tr><td colspan="5">Memuat...</td></tr>`;

      window.api
        .get("/rooms", { params: { page: 1, limit: 100 } })
        .then((response) => {
          const rooms = response.data.data || [];

          roomTbody.innerHTML = "";

          if (rooms.length === 0) {
            roomTbody.innerHTML = `<tr><td colspan="5">Belum ada kamar.</td></tr>`;
            return;
          }

          rooms.forEach((room) => {
            roomTbody.appendChild(renderRoomRow(room));
          });
        })
        .catch((error) => {
          if (error.response?.status === 404) {
            roomTbody.innerHTML = `<tr><td colspan="5">Belum ada kamar.</td></tr>`;
            return;
          }

          roomTbody.innerHTML = `<tr><td colspan="5">Gagal memuat kamar.</td></tr>`;
        });
    };

    roomForm.addEventListener("submit", (event) => {
      event.preventDefault();
      showRoomFormError("");

      const thumbnailUrl = roomForm.elements.thumbnail_url.value.trim();

      const payload = {
        room_number: Number(roomForm.elements.room_number.value),
        description: roomForm.elements.description.value.trim(),
        room_status: roomForm.elements.room_status.value,
        price_per_day: Number(roomForm.elements.price_per_day.value),
        category_id: roomForm.elements.category_id.value,
      };

      if (thumbnailUrl) {
        payload.thumbnail_url = thumbnailUrl;
      }

      window.api
        .post("/rooms", payload)
        .then(() => {
          roomForm.reset();
          loadRooms();
        })
        .catch((error) => {
          showRoomFormError(
            error.response?.data?.message || "Gagal menambah kamar.",
          );
        });
    });

    const startRoomEdit = (tr) => {
      const room = JSON.parse(tr.dataset.raw);

      tr.querySelector('[data-field="room_number"]').innerHTML = `
        <input
          class="input"
          type="number"
          min="1"
          value="${escapeHtml(room.room_number)}"
          data-edit="room_number"
        />
      `;

      const options = categoryList
        .map(
          (category) => `
            <option
              value="${escapeHtml(category.id)}"
              ${category.id === room.category_id ? "selected" : ""}
            >${escapeHtml(category.name)}</option>
          `,
        )
        .join("");

      tr.querySelector('[data-field="category_id"]').innerHTML = `
        <select class="input" data-edit="category_id">
          ${options}
        </select>
      `;

      const statusOpts = statusOptions
        .map(
          (status) => `
            <option
              value="${status}"
              ${status === room.room_status ? "selected" : ""}
            >${status}</option>
          `,
        )
        .join("");

      tr.querySelector('[data-field="room_status"]').innerHTML = `
        <select class="input" data-edit="room_status">
          ${statusOpts}
        </select>
      `;

      tr.querySelector('[data-field="price_per_day"]').innerHTML = `
        <input
          class="input"
          type="number"
          min="0"
          value="${escapeHtml(room.price_per_day)}"
          data-edit="price_per_day"
        />
      `;

      tr.querySelector(".kategori-table__actions").innerHTML = `
        <button type="button" class="button button--primary" data-action="save">Simpan</button>
        <button type="button" class="button button--ghost" data-action="cancel">Batal</button>
      `;
    };

    const saveRoomEdit = (tr) => {
      const room = JSON.parse(tr.dataset.raw);

      const description =
        prompt("Deskripsi kamar:", room.description) ?? room.description;

      const thumbnailUrl =
        prompt(
          "URL foto (kosongkan untuk tidak pakai foto):",
          room.thumbnail_url || "",
        ) ?? room.thumbnail_url;

      const payload = {
        room_number: Number(
          tr.querySelector('[data-edit="room_number"]').value,
        ),
        description,
        room_status: tr.querySelector('[data-edit="room_status"]').value,
        price_per_day: Number(
          tr.querySelector('[data-edit="price_per_day"]').value,
        ),
        category_id: tr.querySelector('[data-edit="category_id"]').value,
      };

      if (thumbnailUrl) {
        payload.thumbnail_url = thumbnailUrl;
      }

      window.api
        .put(`/rooms/${tr.dataset.id}`, payload)
        .then(loadRooms)
        .catch((error) => {
          alert(
            error.response?.data?.message || "Gagal menyimpan perubahan kamar.",
          );
        });
    };

    roomTbody.addEventListener("click", (event) => {
      const button = event.target.closest("button[data-action]");
      if (!button) return;

      const tr = button.closest("tr");
      if (!tr) return;

      if (button.dataset.action === "delete") {
        if (!confirm("Hapus kamar ini?")) return;

        window.api
          .delete(`/rooms/${tr.dataset.id}`)
          .then(loadRooms)
          .catch((error) => {
            alert(
              error.response?.data?.message || "Gagal menghapus kamar.",
            );
          });

        return;
      }

      if (button.dataset.action === "edit") return startRoomEdit(tr);
      if (button.dataset.action === "save") return saveRoomEdit(tr);
      if (button.dataset.action === "cancel") return loadRooms();
    });

    loadCategoryOptions()
      .then(loadRooms)
      .catch(() => {
        roomTbody.innerHTML = `<tr><td colspan="5">Gagal memuat data kategori kamar.</td></tr>`;
      });
  }

  /* ---------- Kelola Pengguna ---------- */
  const userTbody = document.getElementById("user-tbody");

  if (userTbody) {
    const renderUserRow = (user) => {
      const tr = document.createElement("tr");
      tr.dataset.id = user.id;

      const canDelete = user.role !== "admin";

      tr.innerHTML = `
        <td>${escapeHtml(user.username)}</td>
        <td>${escapeHtml(user.email)}</td>
        <td>${escapeHtml(user.no_telp || "-")}</td>
        <td>${escapeHtml(user.role)}</td>
        <td class="kategori-table__actions">
          <a
            class="button button--ghost"
            href="/admin/user/${encodeURIComponent(user.id)}/edit"
          >Edit</a>

          ${
            canDelete
              ? `<button type="button" class="button button--ghost" data-action="delete-user">Hapus</button>`
              : ""
          }
        </td>
      `;

      return tr;
    };

    const loadUsers = () => {
      userTbody.innerHTML = `<tr><td colspan="5">Memuat...</td></tr>`;

      window.api
        .get("/users", { params: { page: 1, limit: 100 } })
        .then((response) => {
          const users = response.data?.data || [];

          userTbody.innerHTML = "";

          if (users.length === 0) {
            userTbody.innerHTML = `<tr><td colspan="5">Belum ada pengguna.</td></tr>`;
            return;
          }

          users.forEach((user) => {
            userTbody.appendChild(renderUserRow(user));
          });
        })
        .catch((error) => {
          userTbody.innerHTML = `
            <tr>
              <td colspan="5">
                ${escapeHtml(
                  error.response?.data?.message ||
                    "Gagal memuat data pengguna.",
                )}
              </td>
            </tr>
          `;
        });
    };

    userTbody.addEventListener("click", (event) => {
      const button = event.target.closest(
        'button[data-action="delete-user"]',
      );

      if (!button) return;

      const tr = button.closest("tr");
      if (!tr) return;

      if (!confirm("Apakah Anda yakin ingin menghapus pengguna ini?")) {
        return;
      }

      button.disabled = true;

      window.api
        .delete(`/users/${tr.dataset.id}`)
        .then(loadUsers)
        .catch((error) => {
          alert(
            error.response?.data?.message || "Gagal menghapus pengguna.",
          );

          button.disabled = false;
        });
    });

    loadUsers();
  }
})();
