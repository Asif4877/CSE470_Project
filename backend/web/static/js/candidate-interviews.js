"use strict";

// VIEW: candidate interviews. Offers and booking rules come from the backend.
document.addEventListener("DOMContentLoaded", async () => {

    await Portal.init({ roles: ["candidate"], active: "interviews" });

    const message = document.getElementById("page-message");

    async function load() {
        try {
            const { data } = await Portal.api("/api/v1/candidate/interviews");

            document.getElementById("offers").innerHTML = data.offers.map((o) => `
                <div style="margin-bottom:16px">
                    <h3>${Portal.esc(o.job_title)} <span class="muted">- ${Portal.esc(o.company_name)}</span></h3>
                    <ul class="list">${o.slots.map((s) => `<li class="row">
                        <span>${Portal.esc(Portal.fmtDateTime(s.starts_at))} - ${Portal.esc(new Date(s.ends_at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }))}
                            (${Portal.esc(Portal.label(s.mode))})${s.instructions ? `<br><span class="muted">${Portal.esc(s.instructions)}</span>` : ""}</span>
                        <span class="spacer"></span>
                        <button type="button" class="primary-button small-button"
                            data-book="${Portal.esc(s.id)}" data-app="${Portal.esc(o.application_id)}">Choose this time</button>
                    </li>`).join("")}</ul></div>`).join("");

            document.getElementById("offers-empty").hidden = data.offers.length > 0;

            document.getElementById("interview-rows").innerHTML = data.interviews.map((i) => {
                const upcoming = i.status === "scheduled" && new Date(i.starts_at) > new Date();

                return `<tr>
                    <td><strong>${Portal.esc(i.job_title)}</strong><br><span class="muted">${Portal.esc(i.company_name)}</span></td>
                    <td>${Portal.esc(Portal.fmtDateTime(i.starts_at))}</td>
                    <td>${Portal.esc(Portal.label(i.mode))}${i.instructions ? `<br><span class="muted">${Portal.esc(i.instructions)}</span>` : ""}</td>
                    <td>${Portal.badge(i.status)}</td>
                    <td class="row">
                        ${i.can_join ? `<a class="primary-button small-button" href="/interviews/${Portal.esc(i.id)}/room">Join video</a>` : ""}
                        ${upcoming ? `<button type="button" class="danger-button small-button" data-cancel="${Portal.esc(i.id)}">Cancel</button>` : ""}
                    </td></tr>`;
            }).join("");

            document.getElementById("interviews-empty").hidden = data.interviews.length > 0;
            Portal.showMessage(message, "");
        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    }

    document.addEventListener("click", async (event) => {
        const book = event.target.closest("button[data-book]");
        const cancel = event.target.closest("button[data-cancel]");

        try {
            if (book) {
                await Portal.api("/api/v1/candidate/interviews/book", {
                    method: "POST", body: { application_id: book.dataset.app, slot_id: book.dataset.book }
                });
                Portal.toast("Interview booked.", "success");
                load();
            } else if (cancel && window.confirm("Cancel this interview? The time slot cannot be reused.")) {
                await Portal.api(`/api/v1/candidate/interviews/${cancel.dataset.cancel}/cancel`, { method: "POST" });
                Portal.toast("Interview cancelled.", "success");
                load();
            }
        } catch (error) {
            Portal.toast(error.message, "error");
            load();
        }
    });

    load();
});
