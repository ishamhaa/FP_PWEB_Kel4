
(() => {
  "use strict";

  const main = document.querySelector("[data-checkout-id]");
  const checkOutId = main?.dataset.checkoutId;

  const alertBox = document.querySelector("[data-co-alert]");
  const alertText = document.querySelector("[data-co-alert-text]");
  const container = document.querySelector("[data-co-container]");

  // Format tanggal ke bahasa Indonesia.
  function formatDateID(dateString) {
    if (!dateString) return "-";

    const date = new Date(dateString);

    if (Number.isNaN(date.getTime())) return "-";

    return new Intl.DateTimeFormat("id-ID", {
      day: "2-digit",
      month: "long",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
      timeZone: "Asia/Jakarta",
    }).format(date);
  }

  function showError(message) {
    alertBox.hidden = false;
    alertText.textContent = message;
    container.hidden = true;
  }

  async function init() {
    if (!checkOutId) {
      showError("ID Check-Out tidak ditemukan.");
      return;
    }

    try {
      const response = await window.api.get(
        `/my-check-outs/${checkOutId}`,
      );

      // Axios menyimpan response JSON di response.data.
      const co = response.data?.data;

      if (!co) {
        throw new Error("Data Check-Out tidak ditemukan.");
      }

      const room = co.room || {};
      const late = Number(co.days_late || 0) > 0;

      // Foto kamar.
      const img = container.querySelector("[data-co-img]");

      img.src = room.thumbnail_url || "/images/lobby-900.jpg";

      img.onerror = () => {
        img.onerror = null;
        img.src = "/images/lobby-900.jpg";
      };

      // Status Check-Out.
      const badge = container.querySelector(
        "[data-co-status-badge]",
      );

      badge.textContent = late
        ? `Terlambat ${co.days_late} hari`
        : "Selesai Check-Out";

      badge.className = `badge ${
        late ? "badge--occupied" : "badge--available"
      }`;

      // Informasi kamar.
      container.querySelector(
        "[data-co-category]",
      ).textContent = room.category?.name || "Riwayat Check-Out";

      container.querySelector(
        "[data-co-title]",
      ).textContent = `Kamar ${room.room_number ?? "-"}`;

      container.querySelector(
        "[data-co-desc]",
      ).textContent = room.description || "Tidak ada deskripsi kamar.";

      // Tanggal Check-Out.
      container.querySelector(
        "[data-co-date]",
      ).textContent = formatDateID(co.created_at);

      // Keterlambatan.
      container.querySelector(
        "[data-co-late]",
      ).textContent = late
        ? `${co.days_late} hari`
        : "Tidak terlambat";

      // Catatan.
      container.querySelector(
        "[data-co-note]",
      ).textContent = co.note || "—";

      alertBox.hidden = true;
      container.hidden = false;
    } catch (error) {
      console.error("[Check-Out Detail]", error);

      const message = error.response
        ? window.getApiErrorMessage(error)
        : error.message || "Gagal memuat detail Check-Out.";

      showError(message);
    }
  }

  if (container && alertBox && alertText) {
    init();
  }
})();
