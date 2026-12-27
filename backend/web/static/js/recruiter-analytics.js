"use strict";

// VIEW: recruitment analytics. All numbers are calculated by the backend from
// real application rows; this page only draws them (CSS bars and inline SVG).
document.addEventListener("DOMContentLoaded", async () => {

    await Portal.init({ roles: ["recruiter"], active: "analytics" });

    const message = document.getElementById("page-message");
    const select = document.getElementById("job-filter");

    const STAGES = [["submitted", "Submitted"], ["under_review", "Under Review"],
        ["shortlisted", "Shortlisted"], ["rejected", "Rejected"]];

    function stat(value, caption) {
        return `<div class="stat"><div class="value">${Portal.esc(value)}</div><div class="caption">${Portal.esc(caption)}</div></div>`;
    }

    function renderStageBars(byStage, total) {
        document.getElementById("stage-bars").innerHTML = STAGES.map(([key, text]) => {
            const n = byStage[key] || 0;
            const pct = total ? Math.round((n / total) * 100) : 0;

            return `<div style="margin-bottom:10px">
                <div class="row"><span>${text}</span><span class="spacer"></span><strong>${n}</strong></div>
                <div style="background:var(--candidate-border);border-radius:6px;height:10px">
                    <div style="width:${pct}%;background:var(--candidate-primary);height:10px;border-radius:6px"></div>
                </div></div>`;
        }).join("");
    }

    function renderDaily(days) {
        const max = Math.max(1, ...days.map((d) => d.count));
        const width = 600, height = 160, gap = 3;
        const barWidth = (width - gap * (days.length - 1)) / days.length;

        const bars = days.map((d, i) => {
            const h = Math.round((d.count / max) * (height - 4));
            return `<rect x="${(i * (barWidth + gap)).toFixed(1)}" y="${height - h}" width="${barWidth.toFixed(1)}"
                height="${h}" rx="2" fill="var(--candidate-primary)"><title>${Portal.esc(d.date)}: ${d.count}</title></rect>`;
        }).join("");

        document.getElementById("daily-chart").innerHTML =
            `<svg viewBox="0 0 ${width} ${height}" width="100%" role="img"
                aria-label="Applications received per day over the last 30 days">${bars}</svg>
             <div class="row muted"><span>${Portal.esc(days[0].date)}</span><span class="spacer"></span>
                <span>${Portal.esc(days[days.length - 1].date)}</span><span>&nbsp;(peak ${max})</span></div>`;
    }

    async function loadJobs() {
        const result = await Portal.api("/api/v1/recruiter/jobs", { query: { status: "all", page_size: 50 } });

        (result.data || []).forEach((job) => {
            const option = document.createElement("option");
            option.value = job.id;
            option.textContent = job.title;
            select.appendChild(option);
        });
    }

    async function load() {
        try {
            const { data } = await Portal.api("/api/v1/recruiter/analytics", { query: { job_id: select.value } });

            const open = (data.vacancies_by_status.published || 0);
            const rate = data.shortlist_rate === null ? "n/a" : `${Math.round(data.shortlist_rate * 100)}%`;

            document.getElementById("totals").innerHTML =
                stat(data.total_vacancies, "Vacancies") +
                stat(open, "Published now") +
                stat(data.total_applications, "Applications") +
                stat(rate, "Shortlist rate");

            renderStageBars(data.applications_by_stage, data.total_applications);
            renderDaily(data.applications_per_day);

            document.getElementById("job-rows").innerHTML = data.per_job.map((j) => `<tr>
                <td><a href="/recruiter/applicants?job_id=${Portal.esc(j.job_id)}">${Portal.esc(j.title)}</a></td>
                <td>${Portal.badge(j.status)}</td>
                <td><strong>${j.total}</strong></td><td>${j.submitted}</td>
                <td>${j.under_review}</td><td>${j.shortlisted}</td><td>${j.rejected}</td></tr>`).join("");

            document.getElementById("empty").hidden = data.per_job.length > 0;
            Portal.showMessage(message, "");
        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    }

    select.addEventListener("change", load);

    try { await loadJobs(); } catch (error) { Portal.showMessage(message, error.message, "error"); }
    load();
});
