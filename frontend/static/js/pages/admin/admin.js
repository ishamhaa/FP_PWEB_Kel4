(() => {
  const el = document.getElementById("cuaca-hotel");
  if (!el) return;

  window.api
    .get("/weather")
    .then((response) => {
      const { temperature, wind_speed, condition } = response.data.data;
      el.innerHTML = `
        <dt>Cuaca saat ini</dt>
        <dd>${condition}, ${temperature}°C (angin ${wind_speed} km/j)</dd>
      `;
    })
    .catch(() => {
      el.innerHTML = `<dt>Cuaca saat ini</dt><dd>Tidak tersedia</dd>`;
    });
})();