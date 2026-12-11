/**
 * footer.js — komponen footer reusable.
 *
 * Cara pakai di halaman (view/pages/**): taruh <div data-footer></div>.
 * Markup diambil dari <template id="tpl-footer"> (layouts/footer.html).
 */
(() => {
  "use strict";

  const template = document.getElementById("tpl-footer");
  if (!template) return;

  document.querySelectorAll("[data-footer]").forEach((mount) => {
    mount.replaceChildren(template.content.cloneNode(true));
  });
})();
