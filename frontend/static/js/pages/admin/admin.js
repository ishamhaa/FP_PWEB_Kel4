
(() => {
  const sidebarLinks = document.querySelectorAll("[data-hash-link]");
  const titleEl = document.querySelector("[data-section-title]");
  const limitWrap = document.querySelector("[data-limit-wrap]");
  const limitSelect = document.querySelector("[data-limit-select]");
  const createCta = document.querySelector("[data-create-cta]");
  const alertBox = document.querySelector("[data-admin-alert]");
  const alertText = document.querySelector("[data-admin-alert-text]");
  const tableWrap = document.querySelector("[data-table-wrap]");
  const thead = document.querySelector("[data-table-head]");
  const tbody = document.querySelector("[data-table-body]");
  const accountPanel = document.querySelector("[data-account-panel]");
  const hotelPanel = document.querySelector("[data-hotel-panel]");
  const accountForm = document.querySelector("[data-admin-account-form]");
  const paginationBox = document.querySelector("[data-pagination]");
  const pageInfo = document.querySelector("[data-pagination-info]");
  const prevBtn = document.querySelector("[data-prev-page]");
  const nextBtn = document.querySelector("[data-next-page]");

  const HASH_ALIASES = {
    "": "hotel",
    room: "rooms",
    rooms: "rooms",
    category: "categories",
    categories: "categories",
    user: "users",
    users: "users",
    "check-in": "check-ins",
    "check-ins": "check-ins",
    "check-out": "check-outs",
    "check-outs": "check-outs",
    payment: "payments",
    payments: "payments",
    account: "account",
    hotel: "hotel",
  };

  const SECTION_CONFIG = {
    rooms: {
      title: "Daftar Kamar",
      endpoint: "/rooms",
      createHref: "/admin/room/new",
      createLabel: "+ Tambah Kamar",
      columns: ["No. Kamar", "Kategori", "Status", "Harga / Malam", "Aksi"],
      renderRow: (r) => [
        `#${r.room_number}`,
        r.category?.name || "—",
        r.room_status,
        window.formatIDR(r.price_per_day),
        {
          editHref: `/admin/room/${r.id}/edit`,
          deleteEndpoint: `/rooms/${r.id}`,
        },
      ],
    },
    categories: {
      title: "Daftar Kategori Kamar",
      endpoint: "/categories",
      createHref: "/admin/category/new",
      createLabel: "+ Tambah Kategori",
      columns: ["Nama Kategori", "Deskripsi", "Aksi"],
      renderRow: (c) => [
        c.name,
        c.description || "—",
        {
          editHref: `/admin/category/${c.id}/edit`,
          deleteEndpoint: `/categories/${c.id}`,
        },
      ],
    },
    users: {
      title: "Daftar Pengguna",
      endpoint: "/users",
      createHref: "/admin/user/new",
      createLabel: "+ Tambah Pengguna",
      columns: ["Username", "Email", "No. Telp", "Peran", "Aksi"],
      renderRow: (u) => {
        const canEdit = u.role === "cashier";
        const canDelete = u.role !== "admin";
        return [
          u.username,
          u.email,
          u.no_telp || "—",
          u.role,
          {
            editHref: canEdit ? `/admin/user/${u.id}/edit` : null,
            deleteEndpoint: canDelete ? `/users/${u.id}` : null,
          },
        ];
      },
    },
    "check-ins": {
      title: "Daftar Check-In",
      endpoint: "/check-ins",
      columns: [
        "Nama Tamu",
        "Kamar",
        "Durasi",
        "Total",
        "Status Bayar",
        "Aksi",
      ],
      renderRow: (ci) => [
        ci.name,
        ci.room?.room_number ? `#${ci.room.room_number}` : "—",
        `${ci.reservation_duration} malam`,
        window.formatIDR(ci.payment?.gross_amount || 0),
        ci.payment?.status || "pending",
        { deleteEndpoint: `/check-ins/${ci.id}` },
      ],
    },
    "check-outs": {
      title: "Daftar Check-Out",
      endpoint: "/check-outs",
      columns: ["Kamar", "Terlambat", "Catatan", "Waktu Check-Out", "Aksi"],
      renderRow: (co) => [
        co.room?.room_number ? `#${co.room.room_number}` : "—",
        co.days_late > 0 ? `${co.days_late} hari` : "Tepat waktu",
        co.note || "—",
        window.formatDateID(co.created_at),
        { deleteEndpoint: `/check-outs/${co.id}` },
      ],
    },
    payments: {
      title: "Daftar Pembayaran",
      endpoint: "/payments",
      columns: ["Order / ID", "Tipe", "Total", "Status", "Waktu Bayar", "Aksi"],
      renderRow: (p) => [
        p.id.slice(0, 8) + "…",
        p.payment_type || "—",
        window.formatIDR(p.gross_amount),
        p.status,
        window.formatDateID(p.paid_at),
        { deleteEndpoint: `/payments/${p.id}` },
      ],
    },

        hotel: {
      title: "Tentang Hotel",
    },

    account: {
      title: "Pengaturan Akun Administrator",
    },
  };

  const state = {
    section: "hotel",
    page: 1,
    limit: 10,
    meta: null,
  };

  function showAlert(msg, type = "error") {
    alertBox.hidden = false;
    alertBox.className = `alert ${type === "success" ? "alert--success" : "alert--error"}`;
    alertText.textContent = msg;
  }

  function resolveSectionFromHash() {
    const raw = window.location.hash.replace(/^#/, "").toLowerCase();
    return HASH_ALIASES[raw] || "hotel";
  }

  function buildActionsCell(actionCfg) {
    const td = document.createElement("td");
    const wrap = document.createElement("div");
    wrap.className = "table-actions";

    if (actionCfg.editHref) {
      const edit = document.createElement("a");
      edit.className = "button button--secondary";
      edit.href = actionCfg.editHref;
      edit.textContent = "Edit";
      wrap.appendChild(edit);
    }

    if (actionCfg.deleteEndpoint) {
      const del = document.createElement("button");
      del.type = "button";
      del.className = "button button--secondary";
      del.style.color = "var(--danger)";
      del.textContent = "Delete";
      del.addEventListener("click", async () => {
        if (!window.confirm("Yakin ingin menghapus data ini?")) return;
        try {
          await window.api.delete(actionCfg.deleteEndpoint);
          window.showToast("Data berhasil dihapus.");
          loadSectionData();
        } catch (err) {
          showAlert(window.getApiErrorMessage(err));
        }
      });
      wrap.appendChild(del);
    }

    td.appendChild(wrap);
    return td;
  }

  function renderTable(cfg, rows) {
    thead.innerHTML = "";
    tbody.innerHTML = "";

    const trHead = document.createElement("tr");
    cfg.columns.forEach((col) => {
      const th = document.createElement("th");
      th.textContent = col;
      trHead.appendChild(th);
    });
    thead.appendChild(trHead);

    if (!rows.length) {
      const tr = document.createElement("tr");
      const td = document.createElement("td");
      td.colSpan = cfg.columns.length;
      td.style.textAlign = "center";
      td.style.color = "var(--muted)";
      td.textContent = "Belum ada data.";
      tr.appendChild(td);
      tbody.appendChild(tr);
      return;
    }

    rows.forEach((item) => {
      const tr = document.createElement("tr");
      const cells = cfg.renderRow(item);
      cells.forEach((cell, idx) => {
        if (idx === cells.length - 1 && typeof cell === "object") {
          tr.appendChild(buildActionsCell(cell));
        } else {
          const td = document.createElement("td");
          td.textContent = String(cell);
          tr.appendChild(td);
        }
      });
      tbody.appendChild(tr);
    });
  }

  function renderPagination() {
    if (!state.meta || state.meta.total_row <= state.limit) {
      paginationBox.hidden = true;
      return;
    }
    paginationBox.hidden = false;
    pageInfo.textContent = `Halaman ${state.meta.page} dari ${state.meta.total_page} (Total ${state.meta.total_row} baris)`;
    prevBtn.disabled = state.meta.page <= 1;
    nextBtn.disabled = state.meta.page >= state.meta.total_page;
  }

    async function loadHotelInfo() {
    const setText = (selector, text) => {
      const el = document.querySelector(selector);
      if (el) el.textContent = text;
    };

    // limit=1 saja: yang dibutuhkan hanya meta.total_row (jumlah seluruh data)
    // 404 artinya tabel kosong, dihitung 0
    const total = (endpoint) =>
      window.api
        .get(endpoint, { params: { page: 1, limit: 1 } })
        .then((res) => res.data?.meta?.total_row ?? 0)
        .catch((err) =>
          err.response?.status === 404 ? 0 : Promise.reject(err),
        );

    // allSettled: kalau satu permintaan gagal, yang lain tetap tampil
    const [rooms, checkIns, checkOuts, weather] = await Promise.allSettled([
      total("/rooms"),
      total("/check-ins"),
      total("/check-outs"),
      window.api.get("/weather"),
    ]);

    const show = (result, selector) =>
      setText(selector, result.status === "fulfilled" ? String(result.value) : "—");
    show(rooms, "[data-hotel-rooms]");
    show(checkIns, "[data-hotel-checkins]");
    show(checkOuts, "[data-hotel-checkouts]");

    if (weather.status === "fulfilled") {
      const w = weather.value.data.data;
      setText("[data-hotel-weather]", `${w.condition}, ${w.temperature}°C`);
      setText("[data-hotel-wind]", `Angin ${w.wind_speed} km/j`);
    } else {
      setText("[data-hotel-weather]", "Tidak tersedia");
      setText("[data-hotel-wind]", "");
    }
  }



  async function loadSectionData() {
    alertBox.hidden = true;
    state.section = resolveSectionFromHash();
    const cfg = SECTION_CONFIG[state.section];

    sidebarLinks.forEach((link) => {
      link.classList.toggle(
        "is-active",
        link.dataset.hashLink === state.section,
      );
    });
    titleEl.textContent = cfg.title;

    hotelPanel.hidden = state.section !== "hotel";

    if (state.section === "hotel") {
      tableWrap.hidden = true;
      limitWrap.hidden = true;
      createCta.hidden = true;
      paginationBox.hidden = true;
      accountPanel.hidden = true;
      loadHotelInfo();
      return;
    }


    if (state.section === "account") {
      tableWrap.hidden = true;
      limitWrap.hidden = true;
      createCta.hidden = true;
      paginationBox.hidden = true;
      accountPanel.hidden = false;
      return;
    }

    accountPanel.hidden = true;
    tableWrap.hidden = false;
    limitWrap.hidden = false;

    if (cfg.createHref) {
      createCta.hidden = false;
      createCta.href = cfg.createHref;
      createCta.textContent = cfg.createLabel;
    } else {
      createCta.hidden = true;
    }

    try {
      const res = await window.api.get(cfg.endpoint, {
        params: { page: state.page, limit: state.limit },
      });
      const rows = res.data?.data || [];
      state.meta = res.data?.meta || null;
      renderTable(cfg, rows);
      renderPagination();
    } catch (err) {
      renderTable(cfg, []);
      paginationBox.hidden = true;
      showAlert(window.getApiErrorMessage(err));
    }
  }

  window.addEventListener("hashchange", () => {
    state.page = 1;
    loadSectionData();
  });

  limitSelect.addEventListener("change", () => {
    state.limit = Number(limitSelect.value || 10);
    state.page = 1;
    loadSectionData();
  });

  prevBtn.addEventListener("click", () => {
    if (state.page > 1) {
      state.page -= 1;
      loadSectionData();
    }
  });
  nextBtn.addEventListener("click", () => {
    if (state.meta && state.page < state.meta.total_page) {
      state.page += 1;
      loadSectionData();
    }
  });

  if (accountForm) {
    if (window.initPasswordToggles) window.initPasswordToggles(accountForm);
    accountForm.addEventListener("submit", async (e) => {
      e.preventDefault();
      alertBox.hidden = true;
      const payload = {
        username: accountForm.username.value.trim(),
        email: accountForm.email.value.trim(),
        no_telp: accountForm.no_telp.value.trim(),
      };
      const pwd = accountForm.password.value.trim();
      if (pwd) payload.password = pwd;

      try {
        await window.api.put(`/users/${window.currentUser.id}`, payload);
        showAlert("Profil administrator berhasil diperbarui.", "success");
        accountForm.password.value = "";
      } catch (err) {
        showAlert(window.getApiErrorMessage(err));
      }
    });
  }

  loadSectionData();
})();
