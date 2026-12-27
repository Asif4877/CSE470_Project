"use strict";

// Notification center page (all roles): lists notifications with read/unread
// state; clicking one marks it read and opens the related page.
document.addEventListener("DOMContentLoaded", async () => {

    await Portal.init({ active: "notifications" });

    const list = document.getElementById("notification-list");
    const empty = document.getElementById("notification-empty");
    const loadMore = document.getElementById("load-more");
    const unreadOnly = document.getElementById("unread-only");
    const message = document.getElementById("page-message");

    let page = 1;

    function renderItem(n) {
        const li = document.createElement("li");
        li.className = `notification ${n.is_read ? "read" : "unread"}`;
        li.dataset.id = n.id;

        li.innerHTML = `
            <span class="dot" aria-hidden="true"></span>
            <div class="spacer">
                <strong>${Portal.esc(n.title)}</strong>
                ${n.is_read ? "" : '<span class="badge badge-pending">New</span>'}
                ${n.body ? `<p style="margin:4px 0">${Portal.esc(n.body)}</p>` : ""}
                <span class="muted">${Portal.esc(Portal.fmtDateTime(n.created_at))}</span>
            </div>
            <div class="row">
                ${n.target_url ? `<a class="small-button secondary-button" data-open href="${Portal.esc(n.target_url)}">Open</a>` : ""}
                ${n.is_read ? "" : '<button type="button" class="small-button secondary-button" data-read>Mark read</button>'}
            </div>`;

        const readButton = li.querySelector("[data-read]");

        async function markRead() {
            try {
                await Portal.api(`/api/v1/notifications/${n.id}/read`, { method: "POST" });
                li.className = "notification read";
                li.querySelector(".badge")?.remove();
                readButton?.remove();
                Portal.refreshBell();
            } catch (error) {
                Portal.showMessage(message, error.message, "error");
            }
        }

        readButton?.addEventListener("click", markRead);

        // Opening a notification also marks it read (the link navigates after).
        li.querySelector("[data-open]")?.addEventListener("click", () => {
            if (!n.is_read) {
                Portal.api(`/api/v1/notifications/${n.id}/read`, { method: "POST" }).catch(() => {});
            }
        });

        return li;
    }

    async function load(reset) {
        if (reset) {
            page = 1;
            list.replaceChildren();
        }

        try {
            const result = await Portal.api("/api/v1/notifications", {
                query: {
                    page,
                    page_size: 20,
                    unread: unreadOnly.checked ? "true" : ""
                }
            });

            result.data.forEach((n) => list.appendChild(renderItem(n)));

            empty.hidden = list.children.length > 0;
            loadMore.hidden = !result.has_more;

            Portal.showMessage(message, "");

        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    }

    loadMore.addEventListener("click", () => { page += 1; load(false); });
    unreadOnly.addEventListener("change", () => load(true));

    document.getElementById("mark-all").addEventListener("click", async () => {
        try {
            await Portal.api("/api/v1/notifications/read-all", { method: "POST" });
            Portal.refreshBell();
            load(true);
        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    });

    load(true);
});
