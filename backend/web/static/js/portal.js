"use strict";

/*
 * Portal - shared browser helpers for the recruiter, admin and notification
 * pages (the "View" layer helpers). Pages call Portal.init() first, then use
 * Portal.api() to talk to the Gin backend. No business rules live here: the
 * backend validates everything; this file only handles presentation concerns
 * such as the navigation bar, formatting and messages.
 */
(function () {

    // ------------------------------------------------------------------
    // Authentication token (stored by the Supabase client on login)
    // ------------------------------------------------------------------

    function getToken() {
        try {
            const entry = Object.entries(localStorage).find(
                ([key]) => key.startsWith("sb-") && key.endsWith("-auth-token")
            );

            if (!entry) {
                return null;
            }

            const session = JSON.parse(entry[1]);

            return session.access_token ||
                session.currentSession?.access_token ||
                null;

        } catch (error) {
            console.error("Unable to read the authentication session:", error);
            return null;
        }
    }

    // ------------------------------------------------------------------
    // API helper
    // ------------------------------------------------------------------

    class ApiError extends Error {
        constructor(message, status) {
            super(message);
            this.status = status;
        }
    }

    /**
     * api("/api/v1/...", { method, body, query, formData })
     * Returns the parsed JSON body. Throws ApiError(message, status).
     */
    async function api(path, options = {}) {
        const headers = { Accept: "application/json" };
        const token = getToken();

        if (token) {
            headers.Authorization = `Bearer ${token}`;
        }

        let url = path;

        if (options.query) {
            const params = new URLSearchParams();

            Object.entries(options.query).forEach(([key, value]) => {
                if (value !== undefined && value !== null && value !== "") {
                    params.set(key, value);
                }
            });

            const text = params.toString();

            if (text) {
                url += (url.includes("?") ? "&" : "?") + text;
            }
        }

        const request = { method: options.method || "GET", headers };

        if (options.formData) {
            request.body = options.formData;
        } else if (options.body !== undefined) {
            headers["Content-Type"] = "application/json";
            request.body = JSON.stringify(options.body);
        }

        let response;

        try {
            response = await fetch(url, request);
        } catch (error) {
            throw new ApiError("Network error. Check your connection.", 0);
        }

        let data = null;

        try {
            data = await response.json();
        } catch (error) {
            data = null;
        }

        if (!response.ok) {
            if (response.status === 401) {
                window.location.assign("/login");
            }

            throw new ApiError(
                (data && data.error) || `Request failed (${response.status}).`,
                response.status
            );
        }

        return data;
    }

    // ------------------------------------------------------------------
    // Formatting and escaping
    // ------------------------------------------------------------------

    function esc(value) {
        return String(value ?? "").replace(/[&<>"']/g, (ch) => ({
            "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"
        }[ch]));
    }

    function fmtDateTime(iso) {
        if (!iso) { return "-"; }
        const d = new Date(iso);
        return Number.isNaN(d.getTime()) ? "-" : d.toLocaleString([], {
            year: "numeric", month: "short", day: "numeric",
            hour: "2-digit", minute: "2-digit"
        });
    }

    function fmtDate(iso) {
        if (!iso) { return "-"; }
        const d = new Date(iso);
        return Number.isNaN(d.getTime()) ? "-" : d.toLocaleDateString([], {
            year: "numeric", month: "short", day: "numeric"
        });
    }

    // <input type="datetime-local"> value -> ISO string (UTC), and back.
    function localInputToIso(value) {
        return value ? new Date(value).toISOString() : "";
    }

    function isoToLocalInput(iso) {
        if (!iso) { return ""; }
        const d = new Date(iso);
        const pad = (n) => String(n).padStart(2, "0");
        return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}` +
            `T${pad(d.getHours())}:${pad(d.getMinutes())}`;
    }

    const LABELS = {
        // job lifecycle
        draft: "Draft", published: "Published", closed: "Closed", archived: "Archived",
        // moderation
        visible: "Visible", hidden: "Hidden",
        // application stages
        submitted: "Submitted", under_review: "Under Review",
        shortlisted: "Shortlisted", rejected: "Rejected",
        interview: "Interview", offered: "Offered", hired: "Hired", withdrawn: "Withdrawn",
        // company verification
        unverified: "Not verified", pending: "Pending review",
        verified: "Verified",
        // reports
        dismissed: "Dismissed", job_hidden: "Job hidden",
        // interviews
        scheduled: "Scheduled", completed: "Completed", cancelled: "Cancelled",
        no_show: "No show", open: "Open",
        // employment types
        internship: "Internship", full_time: "Full time", part_time: "Part time",
        contract: "Contract", temporary: "Temporary",
        onsite: "On-site", hybrid: "Hybrid", remote: "Remote"
    };

    function label(value) {
        return LABELS[value] || String(value ?? "").replace(/_/g, " ");
    }

    /** Coloured status pill, e.g. badge("published"). */
    function badge(value) {
        return `<span class="badge badge-${esc(value)}">${esc(label(value))}</span>`;
    }

    // ------------------------------------------------------------------
    // Messages
    // ------------------------------------------------------------------

    function toast(message, type = "info") {
        let box = document.getElementById("portal-toast");

        if (!box) {
            box = document.createElement("div");
            box.id = "portal-toast";
            box.setAttribute("role", "status");
            box.setAttribute("aria-live", "polite");
            document.body.appendChild(box);
        }

        const item = document.createElement("div");
        item.className = `toast toast-${type}`;
        item.textContent = message;
        box.appendChild(item);

        setTimeout(() => item.remove(), type === "error" ? 7000 : 4000);
    }

    /** Show a message inside a page element (e.g. <div id="page-message">). */
    function showMessage(element, message, type = "info") {
        if (!element) { return; }
        element.textContent = message;
        element.className = `status-message ${type}`;
        element.hidden = !message;
    }

    // ------------------------------------------------------------------
    // Navigation by role
    // ------------------------------------------------------------------

    const NAV = {
        candidate: [
            ["jobs", "Browse Jobs", "/jobs"],
            ["recommendations", "Jobs For You", "/candidate/recommendations"],
            ["applications", "My Applications", "/candidate/applications"],
            ["interviews", "Interviews", "/candidate/interviews"],
            ["profile", "My Profile", "/candidate/profile"]
        ],
        recruiter: [
            ["jobs", "Vacancies", "/recruiter/jobs"],
            ["applicants", "Applicants", "/recruiter/applicants"],
            ["interviews", "Interviews", "/recruiter/interviews"],
            ["analytics", "Analytics", "/recruiter/analytics"],
            ["company", "Company", "/recruiter/company"]
        ],
        admin: [
            ["companies", "Company Verification", "/admin/companies"],
            ["reports", "Job Reports", "/admin/reports"]
        ]
    };

    function homeFor(roles) {
        if (roles.includes("admin")) { return "/admin/companies"; }
        if (roles.includes("recruiter")) { return "/recruiter/jobs"; }
        return "/candidate/profile";
    }

    function primaryRole(roles) {
        if (roles.includes("admin")) { return "admin"; }
        if (roles.includes("recruiter")) { return "recruiter"; }
        return "candidate";
    }

    async function signOut() {
        // Remove the Supabase session stored by auth.js, then go to login.
        try {
            Object.keys(localStorage)
                .filter((key) => key.startsWith("sb-") && key.endsWith("-auth-token"))
                .forEach((key) => localStorage.removeItem(key));
        } catch (error) {
            console.error(error);
        }

        window.location.assign("/login");
    }

    async function renderHeader(me, activeKey) {
        const host = document.getElementById("portal-header");

        if (!host) { return; }

        const role = primaryRole(me.roles);
        const links = NAV[role].map(([key, text, href]) =>
            `<a href="${href}"${key === activeKey ? ' class="active" aria-current="page"' : ""}>${esc(text)}</a>`
        ).join("");

        host.className = "portal-header";
        host.innerHTML = `
            <div class="header-inner">
                <a href="${homeFor(me.roles)}" class="brand">Recruitment Portal</a>
                <nav aria-label="Main navigation">
                    ${links}
                    <a href="/notifications"${activeKey === "notifications" ? ' class="active" aria-current="page"' : ""}>
                        Notifications <span id="portal-bell" class="bell" hidden>0</span>
                    </a>
                </nav>
                <div class="header-actions">
                    <span class="user-label">${esc(me.email)}</span>
                    <button type="button" id="theme-toggle" class="theme-toggle">Theme</button>
                    <button type="button" id="portal-signout" class="secondary-button small-button">Sign out</button>
                </div>
            </div>`;

        document.getElementById("portal-signout").addEventListener("click", signOut);

        // Re-run the theme button wiring from theme.js (it binds on DOMContentLoaded).
        const themeButton = document.getElementById("theme-toggle");
        const updateThemeLabel = () => {
            themeButton.textContent =
                document.documentElement.dataset.theme === "dark" ? "Light Mode" : "Dark Mode";
        };
        updateThemeLabel();
        themeButton.addEventListener("click", () => {
            const next = document.documentElement.dataset.theme === "dark" ? "light" : "dark";
            document.documentElement.dataset.theme = next;
            try { localStorage.setItem("recruitment-portal-theme", next); } catch (error) { /* ignore */ }
            updateThemeLabel();
        });

        refreshBell();
    }

    async function refreshBell() {
        const bell = document.getElementById("portal-bell");

        if (!bell) { return; }

        try {
            const result = await api("/api/v1/notifications/unread-count");
            bell.textContent = result.unread_count;
            bell.hidden = !result.unread_count;
        } catch (error) {
            bell.hidden = true;
        }
    }

    /**
     * init({ roles: ["recruiter"], active: "jobs" })
     * Verifies the visitor is signed in with one of the allowed roles, renders
     * the navigation bar and resolves with { user_id, email, roles }.
     * Otherwise redirects (to /login, or to the visitor's own home page).
     * Never resolves when it redirects.
     */
    async function init(options = {}) {
        if (!getToken()) {
            window.location.assign("/login");
            return new Promise(() => {});
        }

        let me;

        try {
            me = await api("/api/v1/me");
        } catch (error) {
            window.location.assign("/login");
            return new Promise(() => {});
        }

        const allowed = options.roles || [];

        if (allowed.length && !allowed.some((role) => me.roles.includes(role))) {
            window.location.assign(homeFor(me.roles));
            return new Promise(() => {});
        }

        await renderHeader(me, options.active);

        return me;
    }

    // Small helper for building <option> lists.
    function options(items, selected) {
        return items.map(([value, text]) =>
            `<option value="${esc(value)}"${value === selected ? " selected" : ""}>${esc(text)}</option>`
        ).join("");
    }

    window.Portal = {
        getToken, api, ApiError, esc, fmtDate, fmtDateTime,
        localInputToIso, isoToLocalInput, label, badge,
        toast, showMessage, init, homeFor, primaryRole, refreshBell, options
    };

})();
