const API_BASE = "/api/v1";

let supabaseClient = null;

let educationRecords = [];
let experienceRecords = [];
let candidateSkills = [];
let portfolioRecords = [];
let resumeRecords = [];

const $ = (id) => document.getElementById(id);

// -----------------------------------------------------------------------------
// Messages and helpers
// -----------------------------------------------------------------------------

function showMessage(message, type = "info") {
    const element = $("page-status");

    element.textContent = message;
    element.className = `status-message ${type}`;

    if (message) {
        element.scrollIntoView({
            behavior: "smooth",
            block: "nearest"
        });
    }
}

function escapeHTML(value) {
    return String(value ?? "").replace(/[&<>"']/g, character => {
        const entities = {
            "&": "&amp;",
            "<": "&lt;",
            ">": "&gt;",
            '"': "&quot;",
            "'": "&#039;"
        };

        return entities[character];
    });
}

function numberOrZero(value) {
    if (value === "" || value === null || value === undefined) {
        return 0;
    }

    const result = Number(value);
    return Number.isFinite(result) ? result : 0;
}

function setFormValues(form, values) {
    for (const [name, value] of Object.entries(values)) {
        const field = form.elements.namedItem(name);

        if (!field) {
            continue;
        }

        if (field.type === "checkbox") {
            field.checked = Boolean(value);
        } else {
            field.value = value ?? "";
        }
    }
}

// -----------------------------------------------------------------------------
// Supabase initialization and authentication
// -----------------------------------------------------------------------------

async function initializeSupabase() {
    // Reuse an existing global client when the rest of the frontend exposes it.
    if (
        window.supabaseClient &&
        typeof window.supabaseClient.auth?.getSession === "function"
    ) {
        supabaseClient = window.supabaseClient;
    } else {
        // Retrieve public Supabase configuration from the backend.
        const response = await fetch("/api/v1/public-config");

        if (!response.ok) {
            throw new Error("Unable to retrieve Supabase configuration.");
        }

        const result = await response.json();
        const config = result.data ?? result;

        const supabaseURL =
            config.supabaseURL ??
            config.supabaseUrl ??
            config.supabase_url ??
            config.url;

        const publishableKey =
            config.supabasePublishableKey ??
            config.supabase_publishable_key ??
            config.publishableKey ??
            config.publishable_key ??
            config.supabaseAnonKey ??
            config.anonKey;

        if (!supabaseURL || !publishableKey) {
            throw new Error(
                "The public Supabase configuration has unexpected field names."
            );
        }

        // Import Supabase JS without adding a Go or npm dependency.
        const { createClient } = await import(
            "https://esm.sh/@supabase/supabase-js@2"
        );

        supabaseClient = createClient(
            supabaseURL,
            publishableKey
        );

        // Expose the client for other page scripts if needed.
        window.supabaseClient = supabaseClient;
    }

    const { data, error } = await supabaseClient.auth.getSession();

    if (error) {
        throw new Error("Unable to retrieve your login session.");
    }

    if (!data.session) {
        window.location.replace("/login");
        return false;
    }

    return true;
}

// -----------------------------------------------------------------------------
// Authenticated API helper
// -----------------------------------------------------------------------------

async function api(path, options = {}) {
    const {
        data,
        error: sessionError
    } = await supabaseClient.auth.getSession();

    if (sessionError || !data.session) {
        window.location.replace("/login");
        throw new Error("Your session has expired. Please sign in again.");
    }

    const headers = new Headers(options.headers || {});

    headers.set(
        "Authorization",
        `Bearer ${data.session.access_token}`
    );

    const body = options.body;

    // Do not manually set Content-Type for FormData.
    if (body && !(body instanceof FormData)) {
        headers.set("Content-Type", "application/json");
    }

    const response = await fetch(
        `${API_BASE}${path}`,
        {
            ...options,
            headers
        }
    );

    const responseText = await response.text();

    let result = {};

    if (responseText) {
        try {
            result = JSON.parse(responseText);
        } catch {
            result = { error: "The server returned an invalid response." };
        }
    }

    if (!response.ok) {
        throw new Error(
            result.error || `Request failed with status ${response.status}.`
        );
    }

    return result;
}

// -----------------------------------------------------------------------------
// Reference data
// -----------------------------------------------------------------------------

async function loadDepartments() {
    const result = await api("/departments");

    const departments = result.data || [];

    const profileSelect = $("department_id");
    const educationSelect = $("education-department");

    const options = departments.map(department => `
        <option value="${escapeHTML(department.id)}">
            ${escapeHTML(department.name)}
        </option>
    `).join("");

    profileSelect.innerHTML =
        '<option value="">Select department</option>' + options;

    educationSelect.innerHTML =
        '<option value="">Select department</option>' + options;
}

async function loadSkillCatalogue() {
    const result = await api("/skills?limit=100");

    const skills = result.data || [];

    $("skill-id").innerHTML =
        '<option value="">Select skill</option>' +
        skills.map(skill => `
            <option value="${escapeHTML(skill.id)}">
                ${escapeHTML(skill.name)}
            </option>
        `).join("");
}

// -----------------------------------------------------------------------------
// Candidate profile
// -----------------------------------------------------------------------------

async function loadProfile() {
    const result = await api("/candidate/profile");
    const profile = result.data || {};

    setFormValues($("profile-form"), {
        full_name: profile.full_name,
        phone: profile.phone,
        headline: profile.headline,
        summary: profile.summary,
        department_id: profile.department_id,
        graduation_year: profile.graduation_year || "",
        city: profile.city,
        country: profile.country,
        years_experience: profile.years_experience ?? 0
    });
}

$("profile-form").addEventListener("submit", async event => {
    event.preventDefault();

    const form = event.currentTarget;
    const values = Object.fromEntries(new FormData(form).entries());

    values.graduation_year = numberOrZero(values.graduation_year);
    values.years_experience = numberOrZero(values.years_experience);

    try {
        const result = await api("/candidate/profile", {
            method: "PUT",
            body: JSON.stringify(values)
        });

        showMessage(
            result.message || "Profile updated successfully.",
            "success"
        );

        await loadProfile();
    } catch (error) {
        showMessage(error.message, "error");
    }
});

// -----------------------------------------------------------------------------
// Education
// -----------------------------------------------------------------------------

async function loadEducation() {
    const result = await api("/candidate/education");

    educationRecords = result.data || [];

    renderEducation();
}

function renderEducation() {
    const container = $("education-list");

    if (educationRecords.length === 0) {
        container.innerHTML = `
            <p class="empty-state">No education records added yet.</p>
        `;
        return;
    }

    container.innerHTML = educationRecords.map(item => `
        <article class="record-item">
            <h3>${escapeHTML(item.institution)}</h3>

            <p>
                ${escapeHTML(item.degree)}
                ${item.field_of_study
                    ? " — " + escapeHTML(item.field_of_study)
                    : ""}
            </p>

            <p>
                ${escapeHTML(item.start_date)}
                ${item.end_date
                    ? " to " + escapeHTML(item.end_date)
                    : ""}
            </p>

            <p>
                ${item.department_name
                    ? "Department: " + escapeHTML(item.department_name)
                    : ""}
                ${item.grade
                    ? " | Grade: " + escapeHTML(item.grade)
                    : ""}
            </p>

            <div class="record-actions">
                <button type="button" class="small-button"
                    data-action="edit-education"
                    data-id="${escapeHTML(item.id)}">
                    Edit
                </button>

                <button type="button" class="danger-button small-button"
                    data-action="delete-education"
                    data-id="${escapeHTML(item.id)}">
                    Delete
                </button>
            </div>
        </article>
    `).join("");
}

$("education-form").addEventListener("submit", async event => {
    event.preventDefault();

    const form = event.currentTarget;
    const values = Object.fromEntries(new FormData(form).entries());

    const recordID = values.id;
    delete values.id;

    values.graduation_year = numberOrZero(values.graduation_year);

    try {
        const path = recordID
            ? `/candidate/education/${encodeURIComponent(recordID)}`
            : "/candidate/education";

        const result = await api(path, {
            method: recordID ? "PUT" : "POST",
            body: JSON.stringify(values)
        });

        form.reset();

        await loadEducation();

        showMessage(
            result.message || "Education saved successfully.",
            "success"
        );
    } catch (error) {
        showMessage(error.message, "error");
    }
});

$("education-list").addEventListener("click", async event => {
    const button = event.target.closest("button[data-action]");

    if (!button) {
        return;
    }

    const id = button.dataset.id;

    if (button.dataset.action === "edit-education") {
        const item = educationRecords.find(record => record.id === id);

        if (item) {
            setFormValues($("education-form"), item);
            $("education-form").scrollIntoView({
                behavior: "smooth",
                block: "center"
            });
        }

        return;
    }

    if (button.dataset.action === "delete-education") {
        if (!window.confirm("Delete this education record?")) {
            return;
        }

        try {
            const result = await api(
                `/candidate/education/${encodeURIComponent(id)}`,
                { method: "DELETE" }
            );

            await loadEducation();

            showMessage(
                result.message || "Education record deleted.",
                "success"
            );
        } catch (error) {
            showMessage(error.message, "error");
        }
    }
});

// -----------------------------------------------------------------------------
// Experience
// -----------------------------------------------------------------------------

async function loadExperience() {
    const result = await api("/candidate/experience");

    experienceRecords = result.data || [];

    renderExperience();
}

function renderExperience() {
    const container = $("experience-list");

    if (experienceRecords.length === 0) {
        container.innerHTML = `
            <p class="empty-state">No experience records added yet.</p>
        `;
        return;
    }

    container.innerHTML = experienceRecords.map(item => `
        <article class="record-item">
            <h3>${escapeHTML(item.job_title)}</h3>

            <p>${escapeHTML(item.organization_name)}</p>

            <p>
                ${escapeHTML(item.start_date)}
                ${item.is_current
                    ? " — Present"
                    : item.end_date
                        ? " — " + escapeHTML(item.end_date)
                        : ""}
            </p>

            <p>
                ${escapeHTML(item.employment_type)}
                ${item.city ? " | " + escapeHTML(item.city) : ""}
                ${item.country ? ", " + escapeHTML(item.country) : ""}
            </p>

            <div class="record-actions">
                <button type="button" class="small-button"
                    data-action="edit-experience"
                    data-id="${escapeHTML(item.id)}">
                    Edit
                </button>

                <button type="button" class="danger-button small-button"
                    data-action="delete-experience"
                    data-id="${escapeHTML(item.id)}">
                    Delete
                </button>
            </div>
        </article>
    `).join("");
}

$("experience-form").addEventListener("submit", async event => {
    event.preventDefault();

    const form = event.currentTarget;
    const values = Object.fromEntries(new FormData(form).entries());

    const recordID = values.id;

    delete values.id;

    values.is_current = form.elements.namedItem("is_current").checked;

    try {
        const path = recordID
            ? `/candidate/experience/${encodeURIComponent(recordID)}`
            : "/candidate/experience";

        const result = await api(path, {
            method: recordID ? "PUT" : "POST",
            body: JSON.stringify(values)
        });

        form.reset();

        await loadExperience();

        showMessage(
            result.message || "Experience saved successfully.",
            "success"
        );
    } catch (error) {
        showMessage(error.message, "error");
    }
});

$("experience-list").addEventListener("click", async event => {
    const button = event.target.closest("button[data-action]");

    if (!button) {
        return;
    }

    const id = button.dataset.id;

    if (button.dataset.action === "edit-experience") {
        const item = experienceRecords.find(record => record.id === id);

        if (item) {
            setFormValues($("experience-form"), item);
            $("experience-form").scrollIntoView({
                behavior: "smooth",
                block: "center"
            });
        }

        return;
    }

    if (button.dataset.action === "delete-experience") {
        if (!window.confirm("Delete this experience record?")) {
            return;
        }

        try {
            const result = await api(
                `/candidate/experience/${encodeURIComponent(id)}`,
                { method: "DELETE" }
            );

            await loadExperience();

            showMessage(
                result.message || "Experience record deleted.",
                "success"
            );
        } catch (error) {
            showMessage(error.message, "error");
        }
    }
});

// -----------------------------------------------------------------------------
// Candidate skills
// -----------------------------------------------------------------------------

async function loadCandidateSkills() {
    const result = await api("/candidate/skills");

    candidateSkills = result.data || [];

    renderCandidateSkills();
}

function renderCandidateSkills() {
    const container = $("skill-list");

    if (candidateSkills.length === 0) {
        container.innerHTML = `
            <p class="empty-state">No skills added yet.</p>
        `;
        return;
    }

    container.innerHTML = candidateSkills.map(item => `
        <article class="record-item">
            <h3>${escapeHTML(item.name)}</h3>

            <p>
                ${escapeHTML(item.category)}
                ${item.proficiency_level
                    ? " | " + escapeHTML(item.proficiency_level)
                    : ""}
                | ${escapeHTML(item.years_experience)} years
            </p>

            <div class="record-actions">
                <button type="button" class="danger-button small-button"
                    data-action="delete-skill"
                    data-id="${escapeHTML(item.skill_id)}">
                    Remove
                </button>
            </div>
        </article>
    `).join("");
}

$("skill-form").addEventListener("submit", async event => {
    event.preventDefault();

    const form = event.currentTarget;
    const values = Object.fromEntries(new FormData(form).entries());

    values.years_experience = numberOrZero(values.years_experience);

    try {
        const result = await api("/candidate/skills", {
            method: "POST",
            body: JSON.stringify(values)
        });

        form.reset();

        $("skill-years").value = "0";

        await loadCandidateSkills();

        showMessage(
            result.message || "Skill added successfully.",
            "success"
        );
    } catch (error) {
        showMessage(error.message, "error");
    }
});

$("skill-list").addEventListener("click", async event => {
    const button = event.target.closest(
        'button[data-action="delete-skill"]'
    );

    if (!button) {
        return;
    }

    if (!window.confirm("Remove this skill from your profile?")) {
        return;
    }

    try {
        const result = await api(
            `/candidate/skills/${encodeURIComponent(button.dataset.id)}`,
            { method: "DELETE" }
        );

        await loadCandidateSkills();

        showMessage(
            result.message || "Skill removed.",
            "success"
        );
    } catch (error) {
        showMessage(error.message, "error");
    }
});

// -----------------------------------------------------------------------------
// Portfolio links
// -----------------------------------------------------------------------------

async function loadPortfolio() {
    const result = await api("/candidate/portfolio");

    portfolioRecords = result.data || [];

    renderPortfolio();
}

function renderPortfolio() {
    const container = $("portfolio-list");

    if (portfolioRecords.length === 0) {
        container.innerHTML = `
            <p class="empty-state">No portfolio links added yet.</p>
        `;
        return;
    }

    container.innerHTML = portfolioRecords.map(item => `
        <article class="record-item">
            <h3>${escapeHTML(item.label)}</h3>

            <p>
                <a href="${escapeHTML(item.url)}"
                   target="_blank" rel="noopener noreferrer">
                    ${escapeHTML(item.url)}
                </a>
            </p>

            <div class="record-actions">
                <button type="button" class="small-button"
                    data-action="edit-portfolio"
                    data-id="${escapeHTML(item.id)}">
                    Edit
                </button>

                <button type="button" class="danger-button small-button"
                    data-action="delete-portfolio"
                    data-id="${escapeHTML(item.id)}">
                    Delete
                </button>
            </div>
        </article>
    `).join("");
}

$("portfolio-form").addEventListener("submit", async event => {
    event.preventDefault();

    const form = event.currentTarget;
    const values = Object.fromEntries(new FormData(form).entries());

    const recordID = values.id;
    delete values.id;

    try {
        const path = recordID
            ? `/candidate/portfolio/${encodeURIComponent(recordID)}`
            : "/candidate/portfolio";

        const result = await api(path, {
            method: recordID ? "PUT" : "POST",
            body: JSON.stringify(values)
        });

        form.reset();

        await loadPortfolio();

        showMessage(
            result.message || "Portfolio link saved successfully.",
            "success"
        );
    } catch (error) {
        showMessage(error.message, "error");
    }
});

$("portfolio-list").addEventListener("click", async event => {
    const button = event.target.closest("button[data-action]");

    if (!button) {
        return;
    }

    const id = button.dataset.id;

    if (button.dataset.action === "edit-portfolio") {
        const item = portfolioRecords.find(record => record.id === id);

        if (item) {
            setFormValues($("portfolio-form"), item);
            $("portfolio-form").scrollIntoView({
                behavior: "smooth",
                block: "center"
            });
        }

        return;
    }

    if (button.dataset.action === "delete-portfolio") {
        if (!window.confirm("Delete this portfolio link?")) {
            return;
        }

        try {
            const result = await api(
                `/candidate/portfolio/${encodeURIComponent(id)}`,
                { method: "DELETE" }
            );

            await loadPortfolio();

            showMessage(
                result.message || "Portfolio link deleted.",
                "success"
            );
        } catch (error) {
            showMessage(error.message, "error");
        }
    }
});

// -----------------------------------------------------------------------------
// Résumés
// -----------------------------------------------------------------------------

async function loadResumes() {
    const result = await api("/candidate/resumes");

    resumeRecords = result.data || [];

    renderResumes();
}

function formatBytes(bytes) {
    if (bytes < 1024) {
        return `${bytes} bytes`;
    }

    if (bytes < 1024 * 1024) {
        return `${(bytes / 1024).toFixed(1)} KB`;
    }

    return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

function renderResumes() {
    const container = $("resume-list");

    if (resumeRecords.length === 0) {
        container.innerHTML = `
            <p class="empty-state">
                You have not uploaded any résumés yet.
            </p>
        `;
        return;
    }

    container.innerHTML = resumeRecords.map(item => `
        <article class="record-item">
            <h3>
                ${escapeHTML(item.original_filename)}
                ${item.is_default ? " — Default résumé" : ""}
            </h3>

            <p>
                ${escapeHTML(formatBytes(item.size_bytes))}
                | Uploaded: ${escapeHTML(item.created_at)}
            </p>

            <div class="record-actions">

                <button type="button" class="small-button"
                    data-action="download-resume"
                    data-id="${escapeHTML(item.id)}">
                    Download
                </button>

                ${!item.is_default ? `
                    <button type="button" class="small-button"
                        data-action="default-resume"
                        data-id="${escapeHTML(item.id)}">
                        Make Default
                    </button>
                ` : ""}

                <label class="small-button">
                    Replace PDF
                    <input type="file"
                           accept=".pdf,application/pdf"
                           data-replace-resume="${escapeHTML(item.id)}"
                           hidden>
                </label>

                <button type="button" class="danger-button small-button"
                    data-action="delete-resume"
                    data-id="${escapeHTML(item.id)}">
                    Archive
                </button>
            </div>
        </article>
    `).join("");
}

$("resume-form").addEventListener("submit", async event => {
    event.preventDefault();

    const file = $("resume-file").files[0];

    if (!file) {
        showMessage("Select a PDF résumé first.", "error");
        return;
    }

    const formData = new FormData();
    formData.append("resume", file);

    try {
        const result = await api("/candidate/resumes", {
            method: "POST",
            body: formData
        });

        $("resume-form").reset();

        await loadResumes();

        showMessage(
            result.message || "Résumé uploaded successfully.",
            "success"
        );
    } catch (error) {
        showMessage(error.message, "error");
    }
});

// Delegated action buttons for downloading, default selection and archiving.
$("resume-list").addEventListener("click", async event => {
    const button = event.target.closest("button[data-action]");

    if (!button) {
        return;
    }

    const id = button.dataset.id;
    const action = button.dataset.action;

    try {
        if (action === "download-resume") {
            const result = await api(
                `/candidate/resumes/${encodeURIComponent(id)}/download`
            );

            const link = document.createElement("a");
            link.href = result.data.url;
            link.target = "_blank";
            link.rel = "noopener noreferrer";

            document.body.appendChild(link);
            link.click();
            link.remove();

            return;
        }

        if (action === "default-resume") {
            const result = await api(
                `/candidate/resumes/${encodeURIComponent(id)}/default`,
                { method: "POST" }
            );

            await loadResumes();

            showMessage(
                result.message || "Default résumé updated.",
                "success"
            );

            return;
        }

        if (action === "delete-resume") {
            if (!window.confirm(
                "Archive this résumé? Applications that already use it will retain their historical copy."
            )) {
                return;
            }

            const result = await api(
                `/candidate/resumes/${encodeURIComponent(id)}`,
                { method: "DELETE" }
            );

            await loadResumes();

            showMessage(
                result.message || "Résumé archived.",
                "success"
            );
        }
    } catch (error) {
        showMessage(error.message, "error");
    }
});

// Replacing a résumé uses the file input inside each résumé record.
$("resume-list").addEventListener("change", async event => {
    const input = event.target.closest("input[data-replace-resume]");

    if (!input || !input.files || !input.files[0]) {
        return;
    }

    const id = input.dataset.replaceResume;
    const formData = new FormData();

    formData.append("resume", input.files[0]);

    try {
        const result = await api(
            `/candidate/resumes/${encodeURIComponent(id)}/replace`,
            {
                method: "POST",
                body: formData
            }
        );

        await loadResumes();

        showMessage(
            result.message || "Résumé replaced successfully.",
            "success"
        );
    } catch (error) {
        showMessage(error.message, "error");
    }
});

// -----------------------------------------------------------------------------
// Initial page loading
// -----------------------------------------------------------------------------

async function initializePage() {
    try {
        showMessage("Loading your candidate profile...", "info");

        const authenticated = await initializeSupabase();

        if (!authenticated) {
            return;
        }

        await loadDepartments();
        await loadSkillCatalogue();

        await Promise.all([
            loadProfile(),
            loadEducation(),
            loadExperience(),
            loadCandidateSkills(),
            loadPortfolio(),
            loadResumes()
        ]);

        showMessage("Your candidate profile is ready.", "success");
    } catch (error) {
        console.error("Candidate profile initialization failed:", error);
        showMessage(error.message, "error");
    }
}

initializePage();