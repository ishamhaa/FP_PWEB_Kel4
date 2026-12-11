/**
 * home.js — logic landing page "/" (view/pages/home/index.html).
 *
 * Mengambil data lewat axios (window.api dari globals.js):
 *   GET /api/v1/rooms?page=1&limit=100       → kartu kamar + statistik total kamar
 *   GET /api/v1/categories?page=1&limit=100  → chip filter + statistik kelas kamar
 *
 * Catatan backend: GET /rooms membalas 404 "data not found" jika tabel kosong,
 * sehingga 404 diperlakukan sebagai "belum ada kamar", bukan error.
 */
(() => {
  "use strict";

  const MAX_CARDS = 6; // 3 kolom x 2 baris di desktop
  const FALLBACK_IMAGE = "/images/lobby-900.jpg";
  const STATUS_LABEL = {
    available: "Tersedia",
    occupied: "Terisi",
    maintenance: "Perawatan",
  };
  const rupiah = new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    maximumFractionDigits: 0,
  });

  const grid = document.querySelector("[data-room-grid]");
  const filter = document.querySelector("[data-category-filter]");
  const state = document.querySelector("[data-room-state]");
  const stateTitle = document.querySelector("[data-room-state-title]");
  const stateText = document.querySelector("[data-room-state-text]");
  const retry = document.querySelector("[data-room-retry]");
  const cardTemplate = document.getElementById("tpl-room-card");
  const skeletonHTML = grid?.innerHTML || "";
  if (!grid || !cardTemplate) return;

  let rooms = [];
  let activeCategory = "all";

  /* ---------- Statistik di hero ---------- */
  const setStat = (key, value) => {
    const el = document.querySelector(`[data-stat="${key}"]`);
    if (!el) return;
    el.classList.remove("is-loading");
    el.textContent = value;
  };

  /* ---------- State: kosong / error ---------- */
  const showState = ({ title, text, canRetry }) => {
    grid.hidden = true;
    grid.setAttribute("aria-busy", "false");
    state.hidden = false;
    stateTitle.textContent = title;
    stateText.textContent = text;
    retry.hidden = !canRetry;
  };
  const hideState = () => {
    state.hidden = true;
    grid.hidden = false;
  };

  /* ---------- Render kartu kamar ---------- */
  const createCard = (room) => {
    const node = cardTemplate.content.cloneNode(true);
    const categoryName = room.category?.name || "Kamar";
    const status = room.room_status || "available";

    const img = node.querySelector("[data-room-img]");
    img.src = room.thumbnail_url || FALLBACK_IMAGE;
    img.alt = `Kamar ${room.room_number}, ${categoryName}`;
    img.addEventListener("error", () => (img.src = FALLBACK_IMAGE), {
      once: true,
    });

    const badge = node.querySelector("[data-room-status]");
    badge.textContent = STATUS_LABEL[status] || status;
    badge.classList.add(
      `badge--${STATUS_LABEL[status] ? status : "maintenance"}`,
    );

    node.querySelector("[data-room-category]").textContent = categoryName;
    node.querySelector("[data-room-title]").textContent =
      `Kamar ${room.room_number}`;
    node.querySelector("[data-room-desc]").textContent = room.description || "";
    node.querySelector("[data-room-price]").textContent = rupiah.format(
      room.price_per_day || 0,
    );
    return node;
  };

  const renderRooms = () => {
    const list = rooms
      .filter(
        (room) =>
          activeCategory === "all" || room.category?.name === activeCategory,
      )
      .slice(0, MAX_CARDS);

    if (list.length === 0) {
      showState({
        title: "Belum ada kamar di kelas ini",
        text: "Coba pilih kelas kamar lain atau lihat semua kamar.",
        canRetry: false,
      });
      return;
    }
    hideState();
    grid.replaceChildren(...list.map(createCard));
    grid.setAttribute("aria-busy", "false");
  };

  /* ---------- Chip filter kelas kamar ---------- */
  const renderFilter = (categories) => {
    if (!filter || categories.length === 0) return;
    const counts = rooms.reduce((acc, room) => {
      const name = room.category?.name;
      if (name) acc[name] = (acc[name] || 0) + 1;
      return acc;
    }, {});

    const makeChip = (value, label, count) => {
      const chip = document.createElement("button");
      chip.type = "button";
      chip.className = "chip";
      chip.dataset.value = value;
      chip.setAttribute("aria-pressed", String(value === activeCategory));
      chip.append(label);
      const badge = document.createElement("span");
      badge.className = "chip__count";
      badge.textContent = String(count);
      chip.append(badge);
      return chip;
    };

    filter.replaceChildren(
      makeChip("all", "Semua", rooms.length),
      ...categories.map((c) => makeChip(c.name, c.name, counts[c.name] || 0)),
    );
    filter.hidden = false;
  };

  filter?.addEventListener("click", (event) => {
    const chip = event.target.closest(".chip");
    if (!chip) return;
    activeCategory = chip.dataset.value;
    filter
      .querySelectorAll(".chip")
      .forEach((c) => c.setAttribute("aria-pressed", String(c === chip)));
    renderRooms();
  });

  /* ---------- Ambil data ---------- */
  const load = async () => {
    hideState();
    grid.innerHTML = skeletonHTML;
    grid.setAttribute("aria-busy", "true");

    if (!window.api) {
      setStat("rooms", "—");
      setStat("categories", "—");
      showState({
        title: "Data kamar belum dapat dimuat",
        text: "Komponen jaringan gagal dimuat. Periksa koneksi internet lalu muat ulang halaman.",
        canRetry: false,
      });
      return;
    }

    const [roomsResult, categoriesResult] = await Promise.allSettled([
      window.api.get("/rooms", { params: { page: 1, limit: 100 } }),
      window.api.get("/categories", { params: { page: 1, limit: 100 } }),
    ]);

    // Kategori (opsional: kalau gagal, chip tidak ditampilkan)
    let categories = [];
    if (categoriesResult.status === "fulfilled") {
      const body = categoriesResult.value.data;
      categories = Array.isArray(body?.data) ? body.data : [];
      setStat("categories", String(body?.meta?.total_row ?? categories.length));
    } else {
      setStat("categories", "—");
    }

    // Kamar
    if (roomsResult.status === "rejected") {
      const error = roomsResult.reason;
      if (error?.response?.status === 404) {
        rooms = [];
        setStat("rooms", "0");
        showState({
          title: "Kamar sedang disiapkan",
          text: "Belum ada kamar yang dapat ditampilkan. Silakan kembali beberapa saat lagi.",
          canRetry: false,
        });
      } else {
        setStat("rooms", "—");
        showState({
          title: "Data kamar belum dapat dimuat",
          text: window.getApiErrorMessage(
            error,
            "Terjadi kendala saat memuat kamar.",
          ),
          canRetry: true,
        });
      }
      return;
    }

    const body = roomsResult.value.data;
    rooms = (Array.isArray(body?.data) ? body.data : []).sort((a, b) => {
      // tampilkan kamar tersedia lebih dulu, lalu urut nomor kamar
      const avail =
        Number(b.room_status === "available") -
        Number(a.room_status === "available");
      return avail || a.room_number - b.room_number;
    });
    setStat("rooms", String(body?.meta?.total_row ?? rooms.length));

    if (categories.length === 0) {
      // fallback: bentuk kategori dari data kamar
      categories = [
        ...new Set(rooms.map((r) => r.category?.name).filter(Boolean)),
      ].map((name) => ({ name }));
    }
    renderFilter(categories);
    renderRooms();
  };

  retry?.addEventListener("click", load);
  load();
})();
