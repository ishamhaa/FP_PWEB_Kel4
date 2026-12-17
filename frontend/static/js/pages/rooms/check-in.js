(() => {
  const main = document.querySelector("[data-room-id]");
  const roomId = main?.dataset.roomId;
  const alertBox = document.querySelector("[data-checkin-alert]");
  const alertText = document.querySelector("[data-checkin-alert-text]");
  const container = document.querySelector("[data-checkin-container]");
  const form = document.querySelector("[data-checkin-form]");
  const durationInput = document.getElementById("duration");
  const submitBtn = document.querySelector("[data-submit-btn]");
  const paymentBox = document.querySelector("[data-payment-box]");
  const openSnapBtn = document.querySelector("[data-open-snap]");
  const redirectLink = document.querySelector("[data-redirect-link]");

  let room = null;
  let currentPayment = null;

  function showAlert(msg) {
    alertBox.hidden = false;
    alertText.textContent = msg;
  }

  function updateSummary() {
    if (!room) return;
    const days = Math.max(1, Number(durationInput.value || 1));
    container.querySelector("[data-summary-duration]").textContent =
      `${days} malam`;
    container.querySelector("[data-summary-total]").textContent =
      window.formatIDR(room.price_per_day * days);
  }

  function openMidtransSnap(payment) {
    if (window.snap && payment?.midtrans_token) {
      window.snap.pay(payment.midtrans_token, {
        onSuccess: () => {
          window.showToast(
            "Pembayaran berhasil! Mengalihkan ke reservasi Anda...",
          );
          window.location.assign("/my-reservation");
        },
        onPending: () => {
          window.showToast("Menunggu pembayaran selesai.");
        },
        onError: () => {
          window.showToast(
            "Pembayaran gagal. Anda dapat mencoba lewat link cadangan.",
            "error",
          );
        },
      });
    } else if (payment?.redirect_url) {
      window.open(payment.redirect_url, "_blank", "noopener");
    }
  }

  async function init() {
    try {
      const res = await window.api.get(`/rooms/${roomId}`);
      room = res.data?.data;
      if (!room) throw new Error("Kamar tidak ditemukan");

      const img = container.querySelector("[data-summary-img]");
      img.src = room.thumbnail_url || "/images/lobby-900.jpg";
      img.onerror = () => {
        img.src = "/images/lobby-900.jpg";
      };
      container.querySelector("[data-summary-category]").textContent =
        room.category?.name || "Kamar Hotel";
      container.querySelector("[data-summary-title]").textContent =
        `Kamar ${room.room_number}`;
      container.querySelector("[data-summary-price]").textContent =
        window.formatIDR(room.price_per_day);

      updateSummary();
      container.hidden = false;

      if (room.room_status !== "available") {
        showAlert("Kamar ini sedang tidak tersedia untuk reservasi.");
        submitBtn.disabled = true;
      }
    } catch (err) {
      showAlert(window.getApiErrorMessage(err));
    }
  }

  durationInput.addEventListener("input", updateSummary);

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    alertBox.hidden = true;

    const name = form.name.value.trim();
    const duration = Number(form.reservation_duration.value);
    const note = form.note.value.trim() || null;

    if (!name || duration < 1) {
      showAlert("Nama tamu dan durasi minimal 1 malam wajib diisi.");
      return;
    }

    submitBtn.disabled = true;
    submitBtn.classList.add("is-loading");

    try {
      // Langkah 1: Buat Payment di backend -> dapat payment.id, midtrans_token & redirect_url
      const payRes = await window.api.post("/payments", {
        gross_amount: room.price_per_day,
        reservation_duration: duration,
      });
      currentPayment = payRes.data?.data;
      if (!currentPayment?.id) {
        throw new Error("Gagal membuat transaksi pembayaran.");
      }

      // Langkah 2: Catat Check-In dengan payment_id
      await window.api.post("/check-ins", {
        name,
        note,
        reservation_duration: duration,
        room_id: room.id,
        payment_id: currentPayment.id,
      });

      form.hidden = true;
      paymentBox.hidden = false;
      if (currentPayment.redirect_url) {
        redirectLink.href = currentPayment.redirect_url;
      } else {
        redirectLink.hidden = true;
      }
      openMidtransSnap(currentPayment);
    } catch (err) {
      showAlert(window.getApiErrorMessage(err));
      submitBtn.disabled = false;
      submitBtn.classList.remove("is-loading");
    }
  });

  openSnapBtn.addEventListener("click", () => {
    if (currentPayment) openMidtransSnap(currentPayment);
  });

  if (roomId) init();
})();
