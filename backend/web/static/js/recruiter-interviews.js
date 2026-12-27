"use strict";

// VIEW: recruiter interviews. Slot rules (future, 10-240 minutes, no overlap,
// shortlisted-only booking) are enforced by the backend; this page collects
// input and shows the backend's messages.
document.addEventListener("DOMContentLoaded", async () => {

    await Portal.init({ roles: ["recruiter"], active: "interviews" });

    const message = document.getElementById("page-message");
    const jobSelect = document.getElementById("job-select");
    const slotInputs = document.getElementById("slot-inputs");
    let notesFor = null;

    function addSlotRow() {
        const row = document.createElement("div");
        row.className = "row slot-input";
        row.style.marginBottom = "8px";
        row.innerHTML = `
            <input type="datetime-local" class="slot-start" aria-label="Start">
            <select class="slot-length" aria-label="Length">
                <option value="20">20 min</option><option value="30" selected>30 min</option>
                <option value="45">45 min</option><option value="60">60 min</option>
                <option value="90">90 min</option>
            </select>
            <button type="button" class="small-button secondary-button slot-remove">Remove</button>`;
        slotInputs.appendChild(row);
    }

    function collectSlots() {
        const slots = [];

        slotInputs.querySelectorAll(".slot-input").forEach((row) => {
            const value = row.querySelector(".slot-start").value;
            if (!value) { return; }

            const start = new Date(value);
            const end = new Date(start.getTime() + Number(row.querySelector(".slot-length").value) * 60000);
            slots.push({ starts_at: start.toISOString(), ends_at: end.toISOString() });
        });

        return slots;
    }

    async function loadJobs() {
        const result = await Portal.api("/api/v1/recruiter/jobs", { query: { status: "all", page_size: 50 } });
        const jobs = (result.data || []).filter((j) => j.status === "published" || j.status === "closed");

        jobSelect.innerHTML = jobs.length
            ? jobs.map((j) => `<option value="${Portal.esc(j.id)}">${Portal.esc(j.title)} (${Portal.esc(Portal.label(j.status))})</option>`).join("")
            : '<option value="">No published vacancies</option>';
    }

    async function loadSlots() {
        const rows = document.getElementById("slot-rows");

        if (!jobSelect.value) { rows.innerHTML = ""; return; }

        try {
            const result = await Portal.api(`/api/v1/recruiter/jobs/${jobSelect.value}/interview-slots`);

            rows.innerHTML = result.data.map((s) => `<tr>
                <td>${Portal.esc(Portal.fmtDateTime(s.starts_at))} - ${Portal.esc(new Date(s.ends_at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }))}</td>
                <td>${Portal.esc(Portal.label(s.mode))}</td>
                <td>${Portal.badge(s.state === "open" ? "pending" : s.state === "booked" ? "scheduled" : "cancelled")} ${Portal.esc(Portal.label(s.state))}</td>
                <td>${Portal.esc(s.candidate_name || "-")}</td>
                <td>${s.state === "open" ? `<button type="button" class="small-button secondary-button" data-delete="${Portal.esc(s.id)}">Remove</button>` : ""}</td>
            </tr>`).join("");

            document.getElementById("slots-empty").hidden = result.data.length > 0;
        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    }

    async function loadInterviews() {
        try {
            const result = await Portal.api("/api/v1/recruiter/interviews", {
                query: { status: document.getElementById("status-filter").value }
            });

            document.getElementById("interview-rows").innerHTML = result.data.map((i) => {
                const started = new Date(i.starts_at) <= new Date();
                const live = i.status === "scheduled";

                return `<tr>
                    <td><strong>${Portal.esc(i.candidate_name)}</strong><br><span class="muted">${Portal.esc(i.candidate_email)}</span></td>
                    <td>${Portal.esc(i.job_title)}</td>
                    <td>${Portal.esc(Portal.fmtDateTime(i.starts_at))}<br><span class="muted">${Portal.esc(Portal.label(i.mode))}</span></td>
                    <td>${Portal.badge(i.status)}${i.notes ? '<br><span class="muted">Notes saved</span>' : ""}</td>
                    <td class="row">
                        ${i.can_join ? `<a class="small-button primary-button" href="/interviews/${Portal.esc(i.id)}/room">Join video</a>` : ""}
                        ${started && i.status !== "cancelled" ? `<button type="button" class="small-button secondary-button"
                            data-notes="${Portal.esc(i.id)}" data-text="${Portal.esc(i.notes)}" data-outcome="${Portal.esc(i.outcome)}">Notes</button>` : ""}
                        ${live && !started ? `<button type="button" class="small-button danger-button" data-cancel="${Portal.esc(i.id)}">Cancel</button>` : ""}
                    </td></tr>`;
            }).join("");

            document.getElementById("interviews-empty").hidden = result.data.length > 0;
        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    }

    document.getElementById("add-slot").addEventListener("click", addSlotRow);

    slotInputs.addEventListener("click", (event) => {
        if (event.target.classList.contains("slot-remove")) { event.target.closest(".slot-input").remove(); }
    });

    document.getElementById("offer-slots").addEventListener("click", async () => {
        const slots = collectSlots();

        if (!jobSelect.value) { Portal.toast("Choose a vacancy first.", "error"); return; }
        if (!slots.length) { Portal.toast("Enter at least one start time.", "error"); return; }

        try {
            await Portal.api(`/api/v1/recruiter/jobs/${jobSelect.value}/interview-slots`, {
                method: "POST",
                body: {
                    slots,
                    mode: document.getElementById("mode").value,
                    instructions: document.getElementById("instructions").value
                }
            });

            Portal.toast("Slots offered. Shortlisted candidates were notified.", "success");
            slotInputs.innerHTML = "";
            addSlotRow();
            loadSlots();
        } catch (error) {
            Portal.toast(error.message, "error");
        }
    });

    document.getElementById("slot-rows").addEventListener("click", async (event) => {
        const button = event.target.closest("button[data-delete]");
        if (!button) { return; }

        try {
            await Portal.api(`/api/v1/recruiter/interview-slots/${button.dataset.delete}`, { method: "DELETE" });
            loadSlots();
        } catch (error) {
            Portal.toast(error.message, "error");
        }
    });

    document.getElementById("interview-rows").addEventListener("click", async (event) => {
        const notes = event.target.closest("button[data-notes]");
        const cancel = event.target.closest("button[data-cancel]");

        if (notes) {
            notesFor = notes.dataset.notes;
            document.getElementById("notes-text").value = notes.dataset.text;
            document.getElementById("notes-outcome").value = notes.dataset.outcome;
            document.getElementById("notes-result").value = "";
            document.getElementById("notes-modal").hidden = false;
        }

        if (cancel && window.confirm("Cancel this interview? The candidate will be notified.")) {
            try {
                await Portal.api(`/api/v1/recruiter/interviews/${cancel.dataset.cancel}/cancel`, { method: "POST" });
                Portal.toast("Interview cancelled.", "success");
                loadInterviews();
                loadSlots();
            } catch (error) {
                Portal.toast(error.message, "error");
            }
        }
    });

    document.getElementById("notes-close").addEventListener("click", () => { document.getElementById("notes-modal").hidden = true; });

    document.getElementById("notes-save").addEventListener("click", async () => {
        try {
            await Portal.api(`/api/v1/recruiter/interviews/${notesFor}/notes`, {
                method: "PUT",
                body: {
                    notes: document.getElementById("notes-text").value,
                    outcome: document.getElementById("notes-outcome").value,
                    result: document.getElementById("notes-result").value
                }
            });

            document.getElementById("notes-modal").hidden = true;
            Portal.toast("Notes saved.", "success");
            loadInterviews();
        } catch (error) {
            Portal.toast(error.message, "error");
        }
    });

    jobSelect.addEventListener("change", loadSlots);
    document.getElementById("status-filter").addEventListener("change", loadInterviews);

    addSlotRow();

    try { await loadJobs(); } catch (error) { Portal.showMessage(message, error.message, "error"); }
    loadSlots();
    loadInterviews();
});
