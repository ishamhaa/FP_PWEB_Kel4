/**
 * navbar.js — komponen navbar reusable.
 *
 * Cara pakai di halaman (view/pages/**): taruh <div data-navbar></div>.
 * Markup diambil dari <template id="tpl-navbar"> (layouts/main.html) yang
 * berisi layouts/navbar.html hasil render Go template (username, role, dsb).
 */
(() => {
  "use strict";

  const template = document.getElementById("tpl-navbar");
  const mounts = document.querySelectorAll("[data-navbar]");
  if (!template || mounts.length === 0) return;

  mounts.forEach((mount) =>
    mount.replaceChildren(template.content.cloneNode(true)),
  );

  const nav = document.querySelector("[data-site-nav]");
  const toggle = document.querySelector("[data-nav-toggle]");
  const links = [...document.querySelectorAll(".site-nav__link")];
  const path = window.location.pathname.replace(/\/+$/, "") || "/";

  /* ---------- Menu mobile ---------- */
  const setOpen = (open) => {
    if (!nav || !toggle) return;
    nav.classList.toggle("is-open", open);
    toggle.setAttribute("aria-expanded", String(open));
    toggle.setAttribute(
      "aria-label",
      open ? "Tutup menu navigasi" : "Buka menu navigasi",
    );
  };
  toggle?.addEventListener("click", () =>
    setOpen(!nav.classList.contains("is-open")),
  );
  nav?.addEventListener("click", (event) => {
    if (event.target.closest("a")) setOpen(false);
  });
  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && nav?.classList.contains("is-open")) {
      setOpen(false);
      toggle?.focus();
    }
  });
  document.addEventListener("click", (event) => {
    if (!nav?.classList.contains("is-open")) return;
    if (!event.target.closest("[data-site-nav], [data-nav-toggle]"))
      setOpen(false);
  });
  window
    .matchMedia("(min-width: 961px)")
    .addEventListener("change", (e) => e.matches && setOpen(false));

  /* ---------- Status aktif ---------- */
  const setActive = (link) => {
    links.forEach((item) => {
      const active = item === link;
      item.classList.toggle("is-active", active);
      if (active)
        item.setAttribute(
          "aria-current",
          item.dataset.navPath ? "page" : "location",
        );
      else item.removeAttribute("aria-current");
    });
  };

  // Halaman lain (mis. /admin): aktif berdasarkan path.
  const pathLink = links.find((item) => item.dataset.navPath === path);
  if (pathLink) {
    setActive(pathLink);
  } else if (path === "/") {
    // Landing page: aktif mengikuti section yang sedang dilihat (scroll-spy).
    // Dicari ulang tiap update karena footer (#kontak) di-mount setelah navbar.
    const getSections = () =>
      links
        .map((link) => ({
          link,
          el: document.getElementById(link.dataset.navSection || ""),
        }))
        .filter((item) => item.el);

    let ticking = false;
    const update = () => {
      ticking = false;
      const sections = getSections();
      const offset =
        (document.querySelector(".site-header")?.offsetHeight || 72) + 120;
      const atBottom =
        window.innerHeight + window.scrollY >=
        document.documentElement.scrollHeight - 4;
      let current = sections[0];
      for (const item of sections) {
        if (item.el.getBoundingClientRect().top <= offset) current = item;
      }
      if (atBottom) current = sections[sections.length - 1];
      if (current) setActive(current.link);
    };
    window.addEventListener(
      "scroll",
      () => {
        if (!ticking) {
          ticking = true;
          requestAnimationFrame(update);
        }
      },
      { passive: true },
    );
    window.addEventListener("resize", update);
    update();
  }

  /* ---------- Logout (axios) ---------- */
  document.addEventListener("click", async (event) => {
    const button = event.target.closest("[data-logout]");
    if (!button) return;
    event.preventDefault();

    if (!window.api) {
      window.showToast?.("Layanan belum siap. Muat ulang halaman.", "error");
      return;
    }

    button.disabled = true;
    try {
      await window.api.post("/auth/logout");
      window.location.assign("/login");
    } catch (error) {
      window.showToast?.(
        window.getApiErrorMessage(error, "Gagal keluar. Coba lagi."),
        "error",
      );
      button.disabled = false;
    }
  });
})();
