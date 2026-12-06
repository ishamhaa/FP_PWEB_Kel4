/**
 * Navbar Component
 * Hotelku
 */

const Navbar = (() => {
  const getUserData = () => {
    const body = document.body;

    const isAuthed = body.dataset.isAuthed === "true";

    return {
      isAuthed,
      id: body.dataset.userId || "",
      username: body.dataset.username || "",
      email: body.dataset.email || "",
      role: body.dataset.role || "",
    };
  };

  const createUserIcon = () => {
    const icon = document.createElement("span");

    icon.className =
      "flex h-10 w-10 items-center justify-center rounded-full bg-hotel-100 text-hotel-700";

    icon.innerHTML = `
      <svg
        xmlns="http://www.w3.org/2000/svg"
        width="21"
        height="21"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="1.8"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
      >
        <circle cx="12" cy="8" r="4" />
        <path d="M5 21v-2a7 7 0 0 1 14 0v2" />
      </svg>
    `;

    return icon;
  };

  const createNavbar = () => {
    const user = getUserData();

    const nav = document.createElement("nav");
    nav.className =
      "sticky top-0 z-50 w-full border-b border-slate-200/80 bg-white/95 backdrop-blur-md";

    const container = document.createElement("div");
    container.className =
      "mx-auto flex h-18 max-w-7xl items-center justify-between px-5 py-3 sm:px-8";

    // Brand
    const brand = document.createElement("a");
    brand.href = "/";
    brand.className =
      "flex items-center gap-2 text-xl font-extrabold tracking-tight text-hotel-950";

    brand.textContent = "Hotelku";

    // Navigation actions
    const actions = document.createElement("div");
    actions.className = "flex items-center gap-3";

    if (user.isAuthed) {
      // User information
      const userInfo = document.createElement("div");
      userInfo.className = "flex items-center gap-3";

      const icon = createUserIcon();

      const userText = document.createElement("div");
      userText.className = "hidden text-right sm:block";

      const username = document.createElement("p");
      username.className = "text-sm font-bold text-hotel-950";
      username.textContent = user.username || "Pengguna";

      const role = document.createElement("p");
      role.className = "text-xs capitalize text-slate-500";
      role.textContent = user.role || "User";

      userText.append(username, role);
      userInfo.append(icon, userText);

      // Logout button
      const logoutButton = document.createElement("button");
      logoutButton.type = "button";
      logoutButton.setAttribute("btn-logout", "");
      logoutButton.className =
        "rounded-xl border border-slate-200 px-4 py-2 text-sm font-semibold text-slate-600 transition hover:border-red-200 hover:bg-red-50 hover:text-red-600";

      logoutButton.textContent = "Logout";

      actions.append(userInfo, logoutButton);
    } else {
      // Login button
      const loginButton = document.createElement("a");
      loginButton.href = "/login";
      loginButton.className =
        "rounded-xl bg-hotel-700 px-5 py-2.5 text-sm font-bold text-white transition hover:bg-hotel-800";

      loginButton.textContent = "Login";

      actions.append(loginButton);
    }

    container.append(brand, actions);
    nav.append(container);

    return nav;
  };

  const init = () => {
    const mountPoints = document.querySelectorAll("[data-navbar]");

    mountPoints.forEach((mountPoint) => {
      mountPoint.replaceChildren(createNavbar());
    });
  };

  return { init };
})();

document.addEventListener("DOMContentLoaded", Navbar.init);
