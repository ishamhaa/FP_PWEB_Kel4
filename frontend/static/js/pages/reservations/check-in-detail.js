(() => {
  const main = document.querySelector("[data-checkin-id]");
  const checkInId = main?.dataset.checkinId;
  const alertBox = document.querySelector("[data-ci-alert]");
  const alertText = document.querySelector("[data-ci-alert-text]");
  const container = document.querySelector("[data-ci-container]");
  const payAction = document.querySelector("[data-pay-action]");
  const payNowBtn = document.querySelector("[data-pay-now]");
  const payLink = document.querySelector("[data-pay-link]");
  const checkoutForm = document.querySelector("[data-checkout-form]");
  const checkoutBtn = document.querySelector("[data-checkout-btn]");

  let checkInData = null;

  async function init() {
    try {
      const res = await window.api.get(`/my-check-ins/${checkInId}`);
      checkInData = res.data?.data;
      if (!checkInData) throw new Error("Data tidak ditemukan");

      const img = container.querySelector("[data-ci-img]");
      img.src = checkInData.room?.thumbnail_url || "/images/lobby-900.jpg";
      img.onerror = () => {
        img.src = "/images/lobby-900.jpg";
      };

      const st = window.PAYMENT_STATUS_MAP[checkInData.payment?.status] || {
        label: checkInData.payment?.status || "Pending",
        cls: "badge--occupied",
      };
      const badge = container.querySelector("[data-ci-payment-badge]");
      badge.textContent = st.label;
      badge.className = `badge ${st.cls}`;

      container.querySelector("[data-ci-category]").textContent =
        checkInData.room?.category?.name || "Reservasi Kamar";
      container.querySelector("[data-ci-title]").textContent =
        `Kamar ${checkInData.room?.room_number || "-"}`;
      container.querySelector("[data-ci-desc]").textContent =
        checkInData.room?.description || "";
      container.querySelector("[data-ci-guest]").textContent = checkInData.name;
      container.querySelector("[data-ci-duration]").textContent =
        `${checkInData.reservation_duration} malam`;
      container.querySelector("[data-ci-date]").textContent =
        window.formatDateID(checkInData.created_at);
      container.querySelector("[data-ci-total]").textContent = window.formatIDR(
        checkInData.payment?.gross_amount || 0,
      );
      container.querySelector("[data-ci-note]").textContent =
        checkInData.note || "—";

      const pStatus = checkInData.payment?.status;
      if (pStatus === "pending") {
        payAction.hidden = false;
        if (checkInData.payment?.redirect_url) {
          payLink.href = checkInData.payment.redirect_url;
        } else {
          payLink.hidden = true;
        }
      } else if (
        (pStatus === "success" || pStatus === "settlement") &&
        checkInData.room?.room_status === "occupied"
      ) {
        checkoutForm.hidden = false;
      }

      container.hidden = false;
    } catch (err) {
      alertBox.hidden = false;
      alertText.textContent = window.getApiErrorMessage(err);
    }
  }

  payNowBtn.addEventListener("click", () => {
    const token = checkInData?.payment?.midtrans_token;
    const url = checkInData?.payment?.redirect_url;
    if (window.snap && token) {
      window.snap.pay(token, {
        onSuccess: () => window.location.reload(),
        onPending: () => window.showToast("Menunggu penyelesaian pembayaran."),
        onError: () => window.showToast("Pembayaran gagal.", "error"),
      });
    } else if (url) {
      window.open(url, "_blank", "noopener");
    }
  });

  checkoutForm.addEventListener("submit", async (e) => {
    e.preventDefault();
    alertBox.hidden = true;
    checkoutBtn.disabled = true;
    checkoutBtn.classList.add("is-loading");

    try {
      const note = checkoutForm.note.value.trim() || null;
      await window.api.post("/check-outs", {
        rooms_id: checkInData.room_id,
        note,
      });
      window.showToast("Check-out berhasil dicatat!");
      window.location.assign("/my-reservation");
    } catch (err) {
      alertBox.hidden = false;
      alertText.textContent = window.getApiErrorMessage(err);
      checkoutBtn.disabled = false;
      checkoutBtn.classList.remove("is-loading");
    }
  });

  if (checkInId) init();
})();
