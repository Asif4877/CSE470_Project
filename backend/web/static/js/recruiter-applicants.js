"use strict";

// VIEW: recruiter applicant management. The list, filters, status rules and
// history all come from the backend; this page only shows them and sends the
// recruiter's choices back.
document.addEventListener("DOMContentLoaded", async () => {

    await Portal.init({ roles: ["recruiter"], active: "applicants" });

    const STAGES = [["submitted", "Submitted"], ["under_review", "Under Review"],
        ["shortlisted", "Shortlisted"], ["rejected", "Rejected"]];

    const rows = document.getElementById("rows");
    const message = document.getElementById("page-message");
    const modal = document.getElementById("detail-modal");
    const selected = new Set();

    let status = "";
    let page = 1;
    let counts = {};
    let openId = null;

    const initialJob = new URLSearchParams(window.location.search).get("job_id") || "";

    function filters() {
        return {
            job_id: document.getElementById("job-filter").value,
            status,
            q: document.getElementById("keyword").value.trim(),
            submitted_from: document.getElementById("from").value,
            submitted_to: document.getElementById("to").value,
            sort: document.getElementById("sort").value
        };
    }

    function renderTabs() {
        const total = STAGES.reduce((sum, [key]) => sum + (counts[key] || 0), 0);
        const tabs = [["", "All", total], ...STAGES.map(([key, text]) => [key, text, counts[key] || 0])];

        document.getElementById("status-tabs").innerHTML = tabs.map(([key, text, n]) =>
            `<button type="button" role="tab" data-tab="${key}"
                class="${key === status ? "primary-button" : "secondary-button"} small-button">${text} (${n})</button>`
        ).join("");
    }

    function updateBulkBar() {
        document.getElementById("selected-count").textContent = `${selected.size} selected`;
        document.getElementById("bulk-apply").disabled = selected.size === 0;
    }

    async function loadJobs() {
        try {
            const result = await Portal.api("/api/v1/recruiter/jobs", { query: { status: "all", page_size: 50 } });
            const select = document.getElementById("job-filter");

            (result.data || []).forEach((job) => {
                const option = document.createElement("option");
                option.value = job.id;
                option.textContent = job.title;
                select.appendChild(option);
            });

            if (initialJob) { select.value = initialJob; }
        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    }

    async function load() {
        try {
            const result = await Portal.api("/api/v1/recruiter/applications", {
                query: { ...filters(), page, page_size: 15 }
            });

            counts = result.status_counts || {};
            renderTabs();

            rows.innerHTML = result.data.map((app) => `<tr>
                <td><input type="checkbox" data-select="${Portal.esc(app.id)}" ${selected.has(app.id) ? "checked" : ""}
                    aria-label="Select ${Portal.esc(app.candidate_name)}"></td>
                <td><strong>${Portal.esc(app.candidate_name)}</strong><br>
                    <span class="muted">${Portal.esc(app.candidate_email)}${app.university ? " - " + Portal.esc(app.university) : ""}</span></td>
                <td>${Portal.esc(app.job_title)}</td>
                <td>${Portal.esc(Portal.fmtDateTime(app.submitted_at))}</td>
                <td>${Portal.badge(app.status)}</td>
                <td><button type="button" class="small-button secondary-button" data-open="${Portal.esc(app.id)}">Review</button></td>
            </tr>`).join("");

            document.getElementById("empty").hidden = result.data.length > 0;
            document.getElementById("page-label").textContent = `Page ${page}`;
            document.getElementById("prev").disabled = page <= 1;
            document.getElementById("next").disabled = !result.has_more;
            document.getElementById("select-all").checked = false;
            Portal.showMessage(message, "");
            updateBulkBar();

        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    }

    // ---------------------------------------------------------------
    // detail dialog
    // ---------------------------------------------------------------

    function list(items, render, empty) {
        return items && items.length
            ? `<ul class="list">${items.map((item) => `<li>${render(item)}</li>`).join("")}</ul>`
            : `<p class="muted">${empty}</p>`;
    }

    function renderDetail(d) {
        const c = d.candidate;
        const links = (c.portfolio_links || []).map((l) =>
            `<a href="${Portal.esc(l.url)}" target="_blank" rel="noopener noreferrer">${Portal.esc(l.label || l.url)}</a>`
        ).join(" &middot; ");

        document.getElementById("detail-title").textContent = `${c.name} - ${d.job_title}`;

        document.getElementById("detail-body").innerHTML = `
            <p>${Portal.badge(d.status)} <span class="muted">Applied ${Portal.esc(Portal.fmtDateTime(d.submitted_at))}</span></p>

            <p><strong>${Portal.esc(c.headline || "")}</strong><br>
               ${Portal.esc(c.email)}${c.phone ? " &middot; " + Portal.esc(c.phone) : ""}<br>
               ${Portal.esc([c.city, c.country].filter(Boolean).join(", "))}</p>
            ${c.summary ? `<p>${Portal.esc(c.summary)}</p>` : ""}

            <div class="row" style="margin:10px 0">
                ${d.resume
                    ? `<button type="button" class="primary-button small-button" id="open-resume">
                          View résumé (${Portal.esc(d.resume.filename)})</button>`
                    : `<span class="muted">No résumé was attached.</span>`}
            </div>

            <h3>Screening answers</h3>
            ${list(d.answers, (a) => `<strong>${Portal.esc(a.question_text)}</strong><br>${Portal.esc(a.answer_text || a.answer_json || "-")}`,
                "This vacancy had no screening questions.")}

            <h3>Education</h3>
            ${list(c.education, (e) => `<strong>${Portal.esc(e.institution)}</strong> - ${Portal.esc(e.degree)} ${Portal.esc(e.field_of_study)}
                ${e.graduation_year ? "(" + Portal.esc(e.graduation_year) + ")" : ""}`, "Not provided.")}

            <h3>Experience</h3>
            ${list(c.experience, (x) => `<strong>${Portal.esc(x.job_title)}</strong> at ${Portal.esc(x.organization_name)}
                <br><span class="muted">${Portal.esc(x.description || "")}</span>`, "Not provided.")}

            <h3>Skills</h3>
            <p>${(c.skills || []).map((s) => Portal.esc(s.name)).join(", ") || '<span class="muted">Not provided.</span>'}</p>
            ${links ? `<h3>Portfolio</h3><p>${links}</p>` : ""}

            <h3>Move to a stage</h3>
            <div class="form-field">
                <label for="detail-note">Note (optional, shown to the candidate)</label>
                <textarea id="detail-note" rows="2" maxlength="1000"></textarea>
            </div>
            <div class="row" id="stage-buttons">
                ${STAGES.map(([key, text]) => `<button type="button" data-stage="${key}"
                    class="${key === d.status ? "primary-button" : "secondary-button"} small-button"
                    ${key === d.status ? "disabled" : ""}>${text}</button>`).join("")}
            </div>

            <h3>Status history</h3>
            <ul class="timeline">
                ${(d.history || []).map((h) => `<li>${h.previous_status ? Portal.esc(Portal.label(h.previous_status)) + " &rarr; " : ""}
                    <strong>${Portal.esc(Portal.label(h.new_status))}</strong>
                    <span class="muted">${Portal.esc(Portal.fmtDateTime(h.changed_at))}</span>
                    ${h.note ? `<br>${Portal.esc(h.note)}` : ""}</li>`).join("")}
            </ul>`;
    }

    async function openDetail(id) {
        try {
            const result = await Portal.api(`/api/v1/recruiter/applications/${id}`);
            openId = id;
            renderDetail(result.data);
            modal.hidden = false;
        } catch (error) {
            Portal.toast(error.message, "error");
        }
    }

    function closeDetail() { modal.hidden = true; openId = null; }

    document.getElementById("detail-body").addEventListener("click", async (event) => {
        if (event.target.id === "open-resume") {
            try {
                const result = await Portal.api(`/api/v1/recruiter/applications/${openId}/resume`);
                window.open(result.data.url, "_blank", "noopener,noreferrer");
            } catch (error) {
                Portal.toast(error.message, "error");
            }
            return;
        }

        const button = event.target.closest("button[data-stage]");
        if (!button) { return; }

        try {
            const result = await Portal.api(`/api/v1/recruiter/applications/${openId}/status`, {
                method: "POST",
                body: { status: button.dataset.stage, note: document.getElementById("detail-note").value }
            });

            renderDetail(result.data);
            Portal.toast("Status updated and the candidate was notified.", "success");
            load();
        } catch (error) {
            Portal.toast(error.message, "error");
        }
    });

    document.getElementById("detail-close").addEventListener("click", closeDetail);
    modal.addEventListener("click", (event) => { if (event.target === modal) { closeDetail(); } });
    document.addEventListener("keydown", (event) => { if (event.key === "Escape" && !modal.hidden) { closeDetail(); } });

    // ---------------------------------------------------------------
    // list interactions
    // ---------------------------------------------------------------

    rows.addEventListener("click", (event) => {
        const open = event.target.closest("button[data-open]");
        if (open) { openDetail(open.dataset.open); }
    });

    rows.addEventListener("change", (event) => {
        const box = event.target.closest("input[data-select]");
        if (!box) { return; }
        if (box.checked) { selected.add(box.dataset.select); } else { selected.delete(box.dataset.select); }
        updateBulkBar();
    });

    document.getElementById("select-all").addEventListener("change", (event) => {
        rows.querySelectorAll("input[data-select]").forEach((box) => {
            box.checked = event.target.checked;
            if (box.checked) { selected.add(box.dataset.select); } else { selected.delete(box.dataset.select); }
        });
        updateBulkBar();
    });

    document.getElementById("bulk-apply").addEventListener("click", async () => {
        const target = document.getElementById("bulk-status").value;

        if (!window.confirm(`Move ${selected.size} application(s) to "${Portal.label(target)}"?`)) { return; }

        try {
            const result = await Portal.api("/api/v1/recruiter/applications/bulk-status", {
                method: "POST",
                body: {
                    application_ids: Array.from(selected),
                    status: target,
                    note: document.getElementById("bulk-note").value
                }
            });

            const skipped = result.data.skipped.length;
            Portal.toast(`${result.data.updated} moved${skipped ? `, ${skipped} unchanged` : ""}.`, "success");
            selected.clear();
            document.getElementById("bulk-note").value = "";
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
        ["keyword", "from", "to"].forEach((id) => { document.getElementById(id).value = ""; });
        document.getElementById("job-filter").value = "";
        document.getElementById("sort").value = "newest";
        status = ""; page = 1; load();
    });
    document.getElementById("prev").addEventListener("click", () => { page -= 1; load(); });
    document.getElementById("next").addEventListener("click", () => { page += 1; load(); });

    await loadJobs();
    load();
});
