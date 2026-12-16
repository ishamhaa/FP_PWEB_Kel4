(() => {
  const grid = document.querySelector("[data-room-grid]");
  const filterWrap = document.querySelector("[data-category-filter]");
  const currencySelect = document.querySelector("[data-currency-select]");
  const rateInfo = document.querySelector("[data-rate-info]");
  const stateBox = document.querySelector("[data-room-state]");
  const stateTitle = document.querySelector("[data-room-state-title]");
  const stateText = document.querySelector("[data-room-state-text]");
  const retryBtn = document.querySelector("[data-room-retry]");
  const paginationBox = document.querySelector("[data-pagination]");
  const pageInfo = document.querySelector("[data-pagination-info]");
  const prevBtn = document.querySelector("[data-prev-page]");
  const nextBtn = document.querySelector("[data-next-page]");
  const tpl = document.getElementById("tpl-room-card");

  const state = {
    page: 1,
    limit: 6,
    category: "",
    currency: "IDR",
    usdRate: null,
    rooms: [],
    meta: null,
  };

  function setState(title, text, showRetry = false) {
    stateBox.hidden = false;
    stateTitle.textContent = title;
    stateText.textContent = text;
    retryBtn.hidden = !showRetry;
  }

  function clearState() {
    stateBox.hidden = true;
  }

  function formatPrice(idr) {
    if (state.currency === "USD" && state.usdRate) {
      return window.formatUSD(idr, state.usdRate);
    }
    return window.formatIDR(idr);
  }

  function renderRooms() {
    grid.innerHTML = "";
    grid.setAttribute("aria-busy", "false");

    if (!state.rooms.length) {
      paginationBox.hidden = true;
      setState(
        "Kamar tidak ditemukan",
        "Belum ada kamar tersedia untuk kategori yang dipilih.",
      );
      return;
    }

    clearState();
    const frag = document.createDocumentFragment();

    state.rooms.forEach((room) => {
      const node = tpl.content.cloneNode(true);
      const img = node.querySelector("[data-room-img]");
      const statusEl = node.querySelector("[data-room-status]");
      const catEl = node.querySelector("[data-room-category]");
      const titleEl = node.querySelector("[data-room-title]");
      const descEl = node.querySelector("[data-room-desc]");
      const priceEl = node.querySelector("[data-room-price]");
      const detailLink = node.querySelector("[data-room-detail]");

      img.src = room.thumbnail_url || "/images/lobby-900.jpg";
      img.alt = `Kamar ${room.room_number}`;
      img.onerror = () => {
        img.src = "/images/lobby-900.jpg";
      };

      const st = window.ROOM_STATUS_MAP[room.room_status] || {
        label: room.room_status,
        cls: "badge--maintenance",
      };
      statusEl.textContent = st.label;
      statusEl.className = `badge ${st.cls}`;

      catEl.textContent = room.category?.name || "Kamar Hotel";
      titleEl.textContent = `Kamar ${room.room_number}`;
      descEl.textContent = room.description || "";
      priceEl.textContent = formatPrice(room.price_per_day);
      detailLink.href = `/rooms/${room.id}`;

      frag.appendChild(node);
    });

    grid.appendChild(frag);
    renderPagination();
  }

  function renderPagination() {
    if (!state.meta || state.meta.total_row <= state.limit) {
      paginationBox.hidden = true;
      return;
    }
    paginationBox.hidden = false;
    pageInfo.textContent = `Halaman ${state.meta.page} dari ${state.meta.total_page} (${state.meta.total_row} kamar)`;
    prevBtn.disabled = state.meta.page <= 1;
    nextBtn.disabled = state.meta.page >= state.meta.total_page;
  }

  async function loadCategories() {
    try {
      const res = await window.api.get("/categories", {
        params: { page: 1, limit: 50 },
      });
      const categories = res.data?.data || [];
      categories.forEach((cat) => {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "chip";
        btn.dataset.category = cat.name;
        btn.setAttribute("aria-pressed", "false");
        btn.textContent = cat.name;
        filterWrap.appendChild(btn);
      });
    } catch {
      // Abaikan jika gagal memuat chip tambahan
    }
  }

  async function loadRooms() {
    clearState();
    grid.setAttribute("aria-busy", "true");
    try {
      const res = await window.api.get("/rooms", {
        params: {
          page: state.page,
          limit: state.limit,
          category: state.category || undefined,
        },
      });
      state.rooms = res.data?.data || [];
      state.meta = res.data?.meta || null;
      renderRooms();
    } catch (err) {
      grid.innerHTML = "";
      grid.setAttribute("aria-busy", "false");
      paginationBox.hidden = true;
      setState(
        "Gagal memuat daftar kamar",
        window.getApiErrorMessage(err),
        true,
      );
    }
  }

  async function ensureUSDRate() {
    if (state.usdRate) return true;
    try {
      const resp = await window.axios.get(
        "https://api.frankfurter.dev/v1/latest?base=IDR&symbols=USD",
        { timeout: 8000 },
      );
      const usd = resp.data?.rates?.USD;
      if (!usd) throw new Error("Rate kosong");
      state.usdRate = usd;
      const idrPerUsd = Math.round(1 / usd).toLocaleString("id-ID");
      rateInfo.textContent = `1 USD ≈ Rp ${idrPerUsd} (Frankfurter)`;
      rateInfo.hidden = false;
      return true;
    } catch {
      window.showToast("Gagal mengambil kurs USD dari Frankfurter.", "error");
      currencySelect.value = "IDR";
      state.currency = "IDR";
      return false;
    }
  }

  filterWrap.addEventListener("click", (e) => {
    const btn = e.target.closest("[data-category]");
    if (!btn) return;
    filterWrap
      .querySelectorAll("[data-category]")
      .forEach((el) => el.setAttribute("aria-pressed", "false"));
    btn.setAttribute("aria-pressed", "true");
    state.category = btn.dataset.category || "";
    state.page = 1;
    loadRooms();
  });

  currencySelect.addEventListener("change", async () => {
    state.currency = currencySelect.value;
    if (state.currency === "USD") {
      const ok = await ensureUSDRate();
      if (!ok) return;
    } else {
      rateInfo.hidden = true;
    }
    renderRooms();
  });

  prevBtn.addEventListener("click", () => {
    if (state.page > 1) {
      state.page -= 1;
      loadRooms();
    }
  });

  nextBtn.addEventListener("click", () => {
    if (state.meta && state.page < state.meta.total_page) {
      state.page += 1;
      loadRooms();
    }
  });

  retryBtn.addEventListener("click", loadRooms);

  loadCategories();
  loadRooms();
})();
