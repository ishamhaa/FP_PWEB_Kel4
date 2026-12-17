(() => {
  "use strict";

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

  const usdElement = document.querySelector("[data-ci-usd]");
  const rateInfoElement = document.querySelector("[data-ci-rate-info]");

  let checkInData = null;

  // Format tanggal Indonesia.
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

  // Format mata uang Rupiah.
  function formatIDR(amount) {
    return new Intl.NumberFormat("id-ID", {
      style: "currency",
      currency: "IDR",
      maximumFractionDigits: 0,
    }).format(Number(amount || 0));
  }

  // Format mata uang USD.
  function formatUSD(amount) {
    return new Intl.NumberFormat("en-US", {
      style: "currency",
      currency: "USD",
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    }).format(Number(amount || 0));
  }

  // Mengambil kurs USD ke IDR dari API eksternal.
  async function loadExchangeRate(amount) {
    if (!usdElement || !rateInfoElement) return;

    usdElement.textContent = "Memuat kurs...";
    rateInfoElement.textContent = "Menghubungi API kurs...";

    try {
      const response = await fetch(
        "https://open.er-api.com/v6/latest/USD",
      );

      if (!response.ok) {
        throw new Error("Gagal mengambil data kurs.");
      }

      const result = await response.json();

      const idrRate = Number(result.rates?.IDR);

      if (
        result.result !== "success" ||
        !Number.isFinite(idrRate) ||
        idrRate <= 0
      ) {
        throw new Error("Data kurs IDR tidak tersedia.");
      }

      const totalIDR = Number(amount || 0);
      const totalUSD = totalIDR / idrRate;

      usdElement.textContent = formatUSD(totalUSD);

      rateInfoElement.textContent =
        `1 USD = ${formatIDR(idrRate)}`;
    } catch (error) {
      console.error("[Exchange Rate]", error);

      usdElement.textContent = "Kurs tidak tersedia";
      rateInfoElement.textContent =
        "Gagal mengambil kurs. Coba muat ulang halaman.";
    }
  }

  // Normalisasi status pembayaran.
  function getPaymentStatus(status) {
    const normalized = String(status || "").toLowerCase();

    if (["success", "settlement"].includes(normalized)) {
      return {
        label: "Lunas",
        cls: "badge--available",
        isPaid: true,
      };
    }

    if (normalized === "pending") {
      return {
        label: "Menunggu Pembayaran",
        cls: "badge--occupied",
        isPaid: false,
      };
    }

    if (normalized === "expire") {
      return {
        label: "Kedaluwarsa",
        cls: "badge--occupied",
        isPaid: false,
      };
    }

    if (normalized === "cancel") {
      return {
        label: "Dibatalkan",
        cls: "badge--occupied",
        isPaid: false,
      };
    }

    return {
      label: status || "Belum diketahui",
      cls: "badge--occupied",
      isPaid: false,
    };
  }

  function showError(message) {
    if (alertBox) {
      alertBox.hidden = false;
    }

    if (alertText) {
      alertText.textContent = message;
    }

    if (container) {
      container.hidden = true;
    }
  }

  async function init() {
    if (!checkInId) {
      showError("ID reservasi tidak ditemukan.");
      return;
    }

    try {
      const response = await window.api.get(
        `/my-check-ins/${checkInId}`,
      );

      checkInData = response.data?.data;

      if (!checkInData) {
        throw new Error("Data reservasi tidak ditemukan.");
      }

      const room = checkInData.room || {};
      const payment = checkInData.payment || {};

      const paymentStatus = getPaymentStatus(payment.status);

      // Foto kamar.
      const img = container.querySelector("[data-ci-img]");

      if (img) {
        img.src = room.thumbnail_url || "/images/lobby-900.jpg";

        img.onerror = () => {
          img.onerror = null;
          img.src = "/images/lobby-900.jpg";
        };
      }

      // Status pembayaran.
      const badge = container.querySelector(
        "[data-ci-payment-badge]",
      );

      if (badge) {
        badge.textContent = paymentStatus.label;
        badge.className = `badge ${paymentStatus.cls}`;
      }

      // Informasi kamar.
      const categoryElement = container.querySelector(
        "[data-ci-category]",
      );

      if (categoryElement) {
        categoryElement.textContent =
          room.category?.name || "Reservasi Kamar";
      }

      const titleElement = container.querySelector(
        "[data-ci-title]",
      );

      if (titleElement) {
        titleElement.textContent =
          `Kamar ${room.room_number ?? "-"}`;
      }

      const descElement = container.querySelector(
        "[data-ci-desc]",
      );

      if (descElement) {
        descElement.textContent =
          room.description || "Tidak ada deskripsi kamar.";
      }

      // Informasi tamu.
      const guestElement = container.querySelector(
        "[data-ci-guest]",
      );

      if (guestElement) {
        guestElement.textContent = checkInData.name || "-";
      }

      // Durasi menginap.
      const durationElement = container.querySelector(
        "[data-ci-duration]",
      );

      if (durationElement) {
        durationElement.textContent =
          `${checkInData.reservation_duration || 0} malam`;
      }

      // Tanggal Check-In.
      const dateElement = container.querySelector(
        "[data-ci-date]",
      );

      if (dateElement) {
        dateElement.textContent =
          formatDateID(checkInData.created_at);
      }

      // Total pembayaran.
      const totalAmount = Number(payment.gross_amount || 0);

      const totalElement = container.querySelector(
        "[data-ci-total]",
      );

      if (totalElement) {
        totalElement.textContent = formatIDR(totalAmount);
      }

      // Estimasi konversi USD.
      loadExchangeRate(totalAmount);

      // Catatan reservasi.
      const noteElement = container.querySelector(
        "[data-ci-note]",
      );

      if (noteElement) {
        noteElement.textContent = checkInData.note || "—";
      }

      // Tampilkan aksi pembayaran jika masih pending.
      if (String(payment.status || "").toLowerCase() === "pending") {
        if (payAction) {
          payAction.hidden = false;
        }

        if (payment.redirect_url && payLink) {
          payLink.href = payment.redirect_url;
          payLink.hidden = false;
        } else if (payLink) {
          payLink.hidden = true;
        }
      } else if (payAction) {
        payAction.hidden = true;
      }

      // Tampilkan Check-Out hanya jika pembayaran lunas
      // dan status kamar sedang occupied.
      const roomStatus = String(
        room.room_status || "",
      ).toLowerCase();

      if (checkoutForm) {
        checkoutForm.hidden = !(
          paymentStatus.isPaid && roomStatus === "occupied"
        );
      }

      container.hidden = false;
      alertBox.hidden = true;
    } catch (error) {
      console.error("[Check-In Detail]", error);

      const message = error.response
        ? window.getApiErrorMessage(error)
        : error.message || "Gagal memuat detail reservasi.";

      showError(message);
    }
  }

  // Pembayaran Midtrans.
  payNowBtn?.addEventListener("click", () => {
    const token = checkInData?.payment?.midtrans_token;
    const url = checkInData?.payment?.redirect_url;

    if (window.snap && token) {
      window.snap.pay(token, {
        onSuccess: () => {
          window.showToast("Pembayaran berhasil!");
          window.location.reload();
        },

        onPending: () => {
          window.showToast("Menunggu penyelesaian pembayaran.");
        },

        onError: () => {
          window.showToast("Pembayaran gagal.", "error");
        },

        onClose: () => {
          window.showToast("Jendela pembayaran ditutup.");
        },
      });
    } else if (url) {
      window.open(url, "_blank", "noopener");
    } else {
      window.showToast(
        "Link pembayaran tidak tersedia.",
        "error",
      );
    }
  });

  // Proses Check-Out.
  checkoutForm?.addEventListener("submit", async (event) => {
    event.preventDefault();

    if (!checkInData) return;

    const roomID = checkInData.room_id || checkInData.room?.id;

    if (!roomID) {
      window.showToast("ID kamar tidak ditemukan.", "error");
      return;
    }

    alertBox.hidden = true;
    checkoutBtn.disabled = true;
    checkoutBtn.classList.add("is-loading");

    try {
      const note = checkoutForm.note.value.trim() || null;

      await window.api.post("/check-outs", {
        rooms_id: roomID,
        note,
      });

      window.showToast("Check-Out berhasil dicatat!");

      window.location.assign("/my-reservation");
    } catch (error) {
      console.error("[Create Check-Out]", error);

      const message = error.response
        ? window.getApiErrorMessage(error)
        : error.message || "Gagal melakukan Check-Out.";

      showError(message);

      checkoutBtn.disabled = false;
      checkoutBtn.classList.remove("is-loading");
    }
  });

  if (container && alertBox && alertText) {
    init();
  }
})();