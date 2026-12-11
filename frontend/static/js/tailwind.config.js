// Konfigurasi Tailwind CDN. Dimuat tepat setelah script CDN di layouts/main.html.
// Preflight dimatikan supaya reset & tipografi dari globals.css tidak tertimpa.
window.tailwind = window.tailwind || {};
window.tailwind.config = {
  corePlugins: { preflight: false },
  theme: {
    extend: {
      colors: {
        brand: {
          50: "#fdf2f3",
          100: "#fbe4e7",
          600: "#9d1f32",
          700: "#7a1626",
          800: "#5c101d",
        },
        accent: { 500: "#e9783d", 700: "#a8471a" },
        ink: "#231f20",
        muted: "#6b6264",
      },
      fontFamily: { sans: ['"Plus Jakarta Sans"', "system-ui", "sans-serif"] },
    },
  },
};
