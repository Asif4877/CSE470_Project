"use strict";

// VIEW: recruiter vacancy dashboard. Lifecycle rules are enforced by the
// backend; this page only offers the next step and shows the backend's message
// when a step is refused.
document.addEventListener("DOMContentLoaded", async () => {

    await Portal.init({ roles: ["recruiter"], active: "jobs" });

    const rows = document.getElementById("job-rows");
    const message = document.getElementById("page-message");

    const TABS = [["all", "All"], ["draft", "Draft"], ["published", "Published"], ["closed", "Closed"], ["archived", "Archived"]];
    const NEXT = { draft: ["published", "Publish"], published: ["closed", "Close"], closed: ["archived", "Archive"] };

    let status = "all";
    let page = 1;
    let counts = {};

    function renderTabs() {
        const total = Object.values(counts).reduce((a, b) => a + b, 0);

        document.getElementById("status-tabs").innerHTML = TABS.map(([key, text]) => {
            const n = key === "all" ? total : (counts[key] ?? 0);
            return `<button type="button" role="tab" data-tab="${key}"
                class="${key === status ? "primary-button" : "secondary-button"} small-button">${text} (${n})</button>`;
        }).join("");
    }

    async function load() {
        try {
            const result = await Portal.api("/api/v1/recruiter/jobs", {
                query: {
                    status,
                    q: document.getElementById("keyword").value.trim(),
                    deadline_from: document.getElementById("deadline-from").value,
                    deadline_to: document.getElementById("deadline-to").value,
                    page,
                    page_size: 15
                }
            });

            document.getElementById("no-company").hidden = result.has_company;
            document.getElementById("dashboard").hidden = !result.has_company;
            document.getElementById("new-job").hidden = !result.has_company;

            if (!result.has_company) { return; }

            document.getElementById("company-line").textContent =
                `${result.company.name} - ${Portal.label(result.company.verification_status)}`;
            document.getElementById("verification-notice").hidden =
                result.company.verification_status === "verified";

            counts = result.status_counts;
            renderTabs();

            rows.innerHTML = result.data.map((job) => {
                const next = NEXT[job.status];
                const editable = job.status === "draft" || job.status === "published";

                return `<tr>
                    <td><strong>${Portal.esc(job.title)}</strong><br>
                        <span class="muted">${Portal.esc(Portal.label(job.employment_type))}
                        ${job.city ? " - " + Portal.esc(job.city) : ""}</span></td>
                    <td>${Portal.badge(job.status)}
                        ${job.moderation_status === "hidden" ? Portal.badge("hidden") : ""}</td>
                    <td>${Portal.esc(Portal.fmtDateTime(job.application_deadline))}</td>
                    <td><a href="/recruiter/applicants?job_id=${Portal.esc(job.id)}">${job.application_count}</a></td>
                    <td class="row">
                        ${editable ? `<a class="small-button secondary-button" href="/recruiter/jobs/${Portal.esc(job.id)}/edit">Edit</a>` : ""}
                        ${next ? `<button type="button" class="small-button ${next[0] === "published" ? "primary-button" : "secondary-button"}"
                                   data-id="${Portal.esc(job.id)}" data-to="${next[0]}" data-title="${Portal.esc(job.title)}">${next[1]}</button>` : ""}
                    </td>
                </tr>`;
            }).join("");

            document.getElementById("empty").hidden = result.data.length > 0;
            document.getElementById("page-label").textContent = `Page ${page}`;
            document.getElementById("prev").disabled = page <= 1;
            document.getElementById("next").disabled = !result.has_more;
            Portal.showMessage(message, "");

        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    }

    rows.addEventListener("click", async (event) => {
        const button = event.target.closest("button[data-to]");
        if (!button) { return; }

        const verb = button.textContent.trim().toLowerCase();

        if (!window.confirm(`${button.textContent.trim()} "${button.dataset.title}"?` +
            (verb === "close" ? "\nIt will stop accepting applications." : ""))) {
            return;
        }

        try {
            await Portal.api(`/api/v1/recruiter/jobs/${button.dataset.id}/status`, {
                method: "POST",
                body: { status: button.dataset.to }
            });

            Portal.toast("Vacancy updated.", "success");
            load();
        } catch (error) {
            Portal.toast(error.message, "error");
        }
    });

    document.getElementById("status-tabs").addEventListener("click", (event) => {
        const tab = event.target.closest("button[data-tab]");
        if (tab) { status = tab.dataset.tab; page = 1; load(); }
    });

    document.getElementById("apply-filters").addEventListener("click", () => { page = 1; load(); });
    document.getElementById("clear-filters").addEventListener("click", () => {
        ["keyword", "deadline-from", "deadline-to"].forEach((id) => { document.getElementById(id).value = ""; });
        status = "all"; page = 1; load();
    });
    document.getElementById("prev").addEventListener("click", () => { page -= 1; load(); });
    document.getElementById("next").addEventListener("click", () => { page += 1; load(); });

    load();
});
