"use strict";

// VIEW: "Report this vacancy" dialog on the job listing page. It only collects
// the reason and sends it; duplicate-report and eligibility rules are enforced
// by the backend, whose message is shown to the candidate.
(function () {

    function token() {
        try {
            const entry = Object.entries(localStorage).find(
                ([key]) => key.startsWith("sb-") && key.endsWith("-auth-token")
            );
            if (!entry) { return null; }
            const session = JSON.parse(entry[1]);
            return session.access_token || session.currentSession?.access_token || null;
        } catch (error) {
            return null;
        }
    }

    function buildDialog() {
        const dialog = document.createElement("dialog");
        dialog.id = "report-dialog";
        dialog.style.cssText = "max-width:480px;width:92%;border-radius:10px;padding:20px";
        dialog.innerHTML = `
            <form method="dialog" id="report-form">
                <h2 style="margin-top:0">Report this vacancy</h2>
                <p>Tell us why this listing looks misleading or suspicious.</p>
                <p><label for="report-reason"><strong>Reason</strong> (3-200 characters)</label><br>
                   <input id="report-reason" type="text" maxlength="200" required style="width:100%"></p>
                <p><label for="report-details">More details (optional)</label><br>
                   <textarea id="report-details" rows="4" maxlength="2000" style="width:100%"></textarea></p>
                <p id="report-feedback" role="status"></p>
                <p><button type="submit" id="report-send">Send report</button>
                   <button type="button" id="report-cancel">Close</button></p>
            </form>`;
        document.body.appendChild(dialog);
        return dialog;
    }

    let dialog = null;
    let jobId = null;

    document.addEventListener("click", async (event) => {
        const open = event.target.closest("button[data-report-job-id]");

        if (open) {
            if (!token()) { window.location.assign("/login"); return; }

            dialog = dialog || buildDialog();
            jobId = open.dataset.reportJobId;
            dialog.querySelector("#report-reason").value = "";
            dialog.querySelector("#report-details").value = "";
            dialog.querySelector("#report-feedback").textContent = "";
            dialog.querySelector("#report-send").disabled = false;
            dialog.showModal();
            return;
        }

        if (event.target.id === "report-cancel") { dialog.close(); }
    });

    document.addEventListener("submit", async (event) => {
        if (event.target.id !== "report-form") { return; }

        event.preventDefault();

        const feedback = dialog.querySelector("#report-feedback");
        const send = dialog.querySelector("#report-send");
        send.disabled = true;
        feedback.textContent = "Sending...";

        try {
            const response = await fetch(`/api/v1/candidate/jobs/${encodeURIComponent(jobId)}/report`, {
                method: "POST",
                headers: { "Content-Type": "application/json", Authorization: `Bearer ${token()}` },
                body: JSON.stringify({
                    reason: dialog.querySelector("#report-reason").value,
                    details: dialog.querySelector("#report-details").value
                })
            });

            const data = await response.json().catch(() => ({}));

            if (!response.ok) {
                feedback.textContent = data.error || "The report could not be sent.";
                send.disabled = false;
                return;
            }

            feedback.textContent = data.message || "Report sent.";
        } catch (error) {
            feedback.textContent = "Network error. Please try again.";
            send.disabled = false;
        }
    });
})();
