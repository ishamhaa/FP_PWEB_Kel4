(() => {
  const main = document.querySelector("[data-room-id]");
  const roomId = main?.dataset.roomId;
  const alertBox = document.querySelector("[data-detail-alert]");
  const alertText = document.querySelector("[data-detail-alert-text]");
  const container = document.querySelector("[data-detail-container]");

  async function init() {
    try {
      const res = await window.api.get(`/rooms/${roomId}`);
      const room = res.data?.data;
      if (!room) throw new Error("Data kamar tidak ditemukan");

      const img = container.querySelector("[data-room-img]");
      img.src = room.thumbnail_url || "/images/lobby-900.jpg";
      img.alt = `Kamar ${room.room_number}`;
      img.onerror = () => {
        img.src = "/images/lobby-900.jpg";
      };

      const st = window.ROOM_STATUS_MAP[room.room_status] || {
        label: room.room_status,
        cls: "badge--maintenance",
      };
      const statusBadge = container.querySelector("[data-room-status]");
      statusBadge.textContent = st.label;
      statusBadge.className = `badge ${st.cls}`;

      container.querySelector("[data-room-category]").textContent =
        room.category?.name || "Kamar Hotel";
      container.querySelector("[data-room-title]").textContent =
        `Kamar ${room.room_number}`;
      container.querySelector("[data-room-desc]").textContent =
        room.description;
      container.querySelector("[data-room-price]").textContent =
        window.formatIDR(room.price_per_day);
      container.querySelector("[data-room-number]").textContent =
        `#${room.room_number}`;
      container.querySelector("[data-room-cat-name]").textContent =
        room.category?.name || "—";
      container.querySelector("[data-room-status-text]").textContent = st.label;

      const cta = container.querySelector("[data-book-cta]");
      if (room.room_status !== "available") {
        cta.setAttribute("aria-disabled", "true");
        cta.removeAttribute("href");
        cta.textContent = "Kamar Tidak Tersedia";
      } else if (!window.currentUser.isAuthed) {
        cta.href = "/login";
        cta.textContent = "Masuk untuk Memesan";
      } else if (window.currentUser.role === "admin") {
        cta.href = `/admin/room/${room.id}/edit`;
        cta.textContent = "Edit Kamar (Admin)";
      }

      container.hidden = false;
    } catch (err) {
      alertBox.hidden = false;
      alertText.textContent = window.getApiErrorMessage(err);
    }
  }

  if (roomId) init();
})();
