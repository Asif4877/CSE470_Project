"use strict";

// VIEW: company profile page. All rules (who may edit, when verification can be
// requested) come from the backend as can_edit / can_request_verification.
document.addEventListener("DOMContentLoaded", async () => {

    await Portal.init({ roles: ["recruiter"], active: "company" });

    const message = document.getElementById("page-message");
    const form = document.getElementById("company-form");
    const fields = ["name", "industry", "website", "city", "country", "description"];

    let company = null;

    const EXPLANATION = {
        unverified: "Your company is not verified yet. Only verified companies can publish vacancies.",
        pending: "Your request is waiting for an administrator's review. You will be notified of the decision.",
        verified: "Your company is verified. You can publish vacancies.",
        rejected: "Your last request was rejected. Fix the problem below and request verification again."
    };

    function render() {
        const card = document.getElementById("verification-card");

        if (!company) {
            card.hidden = true;
            return;
        }

        card.hidden = false;
        document.getElementById("form-heading").textContent = "Company details";
        document.getElementById("save-button").textContent = "Save changes";

        fields.forEach((name) => { form.elements[name].value = company[name] || ""; });
        fields.forEach((name) => { form.elements[name].disabled = !company.can_edit; });
        document.getElementById("save-button").hidden = !company.can_edit;

        document.getElementById("verification-badge").innerHTML = Portal.badge(company.verification_status);
        document.getElementById("verification-text").textContent = EXPLANATION[company.verification_status] || "";

        const reason = document.getElementById("verification-reason");
        const latest = company.latest_request;
        reason.hidden = !(company.verification_status === "rejected" && latest && latest.rejection_reason);
        reason.textContent = latest ? `Reason: ${latest.rejection_reason}` : "";

        document.getElementById("verification-request").hidden = !company.can_request_verification;
    }

    async function load() {
        try {
            const result = await Portal.api("/api/v1/recruiter/company");
            company = result.data;
            render();
        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    }

    form.addEventListener("submit", async (event) => {
        event.preventDefault();

        const body = {};
        fields.forEach((name) => { body[name] = form.elements[name].value; });

        try {
            const result = await Portal.api("/api/v1/recruiter/company", {
                method: company ? "PUT" : "POST",
                body
            });

            company = result.data;
            render();
            Portal.showMessage(message, company ? "Company saved." : "", "success");
            Portal.toast("Company saved.", "success");
        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    });

    document.getElementById("request-verification").addEventListener("click", async () => {
        try {
            const result = await Portal.api("/api/v1/recruiter/company/verification-request", {
                method: "POST",
                body: { note: document.getElementById("verification-note").value }
            });

            company = result.data;
            render();
            Portal.toast("Verification requested.", "success");
        } catch (error) {
            Portal.showMessage(message, error.message, "error");
        }
    });

    load();
});
