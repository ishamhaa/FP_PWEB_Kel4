
(() => {
  "use strict";

  const tabsWrap = document.querySelector(".res-tabs");
  const grid = document.querySelector("[data-res-grid]");
  const stateBox = document.querySelector("[data-res-state]");
  const stateTitle = document.querySelector("[data-res-state-title]");
  const stateText = document.querySelector("[data-res-state-text]");
  const paginationBox = document.querySelector("[data-pagination]");
  const pageInfo = document.querySelector("[data-pagination-info]");
  const prevBtn = document.querySelector("[data-prev-page]");
  const nextBtn = document.querySelector("[data-next-page]");

  if (!tabsWrap || !grid) return;

  const state = {
    tab: "success",
    page: 1,
    limit: 6,
    meta: null,
  };

  const formatIDR = (amount) =>
    new Intl.NumberFormat("id-ID", {
      style: "currency",
      currency: "IDR",
      maximumFractionDigits: 0,
    }).format(Number(amount || 0));

  const formatDate = (value) => {
    if (!value) return "—";
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return "—";

    return new Intl.DateTimeFormat("id-ID", {
      day: "numeric",
      month: "short",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    }).format(date);
  };

  const paymentStatus = {
    success: { label: "Lunas", cls: "badge--available" },
    settlement: { label: "Lunas", cls: "badge--available" },
    pending: { label: "Menunggu Pembayaran", cls: "badge--occupied" },
    challenge: { label: "Verifikasi", cls: "badge--occupied" },
    deny: { label: "Ditolak", cls: "badge--maintenance" },
    failure: { label: "Gagal", cls: "badge--maintenance" },
  };

  function showEmpty(title, message) {
    stateBox.hidden = false;
    stateTitle.textContent = title;
    stateText.textContent = message;
    paginationBox.hidden = true;
  }

  function createCard({
    imgUrl,
    badgeText,
    badgeCls,
    category,
    title,
    desc,
    priceLabel,
    priceVal,
    href,
  }) {
    const card = document.createElement("article");
    card.className = "res-card";

    const media = document.createElement("div");
    media.className = "res-card__media";

    const img = document.createElement("img");
    img.src = imgUrl || "/images/lobby-900.jpg";
    img.alt = title;
    img.loading = "lazy";
    img.onerror = () => {
      img.src = "/images/lobby-900.jpg";
    };

    const badge = document.createElement("span");
    badge.className = `badge ${badgeCls}`;
    badge.textContent = badgeText;
    media.append(img, badge);

    const body = document.createElement("div");
    body.className = "res-card__body";

    const categoryEl = document.createElement("p");
    categoryEl.className = "room-card__category";
    categoryEl.textContent = category;

    const titleEl = document.createElement("h2");
    titleEl.className = "room-card__title";
    titleEl.textContent = title;

    const descEl = document.createElement("p");
    descEl.className = "res-card__desc";
    descEl.textContent = desc;

    const foot = document.createElement("div");
    foot.className = "res-card__foot";

    const price = document.createElement("p");
    price.className = "room-card__price";

    const strong = document.createElement("strong");
    strong.textContent = priceVal;

    const span = document.createElement("span");
    span.textContent = priceLabel;

    price.append(strong, span);

    const link = document.createElement("a");
    link.className = "button button--primary";
    link.href = href;
    link.textContent = "Detail";

    foot.append(price, link);
    body.append(categoryEl, titleEl, descEl, foot);
    card.append(media, body);

    return card;
  }

  function renderPagination() {
    const meta = state.meta;

    if (!meta || meta.total_row <= state.limit) {
      paginationBox.hidden = true;
      return;
    }

    paginationBox.hidden = false;
    pageInfo.textContent =
      `Halaman ${meta.page} dari ${meta.total_page} (${meta.total_row} data)`;

    prevBtn.disabled = meta.page <= 1;
    nextBtn.disabled = meta.page >= meta.total_page;
  }

  async function loadList() {
    grid.innerHTML = "";
    stateBox.hidden = true;
    paginationBox.hidden = true;

    try {
      let response;

      if (state.tab === "checkout") {
        response = await window.api.get("/my-check-outs", {
          params: {
            page: state.page,
            limit: state.limit,
          },
        });

        const items = response.data?.data || [];
        state.meta = response.data?.meta || null;

        if (!items.length) {
          showEmpty(
            "Belum ada riwayat check-out",
            "Kamar yang sudah selesai di-check-out akan muncul di sini.",
          );
          return;
        }

        const fragment = document.createDocumentFragment();

        items.forEach((item) => {
          const late = item.days_late > 0;

          fragment.appendChild(
            createCard({
              imgUrl: item.room?.thumbnail_url,
              badgeText: late
                ? `Terlambat ${item.days_late} hari`
                : "Selesai Check-Out",
              badgeCls: late
                ? "badge--occupied"
                : "badge--available",
              category: item.room?.category?.name || "Check-Out",
              title: `Kamar ${item.room?.room_number || "-"}`,
              desc:
                item.note ||
                item.room?.description ||
                "Check-out telah dicatat.",
              priceLabel: formatDate(item.created_at),
              priceVal: formatIDR(item.room?.price_per_day),
              href: `/my-check-outs/${item.id}`,
            }),
          );
        });

        grid.appendChild(fragment);
      } else {
        const filterStatus =
          state.tab === "pending" ? "pending" : "settlement";

        response = await window.api.get("/my-check-ins", {
          params: {
            page: state.page,
            limit: state.limit,
            "payment-status": filterStatus,
          },
        });

        const items = response.data?.data || [];
        state.meta = response.data?.meta || null;

        if (!items.length) {
          showEmpty(
            state.tab === "pending"
              ? "Tidak ada tagihan menunggu pembayaran"
              : "Belum ada kamar yang sedang direservasi",
            "Pilih kamar favorit Anda untuk membuat reservasi baru.",
          );
          return;
        }

        const fragment = document.createDocumentFragment();

        items.forEach((item) => {
          const status =
            paymentStatus[item.payment?.status] || {
              label: item.payment?.status || "Status tidak diketahui",
              cls: "badge--occupied",
            };

          fragment.appendChild(
            createCard({
              imgUrl: item.room?.thumbnail_url,
              badgeText: status.label,
              badgeCls: status.cls,
              category: item.room?.category?.name || "Reservasi",
              title: `Kamar ${item.room?.room_number || "-"}`,
              desc:
                item.note ||
                item.room?.description ||
                `Atas nama ${item.name}`,
              priceLabel: `${item.reservation_duration} malam`,
              priceVal: formatIDR(item.payment?.gross_amount),
              href: `/my-check-ins/${item.id}`,
            }),
          );
        });

        grid.appendChild(fragment);
      }

      renderPagination();
    } catch (error) {
      const message = window.getApiErrorMessage(error);

      showEmpty(
        "Gagal memuat reservasi",
        message,
      );
    }
  }

  tabsWrap.addEventListener("click", (event) => {
    const button = event.target.closest("[data-tab]");
    if (!button) return;

    tabsWrap.querySelectorAll("[data-tab]").forEach((tab) => {
      tab.setAttribute("aria-selected", "false");
    });

    button.setAttribute("aria-selected", "true");
    state.tab = button.dataset.tab;
    state.page = 1;

    loadList();
  });

  prevBtn.addEventListener("click", () => {
    if (state.page > 1) {
      state.page -= 1;
      loadList();
    }
  });

  nextBtn.addEventListener("click", () => {
    if (state.meta && state.page < state.meta.total_page) {
      state.page += 1;
      loadList();
    }
  });

  loadList();
})();
