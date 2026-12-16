(() => {
  const tabsWrap = document.querySelector(".res-tabs");
  const grid = document.querySelector("[data-res-grid]");
  const stateBox = document.querySelector("[data-res-state]");
  const stateTitle = document.querySelector("[data-res-state-title]");
  const stateText = document.querySelector("[data-res-state-text]");
  const paginationBox = document.querySelector("[data-pagination]");
  const pageInfo = document.querySelector("[data-pagination-info]");
  const prevBtn = document.querySelector("[data-prev-page]");
  const nextBtn = document.querySelector("[data-next-page]");

  const state = {
    tab: "success", // "success" | "pending" | "checkout"
    page: 1,
    limit: 6,
    meta: null,
  };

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
    const catEl = document.createElement("p");
    catEl.className = "room-card__category";
    catEl.textContent = category;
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
    body.append(catEl, titleEl, descEl, foot);
    card.append(media, body);
    return card;
  }

  function renderPagination() {
    if (!state.meta || state.meta.total_row <= state.limit) {
      paginationBox.hidden = true;
      return;
    }
    paginationBox.hidden = false;
    pageInfo.textContent = `Halaman ${state.meta.page} dari ${state.meta.total_page} (${state.meta.total_row} data)`;
    prevBtn.disabled = state.meta.page <= 1;
    nextBtn.disabled = state.meta.page >= state.meta.total_page;
  }

  async function loadList() {
    grid.innerHTML = "";
    stateBox.hidden = true;
    try {
      let items = [];
      if (state.tab === "checkout") {
        const res = await window.api.get("/my-check-outs", {
          params: { page: state.page, limit: state.limit },
        });
        items = res.data?.data || [];
        state.meta = res.data?.meta || null;

        if (!items.length) {
          stateBox.hidden = false;
          stateTitle.textContent = "Belum ada riwayat check-out";
          stateText.textContent =
            "Kamar yang sudah selesai di-check-out akan muncul di sini.";
          paginationBox.hidden = true;
          return;
        }

        const frag = document.createDocumentFragment();
        items.forEach((co) => {
          const late = co.days_late > 0;
          frag.appendChild(
            createCard({
              imgUrl: co.room?.thumbnail_url,
              badgeText: late
                ? `Terlambat ${co.days_late} hari`
                : "Selesai Check-Out",
              badgeCls: late ? "badge--occupied" : "badge--available",
              category: co.room?.category?.name || "Check-Out",
              title: `Kamar ${co.room?.room_number || "-"}`,
              desc:
                co.note || co.room?.description || "Check-out telah dicatat.",
              priceLabel: window.formatDateID(co.created_at),
              priceVal: window.formatIDR(co.room?.price_per_day || 0),
              href: `/my-check-outs/${co.id}`,
            }),
          );
        });
        grid.appendChild(frag);
      } else {
        const res = await window.api.get("/my-check-ins", {
          params: { page: state.page, limit: state.limit, status: state.tab },
        });
        items = res.data?.data || [];
        state.meta = res.data?.meta || null;

        if (!items.length) {
          stateBox.hidden = false;
          stateTitle.textContent =
            state.tab === "pending"
              ? "Tidak ada tagihan menunggu pembayaran"
              : "Belum ada kamar yang sedang direservasi";
          stateText.textContent =
            "Pilih kamar favorit Anda untuk membuat reservasi baru.";
          paginationBox.hidden = true;
          return;
        }

        const frag = document.createDocumentFragment();
        items.forEach((ci) => {
          const paySt = window.PAYMENT_STATUS_MAP[ci.payment?.status] || {
            label: ci.payment?.status || "Pending",
            cls: "badge--occupied",
          };
          frag.appendChild(
            createCard({
              imgUrl: ci.room?.thumbnail_url,
              badgeText: paySt.label,
              badgeCls: paySt.cls,
              category: ci.room?.category?.name || "Reservasi",
              title: `Kamar ${ci.room?.room_number || "-"}`,
              desc: ci.note || ci.room?.description || `Atas nama ${ci.name}`,
              priceLabel: `${ci.reservation_duration} malam`,
              priceVal: window.formatIDR(ci.payment?.gross_amount || 0),
              href: `/my-check-ins/${ci.id}`,
            }),
          );
        });
        grid.appendChild(frag);
      }

      renderPagination();
    } catch (err) {
      paginationBox.hidden = true;
      stateBox.hidden = false;
      stateTitle.textContent = "Gagal memuat reservasi";
      stateText.textContent = window.getApiErrorMessage(err);
    }
  }

  tabsWrap.addEventListener("click", (e) => {
    const btn = e.target.closest("[data-tab]");
    if (!btn) return;
    tabsWrap
      .querySelectorAll("[data-tab]")
      .forEach((el) => el.setAttribute("aria-selected", "false"));
    btn.setAttribute("aria-selected", "true");
    state.tab = btn.dataset.tab;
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
