const THEME_KEY = "recruitment-portal-theme";

const savedTheme = localStorage.getItem(THEME_KEY);

const systemPrefersDark =
    window.matchMedia("(prefers-color-scheme: dark)").matches;

const initialTheme =
    savedTheme ||
    (systemPrefersDark ? "dark" : "light");

// Apply the theme immediately.
document.documentElement.dataset.theme = initialTheme;


document.addEventListener("DOMContentLoaded", () => {

    const themeButton = document.getElementById("theme-toggle");

    if (!themeButton) {
        return;
    }

    function updateButton() {

        const currentTheme =
            document.documentElement.dataset.theme;

        const isDark = currentTheme === "dark";

        themeButton.textContent =
            isDark ? "Light Mode" : "Dark Mode";

        themeButton.setAttribute(
            "aria-pressed",
            String(isDark)
        );

    }

    themeButton.addEventListener("click", () => {

        const currentTheme =
            document.documentElement.dataset.theme;

        const newTheme =
            currentTheme === "dark" ? "light" : "dark";

        document.documentElement.dataset.theme = newTheme;

        localStorage.setItem(THEME_KEY, newTheme);

        updateButton();

    });

    updateButton();

});