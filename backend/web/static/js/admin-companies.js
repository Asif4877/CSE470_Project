"use strict";

// VIEW: admin company-verification queue. The backend decides what is allowed.
document.addEventListener("DOMContentLoaded", async () => {

    await Portal.init({ roles: ["admin"], active: "companies" });

    const rows = document.getElementById("company-rows");
    const message = document.getElementById("page-message");
    const modal = document.getElementById("detail-modal");

    let page = 1;
    let hasMore = false;
    let current = null;

    async function load() {
        try {
            const result = await Portal.api("/api/v1/admin/companies", {
                query: {
                    status: document.getElementById("status-filter").value,
                    q: document.getElementById("keyword").value.trim(),
                    page,
                    page_size: 15
                }
            });

            hasMore = result.has_more;

            rows.innerHTML = result.data.map((c) => `
                <tr>
                    <td><strong>${Portal.esc(c.name)}</strong><br><span class="muted">${Portal.esc(c.industry)}</span></td>
                    <td>${Portal.esc(c.owner_name)}<br><span class="muted">${Portal.esc(c.owner_email)}</span></td>
                    <td>${Portal.esc([c.city, c.country].filter(Boolean).join(", ") || "-")}</td>
                    <td>${Portal.badge(c.verification_status)}</td>
                    <td>${c.latest_request ? Portal.esc(Portal.fmtDateTime(c.latest_request.submitted_at)) : "-"}</td>
                    <td class="right"><button type="button" class="small-button secondary-button" data-id="${Portal.esc(c.id)}">Review</button></td>
                </tr>`).join("");

            document.getElementById("empty").hidden = result.data.length > 0;
            document.getElementById("page-label").textContent = `Page ${page}`;
            document.getElementById("prev").disabled = page <= 1;
            document.getElementById("next").disabled = !hasMore;
            Portal.showMessage(message, "");

        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    }

    async function openDetail(id) {
        try {
            const result = await Portal.api(`/api/v1/admin/companies/${id}`);
            current = result.data;

            document.getElementById("detail-title").textContent = current.name;

            const history = current.requests.length
                ? current.requests.map((r) => `
                    <li>${Portal.badge(r.status)} submitted ${Portal.esc(Portal.fmtDateTime(r.submitted_at))}
                        ${r.reviewed_at ? `- reviewed ${Portal.esc(Portal.fmtDateTime(r.reviewed_at))} by ${Portal.esc(r.reviewer_name || "admin")}` : ""}
                        ${r.submission_note ? `<br><span class="muted">Note: ${Portal.esc(r.submission_note)}</span>` : ""}
                        ${r.rejection_reason ? `<br><span class="muted">Reason: ${Portal.esc(r.rejection_reason)}</span>` : ""}
                    </li>`).join("")
                : '<li class="muted">No verification requests yet.</li>';

            document.getElementById("detail-body").innerHTML = `
                <p>${Portal.badge(current.verification_status)}</p>
                <p><strong>Industry:</strong> ${Portal.esc(current.industry || "-")}<br>
                   <strong>Website:</strong> ${current.website ? `<a href="${Portal.esc(current.website)}" target="_blank" rel="noopener noreferrer">${Portal.esc(current.website)}</a>` : "-"}<br>
                   <strong>Location:</strong> ${Portal.esc([current.city, current.country].filter(Boolean).join(", ") || "-")}<br>
                   <strong>Owner:</strong> ${Portal.esc(current.owner_name)} (${Portal.esc(current.owner_email)})<br>
                   <strong>Members:</strong> ${current.member_count}</p>
                <p>${Portal.esc(current.description || "No description.")}</p>
                <h3>Decision history</h3>
                <ul class="list">${history}</ul>`;

            const pending = current.verification_status === "pending";
            document.getElementById("decision-area").hidden = !pending;
            document.getElementById("decision-reason").value = "";
            modal.hidden = false;

        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    }

    async function decide(decision) {
        const reason = document.getElementById("decision-reason").value.trim();

        if (decision === "reject" && !reason) {
            Portal.toast("Enter a reason for the rejection.", "error");
            return;
        }

        try {
            await Portal.api(`/api/v1/admin/companies/${current.id}/verification`, {
                method: "POST",
                body: { decision, reason }
            });

            modal.hidden = true;
            Portal.toast(decision === "approve" ? "Company approved." : "Company rejected.", "success");
            load();
        } catch (error) {
            Portal.toast(error.message, "error");
        }
    }

    rows.addEventListener("click", (event) => {
        const button = event.target.closest("button[data-id]");
        if (button) { openDetail(button.dataset.id); }
    });

    document.getElementById("approve-button").addEventListener("click", () => decide("approve"));
    document.getElementById("reject-button").addEventListener("click", () => decide("reject"));
    document.getElementById("close-modal").addEventListener("click", () => { modal.hidden = true; });
    document.getElementById("search-button").addEventListener("click", () => { page = 1; load(); });
    document.getElementById("status-filter").addEventListener("change", () => { page = 1; load(); });
    document.getElementById("prev").addEventListener("click", () => { page -= 1; load(); });
    document.getElementById("next").addEventListener("click", () => { page += 1; load(); });

    load();
});
