(() => {
  const main = document.querySelector("[data-checkout-id]");
  const checkOutId = main?.dataset.checkoutId;
  const alertBox = document.querySelector("[data-co-alert]");
  const alertText = document.querySelector("[data-co-alert-text]");
  const container = document.querySelector("[data-co-container]");

  async function init() {
    try {
      const res = await window.api.get(`/my-check-outs/${checkOutId}`);
      const co = res.data?.data;
      if (!co) throw new Error("Data check-out tidak ditemukan");

      const img = container.querySelector("[data-co-img]");
      img.src = co.room?.thumbnail_url || "/images/lobby-900.jpg";
      img.onerror = () => {
        img.src = "/images/lobby-900.jpg";
      };

      const late = co.days_late > 0;
      const badge = container.querySelector("[data-co-status-badge]");
      badge.textContent = late
        ? "Check-Out Terlambat"
        : "Check-Out Tepat Waktu";
      badge.className = `badge ${late ? "badge--occupied" : "badge--available"}`;

      container.querySelector("[data-co-category]").textContent =
        co.room?.category?.name || "Riwayat Check-Out";
      container.querySelector("[data-co-title]").textContent =
        `Kamar ${co.room?.room_number || "-"}`;
      container.querySelector("[data-co-desc]").textContent =
        co.room?.description || "";
      container.querySelector("[data-co-date]").textContent =
        window.formatDateID(co.created_at);
      container.querySelector("[data-co-late]").textContent =
        co.days_late > 0 ? `${co.days_late} hari` : "Tidak terlambat";
      container.querySelector("[data-co-note]").textContent = co.note || "—";

      container.hidden = false;
    } catch (err) {
      alertBox.hidden = false;
      alertText.textContent = window.getApiErrorMessage(err);
    }
  }

  if (checkOutId) init();
})();
