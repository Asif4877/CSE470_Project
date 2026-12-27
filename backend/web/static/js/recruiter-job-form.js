"use strict";

// VIEW: vacancy editor. It collects input and shows the backend's validation
// and lifecycle messages; no business rules are decided here.
document.addEventListener("DOMContentLoaded", async () => {

    await Portal.init({ roles: ["recruiter"], active: "jobs" });

    let jobId = document.currentScript?.dataset.jobId ||
        document.querySelector("script[data-job-id]")?.dataset.jobId || "";

    const form = document.getElementById("job-form");
    const message = document.getElementById("page-message");
    const $ = (id) => document.getElementById(id);

    let questionsLocked = false;
    let status = "draft";
    let skills = [];          // [{skill_id, name, is_required}]
    let questions = [];       // editor state

    const QUESTION_TYPES = [
        ["short_text", "Short text"], ["long_text", "Long text"], ["yes_no", "Yes / No"],
        ["single_choice", "Single choice"], ["multiple_choice", "Multiple choice"], ["number", "Number"]
    ];

    // ---------- reference data ----------

    async function loadDepartments() {
        try {
            const result = await Portal.api("/api/v1/departments");
            $("department_id").insertAdjacentHTML("beforeend",
                result.data.map((d) => `<option value="${Portal.esc(d.id)}">${Portal.esc(d.name)}</option>`).join(""));
        } catch (error) { /* optional field */ }
    }

    // ---------- skills picker ----------

    function renderSkills() {
        $("selected-skills").innerHTML = skills.map((s, i) => `
            <span class="badge" style="padding:6px 10px">
                ${Portal.esc(s.name)}
                <label style="font-weight:400"><input type="checkbox" data-req="${i}" ${s.is_required ? "checked" : ""}> required</label>
                <button type="button" class="small-button" data-remove-skill="${i}" aria-label="Remove ${Portal.esc(s.name)}">x</button>
            </span>`).join("") || '<span class="muted">No skills selected.</span>';
    }

    let searchTimer = null;

    $("skill-search").addEventListener("input", () => {
        clearTimeout(searchTimer);

        searchTimer = setTimeout(async () => {
            const q = $("skill-search").value.trim();

            if (!q) { $("skill-results").innerHTML = ""; return; }

            try {
                const result = await Portal.api("/api/v1/skills", { query: { q, limit: 12 } });
                $("skill-results").innerHTML = result.data
                    .filter((s) => !skills.some((x) => x.skill_id === s.id))
                    .map((s) => `<button type="button" class="small-button secondary-button" data-add-skill="${Portal.esc(s.id)}" data-name="${Portal.esc(s.name)}">+ ${Portal.esc(s.name)}</button>`)
                    .join("") || '<span class="muted">No matching skills.</span>';
            } catch (error) {
                Portal.showMessage(message, error.message, "error");
            }
        }, 250);
    });

    $("skill-results").addEventListener("click", (event) => {
        const b = event.target.closest("[data-add-skill]");
        if (!b) { return; }
        skills.push({ skill_id: b.dataset.addSkill, name: b.dataset.name, is_required: true });
        b.remove();
        renderSkills();
    });

    $("selected-skills").addEventListener("click", (event) => {
        const r = event.target.closest("[data-remove-skill]");
        if (r) { skills.splice(Number(r.dataset.removeSkill), 1); renderSkills(); }
    });

    $("selected-skills").addEventListener("change", (event) => {
        const c = event.target.closest("[data-req]");
        if (c) { skills[Number(c.dataset.req)].is_required = c.checked; }
    });

    // ---------- screening question editor ----------

    function renderQuestions() {
        $("questions-locked").hidden = !questionsLocked;
        $("add-question").hidden = questionsLocked;

        $("question-list").innerHTML = questions.map((q, i) => {
            const choice = q.question_type === "single_choice" || q.question_type === "multiple_choice";

            return `<div class="card" data-q="${i}" style="padding:14px">
                <div class="form-grid">
                    <div class="form-field full-width">
                        <label>Question ${i + 1}</label>
                        <input data-f="question_text" value="${Portal.esc(q.question_text)}" maxlength="500" ${questionsLocked ? "disabled" : ""}>
                    </div>
                    <div class="form-field">
                        <label>Answer type</label>
                        <select data-f="question_type" ${questionsLocked ? "disabled" : ""}>${Portal.options(QUESTION_TYPES, q.question_type)}</select>
                    </div>
                    <div class="form-field">
                        <label><input type="checkbox" data-f="is_required" ${q.is_required ? "checked" : ""} ${questionsLocked ? "disabled" : ""}> Required</label>
                    </div>
                    ${choice ? `<div class="form-field full-width">
                        <label>Options (one per line)</label>
                        <textarea data-f="options" ${questionsLocked ? "disabled" : ""}>${Portal.esc((q.options || []).join("\n"))}</textarea>
                    </div>` : ""}
                </div>
                ${questionsLocked ? "" : `<div class="row" style="margin-top:8px">
                    <button type="button" class="small-button secondary-button" data-move="-1">Up</button>
                    <button type="button" class="small-button secondary-button" data-move="1">Down</button>
                    <button type="button" class="small-button danger-button" data-delete>Remove</button>
                </div>`}
            </div>`;
        }).join("");
    }

    function syncQuestionsFromDom() {
        document.querySelectorAll("#question-list [data-q]").forEach((card) => {
            const q = questions[Number(card.dataset.q)];
            q.question_text = card.querySelector('[data-f="question_text"]').value;
            q.question_type = card.querySelector('[data-f="question_type"]').value;
            q.is_required = card.querySelector('[data-f="is_required"]').checked;
            const options = card.querySelector('[data-f="options"]');
            q.options = options ? options.value.split("\n") : [];
        });
    }

    $("add-question").addEventListener("click", () => {
        syncQuestionsFromDom();
        questions.push({ question_text: "", question_type: "short_text", options: [], is_required: true });
        renderQuestions();
    });

    $("question-list").addEventListener("change", (event) => {
        if (event.target.matches('[data-f="question_type"]')) { syncQuestionsFromDom(); renderQuestions(); }
    });

    $("question-list").addEventListener("click", (event) => {
        const card = event.target.closest("[data-q]");
        if (!card) { return; }
        syncQuestionsFromDom();
        const i = Number(card.dataset.q);

        if (event.target.closest("[data-delete]")) { questions.splice(i, 1); }

        const move = event.target.closest("[data-move]");
        if (move) {
            const j = i + Number(move.dataset.move);
            if (j >= 0 && j < questions.length) { [questions[i], questions[j]] = [questions[j], questions[i]]; }
        }

        renderQuestions();
    });

    // ---------- load existing vacancy ----------

    function fill(v) {
        status = v.status;
        $("form-title").textContent = "Edit vacancy";
        $("form-status").innerHTML = Portal.badge(v.status) + (v.moderation_status === "hidden" ? " " + Portal.badge("hidden") : "");

        $("title").value = v.title;
        $("description").value = v.description;
        $("requirements").value = v.requirements;
        $("employment_type").value = v.employment_type;
        $("workplace_type").value = v.workplace_type;
        $("city").value = v.city;
        $("country").value = v.country;
        $("department_id").value = v.department_id;
        $("deadline").value = Portal.isoToLocalInput(v.application_deadline);
        $("salary_min").value = v.salary_min ?? "";
        $("salary_max").value = v.salary_max ?? "";
        $("salary_currency").value = v.salary_currency;
        $("grad_from").value = v.eligible_graduation_year_from ?? "";
        $("grad_to").value = v.eligible_graduation_year_to ?? "";

        skills = v.skills.map((s) => ({ skill_id: s.skill_id, name: s.name, is_required: s.is_required }));
        questions = v.screening_questions.map((q) => ({ ...q }));
        questionsLocked = v.questions_locked;

        $("publish-button").hidden = v.status !== "draft";
    }

    async function load() {
        renderSkills();
        await loadDepartments();

        if (!jobId) {
            renderQuestions();
            return;
        }

        try {
            const result = await Portal.api(`/api/v1/recruiter/jobs/${jobId}`);
            fill(result.data);
            renderSkills();
            renderQuestions();
        } catch (error) {
            Portal.showMessage(message, error.message, "error");
            form.hidden = true;
        }
    }

    // ---------- save ----------

    const numberOrNull = (id) => ($(id).value === "" ? null : Number($(id).value));

    function collect() {
        return {
            title: $("title").value,
            description: $("description").value,
            requirements: $("requirements").value,
            employment_type: $("employment_type").value,
            workplace_type: $("workplace_type").value,
            city: $("city").value,
            country: $("country").value,
            department_id: $("department_id").value,
            salary_min: numberOrNull("salary_min"),
            salary_max: numberOrNull("salary_max"),
            salary_currency: $("salary_currency").value,
            application_deadline: Portal.localInputToIso($("deadline").value),
            eligible_graduation_year_from: numberOrNull("grad_from"),
            eligible_graduation_year_to: numberOrNull("grad_to"),
            skills: skills.map((s) => ({ skill_id: s.skill_id, is_required: s.is_required }))
        };
    }

    form.addEventListener("submit", async (event) => {
        event.preventDefault();

        const publish = event.submitter?.dataset.after === "publish";
        const body = collect();

        if (!body.application_deadline) {
            Portal.showMessage(message, "Choose an application deadline.", "error");
            return;
        }

        syncQuestionsFromDom();

        const wasNew = !jobId;
        let id = jobId;

        try {
            const saved = await Portal.api(
                id ? `/api/v1/recruiter/jobs/${id}` : "/api/v1/recruiter/jobs",
                { method: id ? "PUT" : "POST", body }
            );

            id = saved.data.id;
            jobId = id; // later retries update this vacancy instead of creating another

            if (!questionsLocked) {
                await Portal.api(`/api/v1/recruiter/jobs/${id}/screening-questions`, {
                    method: "PUT",
                    body: { questions }
                });
            }

            if (publish) {
                await Portal.api(`/api/v1/recruiter/jobs/${id}/status`, {
                    method: "POST",
                    body: { status: "published" }
                });
            }

            Portal.toast(publish ? "Vacancy saved and published." : "Vacancy saved.", "success");

            window.location.assign(publish || wasNew ? "/recruiter/jobs" : `/recruiter/jobs/${id}/edit`);

        } catch (error) {
            // If the vacancy was saved but a later step failed, continue editing it.
            Portal.showMessage(message, error.message, "error");

            if (id && wasNew) {
                window.history.replaceState({}, "", `/recruiter/jobs/${id}/edit`);
                Portal.toast("The vacancy was saved as a draft. Fix the problem and try again.", "info");
            }
        }
    });

    load();
});
