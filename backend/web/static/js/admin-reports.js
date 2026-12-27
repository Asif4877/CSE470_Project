"use strict";

// VIEW: administrator job-moderation page. The backend validates every
// decision; this page collects the administrator's reason and shows results.
document.addEventListener("DOMContentLoaded", async () => {

    await Portal.init({ roles: ["admin"], active: "reports" });

    const message = document.getElementById("page-message");
    const modal = document.getElementById("modal");
    const body = document.getElementById("modal-body");
    const reportRows = document.getElementById("report-rows");
    const hiddenRows = document.getElementById("hidden-rows");

    let page = 1;
    let reports = [];

    function closeModal() { modal.hidden = true; }

    async function loadReports() {
        try {
            const result = await Portal.api("/api/v1/admin/reports", {
                query: { status: document.getElementById("status-filter").value, page, page_size: 15 }
            });

            reports = result.data;

            reportRows.innerHTML = reports.map((r, i) => `<tr>
                <td><strong>${Portal.esc(r.job_title)}</strong><br>
                    <span class="muted">${Portal.esc(r.company_name)}</span>
                    ${r.job_moderation_status === "hidden" ? Portal.badge("hidden") : ""}</td>
                <td>${Portal.esc(r.reason)}</td>
                <td>${Portal.esc(r.reporter_name || "-")}</td>
                <td>${Portal.esc(Portal.fmtDateTime(r.created_at))}</td>
                <td>${Portal.badge(r.status)}</td>
                <td><button type="button" class="small-button secondary-button" data-report="${i}">Review</button></td>
            </tr>`).join("");

            document.getElementById("empty").hidden = reports.length > 0;
            document.getElementById("page-label").textContent = `Page ${page}`;
            document.getElementById("prev").disabled = page <= 1;
            document.getElementById("next").disabled = !result.has_more;
            Portal.showMessage(message, "");
        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    }

    async function loadHidden() {
        try {
            const result = await Portal.api("/api/v1/admin/jobs/hidden");

            hiddenRows.innerHTML = result.data.map((j) => `<tr>
                <td><strong>${Portal.esc(j.title)}</strong><br>${Portal.badge(j.job_status)}</td>
                <td>${Portal.esc(j.company_name)}</td>
                <td>${j.hidden_at ? Portal.esc(Portal.fmtDateTime(j.hidden_at)) : "-"}</td>
                <td>${Portal.esc(j.reason || "-")}</td>
                <td class="row">
                    <button type="button" class="small-button primary-button" data-restore="${Portal.esc(j.job_id)}"
                        data-title="${Portal.esc(j.title)}">Restore</button>
                    <button type="button" class="small-button secondary-button" data-history="${Portal.esc(j.job_id)}"
                        data-title="${Portal.esc(j.title)}">History</button>
                </td>
            </tr>`).join("");

            document.getElementById("hidden-empty").hidden = result.data.length > 0;
            Portal.showMessage(message, "");
        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    }

    async function showHistory(jobId, title) {
        try {
            const result = await Portal.api(`/api/v1/admin/jobs/${jobId}/moderation-history`);

            document.getElementById("modal-title").textContent = `Decisions: ${title}`;
            body.innerHTML = result.data.length
                ? `<ul class="timeline">${result.data.map((a) => `<li>
                      <strong>${Portal.esc(Portal.label(a.action))}</strong>
                      <span class="muted">${Portal.esc(Portal.fmtDateTime(a.created_at))} by
                      ${Portal.esc(a.admin_name || a.admin_email || "admin")}</span>
                      ${a.reason ? `<br>${Portal.esc(a.reason)}` : ""}</li>`).join("")}</ul>`
                : '<p class="muted">No decisions recorded.</p>';
            modal.hidden = false;
        } catch (error) {
            Portal.toast(error.message, "error");
        }
    }

    function openReport(report) {
        const pending = report.status === "pending";

        document.getElementById("modal-title").textContent = report.job_title;

        body.innerHTML = `
            <p>${Portal.badge(report.status)} ${report.job_moderation_status === "hidden" ? Portal.badge("hidden") : ""}
               <span class="muted">${Portal.esc(report.company_name)} (${Portal.esc(Portal.label(report.company_verification_status))})</span></p>
            <p><strong>Reason:</strong> ${Portal.esc(report.reason)}</p>
            ${report.details ? `<p>${Portal.esc(report.details)}</p>` : ""}
            <p class="muted">Reported by ${Portal.esc(report.reporter_name || "a candidate")} on
               ${Portal.esc(Portal.fmtDateTime(report.created_at))}.
               ${report.pending_reports_for_job > 1 ? `${report.pending_reports_for_job} pending reports on this vacancy.` : ""}</p>
            ${report.resolution_note ? `<p class="muted">Decision note: ${Portal.esc(report.resolution_note)}</p>` : ""}
            ${pending ? `
                <div class="form-field">
                    <label for="decision-note">Reason / note (required to hide the vacancy)</label>
                    <textarea id="decision-note" rows="3" maxlength="1000"></textarea>
                </div>
                <div class="row">
                    <button type="button" class="secondary-button" id="dismiss-btn">Dismiss report</button>
                    <button type="button" class="danger-button" id="hide-btn">Hide vacancy</button>
                </div>` : ""}
            <p><button type="button" class="small-button secondary-button" id="history-btn">View all decisions</button></p>`;

        document.getElementById("history-btn").addEventListener("click", () => showHistory(report.job_id, report.job_title));

        if (pending) {
            const note = () => document.getElementById("decision-note").value.trim();

            document.getElementById("dismiss-btn").addEventListener("click", () =>
                decide(`/api/v1/admin/reports/${report.id}/dismiss`, { note: note() }, "Report dismissed."));

            document.getElementById("hide-btn").addEventListener("click", () => {
                if (!note()) { Portal.toast("Enter the reason for hiding this vacancy.", "error"); return; }
                decide(`/api/v1/admin/reports/${report.id}/hide-job`, { reason: note() }, "Vacancy hidden.");
            });
        }

        modal.hidden = false;
    }

    async function decide(url, payload, success) {
        try {
            await Portal.api(url, { method: "POST", body: payload });
            closeModal();
            Portal.toast(success, "success");
            loadReports();
        } catch (error) {
            Portal.toast(error.message, "error");
        }
    }

    reportRows.addEventListener("click", (event) => {
        const button = event.target.closest("button[data-report]");
        if (button) { openReport(reports[Number(button.dataset.report)]); }
    });

    hiddenRows.addEventListener("click", async (event) => {
        const restore = event.target.closest("button[data-restore]");
        const history = event.target.closest("button[data-history]");

        if (history) { showHistory(history.dataset.history, history.dataset.title); return; }
        if (!restore) { return; }

        const reason = window.prompt(`Restore "${restore.dataset.title}"? Optional note for the company:`, "");
        if (reason === null) { return; }

        try {
            await Portal.api(`/api/v1/admin/jobs/${restore.dataset.restore}/restore`, {
                method: "POST", body: { reason }
            });
            Portal.toast("Vacancy restored.", "success");
            loadHidden();
        } catch (error) {
            Portal.toast(error.message, "error");
        }
    });

    document.getElementById("tabs").addEventListener("click", (event) => {
        const tab = event.target.closest("button[data-tab]");
        if (!tab) { return; }

        const showReports = tab.dataset.tab === "reports";
        document.getElementById("reports-panel").hidden = !showReports;
        document.getElementById("hidden-panel").hidden = showReports;

        document.querySelectorAll("#tabs button").forEach((b) => {
            b.className = `${b === tab ? "primary-button" : "secondary-button"} small-button`;
        });

        if (showReports) { loadReports(); } else { loadHidden(); }
    });

    document.getElementById("status-filter").addEventListener("change", () => { page = 1; loadReports(); });
    document.getElementById("prev").addEventListener("click", () => { page -= 1; loadReports(); });
    document.getElementById("next").addEventListener("click", () => { page += 1; loadReports(); });
    document.getElementById("modal-close").addEventListener("click", closeModal);
    modal.addEventListener("click", (event) => { if (event.target === modal) { closeModal(); } });

    loadReports();
});
