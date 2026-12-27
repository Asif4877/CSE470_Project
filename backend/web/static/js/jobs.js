
"use strict";

// ============================================================
// CONFIGURATION
// ============================================================

const PAGE_SIZE = 20;

const API_BASE = "/api/v1";


// ============================================================
// DOM ELEMENTS
// ============================================================

const jobsList = document.getElementById("jobs-list");

const jobsMessage = document.getElementById("jobs-message");

const searchForm = document.getElementById("job-search-form");

const searchPanel = document.getElementById("job-search-panel");

const searchButton = document.getElementById("search-jobs-button");

const clearFiltersButton =
    document.getElementById("clear-filters-button");

const keywordFilter = document.getElementById("keyword-filter");

const locationFilter = document.getElementById("location-filter");

const employmentFilter =
    document.getElementById("employment-filter");

const skillFilter = document.getElementById("skill-filter");

const deadlineFrom = document.getElementById("deadline-from");

const deadlineTo = document.getElementById("deadline-to");

const previousButton = document.getElementById("previous-page");

const nextButton = document.getElementById("next-page");

const pageNumber = document.getElementById("page-number");

const pagination = document.getElementById("pagination");

const browseJobsButton =
    document.getElementById("browse-jobs-button");

const savedJobsButton =
    document.getElementById("saved-jobs-button");


// ============================================================
// APPLICATION STATE
// ============================================================

let currentPage = 1;

let hasMore = false;

let currentView = "browse";

let currentJobs = [];

let currentSavedJobs = [];

let savedJobIDs = new Set();


// ============================================================
// AUTHENTICATION
// ============================================================

// auth.js initializes Supabase and persists the session.
// We read the existing access token instead of creating
// another Supabase client.

function getAccessToken() {

    try {

        const authEntry = Object.entries(localStorage).find(
            ([key]) =>
                key.startsWith("sb-") &&
                key.endsWith("-auth-token")
        );

        if (!authEntry) {
            return null;
        }

        const session = JSON.parse(authEntry[1]);

        return (
            session.access_token ||
            session.currentSession?.access_token ||
            null
        );

    } catch (error) {

        console.error(
            "Unable to retrieve authentication session:",
            error
        );

        return null;

    }

}


function getAuthenticatedHeaders() {

    const token = getAccessToken();

    if (!token) {
        return null;
    }

    return {
        Authorization: `Bearer ${token}`
    };

}


// ============================================================
// GENERAL HELPERS
// ============================================================

async function readJSON(response) {

    const responseText = await response.text();

    if (!responseText) {
        return {};
    }

    try {

        return JSON.parse(responseText);

    } catch {

        return {
            error: responseText
        };

    }

}


function showMessage(message, showLoginLink = false) {

    jobsMessage.replaceChildren();

    jobsMessage.appendChild(
        document.createTextNode(message)
    );

    if (showLoginLink) {

        jobsMessage.appendChild(
            document.createTextNode(" ")
        );

        const loginLink = document.createElement("a");

        loginLink.href = "/login";

        loginLink.textContent = "Sign In";

        jobsMessage.appendChild(loginLink);

    }

}


function formatDate(value) {

    const date = new Date(value);

    if (Number.isNaN(date.getTime())) {
        return "Date unavailable";
    }

    return date.toLocaleDateString();

}


function setCurrentView(view) {

    currentView = view;

    const showingSavedJobs = view === "saved";

    searchPanel.hidden = showingSavedJobs;

    pagination.hidden = showingSavedJobs;

    browseJobsButton.classList.toggle(
        "active",
        !showingSavedJobs
    );

    savedJobsButton.classList.toggle(
        "active",
        showingSavedJobs
    );

    browseJobsButton.setAttribute(
        "aria-pressed",
        String(!showingSavedJobs)
    );

    savedJobsButton.setAttribute(
        "aria-pressed",
        String(showingSavedJobs)
    );

}


// ============================================================
// LOAD REFERENCE SKILLS
// ============================================================

// The backend already provides:
//
// GET /api/v1/skills
//
// Each skill has:
// id, name, category.
//
// The dropdown uses the skill UUID as its value.

async function loadSkills() {

    try {

        const response = await fetch(
            `${API_BASE}/skills`
        );

        const result = await readJSON(response);

        if (!response.ok) {

            throw new Error(
                result.error || "Unable to load skills."
            );

        }

        const skills = Array.isArray(result.data)
            ? result.data
            : [];

        const groupedSkills = new Map();

        skills.forEach(skill => {

            const category = skill.category || "Other";

            if (!groupedSkills.has(category)) {
                groupedSkills.set(category, []);
            }

            groupedSkills.get(category).push(skill);

        });

        skillFilter.replaceChildren();

        const defaultOption = document.createElement("option");

        defaultOption.value = "";

        defaultOption.textContent = "Any required skill";

        skillFilter.appendChild(defaultOption);

        const categories = Array.from(
            groupedSkills.keys()
        ).sort();

        categories.forEach(category => {

            const group = document.createElement("optgroup");

            group.label = category;

            const categorySkills = groupedSkills
                .get(category)
                .sort((a, b) =>
                    a.name.localeCompare(b.name)
                );

            categorySkills.forEach(skill => {

                const option = document.createElement("option");

                option.value = skill.id;

                option.textContent = skill.name;

                group.appendChild(option);

            });

            skillFilter.appendChild(group);

        });

    } catch (error) {

        console.error("Failed to load skills:", error);

        skillFilter.disabled = true;

        const option = document.createElement("option");

        option.value = "";

        option.textContent = "Unable to load skills";

        skillFilter.appendChild(option);

    }

}


// ============================================================
// RETRIEVE SAVED JOB IDS
// ============================================================

// This is used to determine whether a job has already
// been saved when displaying ordinary search results.

async function refreshSavedJobIDs() {

    const headers = getAuthenticatedHeaders();

    if (!headers) {

        savedJobIDs.clear();

        return;

    }

    try {

        const response = await fetch(
            `${API_BASE}/candidate/saved-jobs`,
            {
                method: "GET",
                headers
            }
        );

        const result = await readJSON(response);

        if (!response.ok) {

            throw new Error(
                result.error || "Unable to retrieve saved jobs."
            );

        }

        const savedJobs = Array.isArray(result.data)
            ? result.data
            : [];

        savedJobIDs = new Set(
            savedJobs.map(job => job.id)
        );

    } catch (error) {

        console.error(
            "Unable to synchronize saved jobs:",
            error
        );

        savedJobIDs.clear();

    }

}


// ============================================================
// BUILD SEARCH URL
// ============================================================

function buildSearchURL(page) {

    const params = new URLSearchParams();

    params.set("page", String(page));

    params.set("page_size", String(PAGE_SIZE));

    const keyword = keywordFilter.value.trim();

    const location = locationFilter.value.trim();

    const employmentType = employmentFilter.value;

    const skillID = skillFilter.value;

    const fromDate = deadlineFrom.value;

    const toDate = deadlineTo.value;

    if (keyword) {
        params.set("q", keyword);
    }

    if (location) {
        params.set("location", location);
    }

    if (employmentType) {
        params.set("employment_type", employmentType);
    }

    if (skillID) {
        params.set("skill_id", skillID);
    }

    if (fromDate) {
        params.set("deadline_from", fromDate);
    }

    if (toDate) {
        params.set("deadline_to", toDate);
    }

    return `${API_BASE}/jobs?${params.toString()}`;

}


// ============================================================
// LOAD PUBLISHED JOBS
// ============================================================

async function loadJobs(page = 1) {

    setCurrentView("browse");

    showMessage("Loading job listings...");

    searchButton.disabled = true;

    jobsList.replaceChildren();

    try {

        // Request the filtered job listings.

        const url = buildSearchURL(page);

        const response = await fetch(url);

        const result = await readJSON(response);

        if (!response.ok) {

            throw new Error(
                result.error || "Unable to retrieve jobs."
            );

        }

        currentJobs = Array.isArray(result.data)
            ? result.data
            : [];

        currentPage = result.pagination?.page || page;

        hasMore = Boolean(
            result.pagination?.has_more
        );

        // Synchronize bookmark information.

        await refreshSavedJobIDs();

        // Display job cards.

        renderJobs(currentJobs);

        updatePagination();

        if (currentJobs.length === 0) {

            showMessage(
                "No job opportunities match your search criteria."
            );

        } else {

            showMessage(
                `${currentJobs.length} job opportunities found.`
            );

        }

    } catch (error) {

        console.error("Failed to load jobs:", error);

        showMessage(
            error.message ||
            "Unable to load job listings. Please try again."
        );

        currentJobs = [];

        jobsList.replaceChildren();

    } finally {

        searchButton.disabled = false;

    }

}


// ============================================================
// CREATE JOB CARD
// ============================================================


function createJobCard(job, savedView = false) {

    const card = document.createElement("article");

    card.className = "job-card";


    // Job title.

    const title = document.createElement("h2");

    title.className = "job-title";

    title.textContent = job.title;


    // Company.

    const company = document.createElement("p");

    company.className = "job-company";

    company.textContent = job.company_name;


    // Location.

    const location = document.createElement("p");

    location.className = "job-details";

    location.textContent =
        [job.city, job.country]
            .filter(Boolean)
            .join(", ") ||
        "Location not specified";


    // Employment type.

    const employment = document.createElement("p");

    employment.className = "job-details";

    employment.textContent =
        `Employment: ${(job.employment_type || "")
            .replaceAll("_", " ")}`;


    // Workplace type.

    const workplace = document.createElement("p");

    workplace.className = "job-details";

    workplace.textContent =
        `Workplace: ${job.workplace_type || "Not specified"}`;


    // Department.

    const department = document.createElement("p");

    department.className = "job-details";

    department.textContent =
        `Department: ${job.department_name || "Not specified"}`;


    // Application deadline.

    const deadline = document.createElement("p");

    deadline.className = "job-deadline";

    deadline.textContent =
        `Application deadline: ${formatDate(
            job.application_deadline
        )}`;


    // Required skills.

    const skills = document.createElement("p");

    skills.className = "job-details";

    const requiredSkills = Array.isArray(job.required_skills)
        ? job.required_skills
        : [];

    skills.textContent = requiredSkills.length > 0
        ? `Required skills: ${requiredSkills.join(", ")}`
        : "Required skills: Not specified";


    // Description.

    const description = document.createElement("p");

    description.className = "job-description";

    description.textContent = job.description;


    // Compensation and requirements (only when the recruiter provided them).

    const extras = [];

    if (job.salary_min != null || job.salary_max != null) {

        const compensation = document.createElement("p");

        compensation.className = "job-compensation";

        const currency = job.salary_currency || "";
        const low = job.salary_min != null ? job.salary_min.toLocaleString() : null;
        const high = job.salary_max != null ? job.salary_max.toLocaleString() : null;

        compensation.textContent = "Compensation: " + (
            low !== null && high !== null
                ? `${currency} ${low} - ${high}`
                : `${currency} ${low !== null ? "from " + low : "up to " + high}`
        );

        extras.push(compensation);

    }

    if (job.requirements) {

        const requirements = document.createElement("p");

        requirements.className = "job-requirements";

        requirements.textContent = `Requirements: ${job.requirements}`;

        extras.push(requirements);

    }


    // Availability status for saved jobs.

    if (savedView) {

        const availability = document.createElement("span");

        availability.className = job.is_open
            ? "job-status open"
            : "job-status unavailable";

        availability.textContent = job.is_open
            ? "Open for applications"
            : "No longer available";

        card.appendChild(availability);

        const savedAt = document.createElement("p");

        savedAt.className = "job-details";

        savedAt.textContent =
            `Saved on: ${formatDate(job.saved_at)}`;

        card.appendChild(savedAt);

    }


    // Action buttons.

    const actions = document.createElement("div");

    actions.className = "job-card-actions";


    // Save / unsave button.

    const saveButton = document.createElement("button");

    saveButton.type = "button";

    saveButton.className = "save-job-button";

    saveButton.dataset.jobId = job.id;

    if (savedView) {

        saveButton.dataset.action = "unsave";

        saveButton.textContent = "Remove from Saved Jobs";

    } else if (savedJobIDs.has(job.id)) {

        saveButton.dataset.action = "unsave";

        saveButton.textContent = "Remove Saved Job";

    } else {

        saveButton.dataset.action = "save";

        saveButton.textContent = "Save Job";

    }

    actions.appendChild(saveButton);


    // Apply button.
    // Saved-job cards do not display Apply Now.

    if (!savedView) {

        const applyButton = document.createElement("button");

        applyButton.type = "button";

        applyButton.className = "apply-job-button";

        applyButton.dataset.applyJobId = job.id;

        applyButton.textContent = "Apply Now";

        actions.appendChild(applyButton);


        // Report button (handled by job-report.js).

        const reportButton = document.createElement("button");

        reportButton.type = "button";

        reportButton.className = "report-job-button";

        reportButton.dataset.reportJobId = job.id;

        reportButton.textContent = "Report";

        actions.appendChild(reportButton);

    }


    // Assemble the card.

    card.append(
        title,
        company,
        location,
        employment,
        workplace,
        department,
        deadline,
        skills,
        description,
        ...extras,
        actions
    );

    return card;

}



// ============================================================
// RENDER PUBLISHED JOBS
// ============================================================

function renderJobs(jobs) {

    jobsList.replaceChildren();

    jobs.forEach(job => {

        const card = createJobCard(job, false);

        jobsList.appendChild(card);

    });

}


// ============================================================
// PAGINATION
// ============================================================

function updatePagination() {

    pageNumber.textContent = `Page ${currentPage}`;

    previousButton.disabled = currentPage <= 1;

    nextButton.disabled = !hasMore;

}


// ============================================================
// LOAD SAVED JOBS
// ============================================================

async function loadSavedJobsView() {

    setCurrentView("saved");

    jobsList.replaceChildren();

    showMessage("Loading your saved jobs...");

    const headers = getAuthenticatedHeaders();

    if (!headers) {

        currentSavedJobs = [];

        savedJobIDs.clear();

        showMessage(
            "You need to sign in as a candidate to view saved jobs.",
            true
        );

        return;

    }

    savedJobsButton.disabled = true;

    try {

        const response = await fetch(
            `${API_BASE}/candidate/saved-jobs`,
            {
                method: "GET",
                headers
            }
        );

        const result = await readJSON(response);

        if (!response.ok) {

            throw new Error(
                result.error || "Unable to retrieve saved jobs."
            );

        }

        currentSavedJobs = Array.isArray(result.data)
            ? result.data
            : [];

        savedJobIDs = new Set(
            currentSavedJobs.map(job => job.id)
        );

        renderSavedJobs(currentSavedJobs);

        if (currentSavedJobs.length === 0) {

            showMessage(
                "You have not saved any jobs yet."
            );

        } else {

            showMessage(
                `You have saved ${currentSavedJobs.length} job(s).`
            );

        }

    } catch (error) {

        console.error(
            "Failed to retrieve saved jobs:",
            error
        );

        currentSavedJobs = [];

        showMessage(
            error.message ||
            "Unable to retrieve saved jobs."
        );

    } finally {

        savedJobsButton.disabled = false;

    }

}


// ============================================================
// RENDER SAVED JOBS
// ============================================================

function renderSavedJobs(jobs) {

    jobsList.replaceChildren();

    jobs.forEach(job => {

        const card = createJobCard(job, true);

        jobsList.appendChild(card);

    });

}


// ============================================================
// SAVE OR UNSAVE A JOB
// ============================================================

async function changeSavedJob(button) {

    const jobID = button.dataset.jobId;

    const action = button.dataset.action;

    const headers = getAuthenticatedHeaders();

    if (!headers) {

        showMessage(
            "Please sign in to save or manage jobs.",
            true
        );

        return;

    }

    if (!jobID || !["save", "unsave"].includes(action)) {
        return;
    }

    button.disabled = true;

    const isSaving = action === "save";

    const method = isSaving ? "POST" : "DELETE";

    const endpoint =
        `${API_BASE}/candidate/saved-jobs/${encodeURIComponent(jobID)}`;

    try {

        const response = await fetch(endpoint, {
            method,
            headers
        });

        const result = await readJSON(response);

        if (!response.ok) {

            throw new Error(
                result.error ||
                (isSaving
                    ? "Unable to save this job."
                    : "Unable to remove this saved job.")
            );

        }

        if (isSaving) {

            savedJobIDs.add(jobID);

            showMessage(
                result.message || "Job saved successfully."
            );

        } else {

            savedJobIDs.delete(jobID);

            showMessage(
                result.message || "Job removed from saved jobs."
            );

        }

        // Refresh the currently displayed view.

        if (currentView === "saved") {

            currentSavedJobs = currentSavedJobs.filter(
                job => job.id !== jobID
            );

            renderSavedJobs(currentSavedJobs);

            if (currentSavedJobs.length === 0) {

                showMessage(
                    "You have not saved any jobs yet."
                );

            }

        } else {

            renderJobs(currentJobs);

        }

    } catch (error) {

        console.error("Bookmark operation failed:", error);

        showMessage(
            error.message ||
            "Unable to update saved jobs."
        );

        button.disabled = false;

    }

}


// ============================================================
// EVENT LISTENERS
// ============================================================


// Search form submission.

searchForm.addEventListener("submit", event => {

    event.preventDefault();

    // Validate deadline range.

    if (
        deadlineFrom.value &&
        deadlineTo.value &&
        deadlineFrom.value > deadlineTo.value
    ) {

        showMessage(
            "The starting deadline cannot be later than the ending deadline."
        );

        return;

    }

    loadJobs(1);

});


// Clear all filters.

clearFiltersButton.addEventListener("click", () => {

    searchForm.reset();

    loadJobs(1);

});


// Browse Jobs navigation.

browseJobsButton.addEventListener("click", () => {

    loadJobs(1);

});


// Saved Jobs navigation.

savedJobsButton.addEventListener("click", () => {

    loadSavedJobsView();

});


// Previous page.

previousButton.addEventListener("click", () => {

    if (currentPage > 1) {

        loadJobs(currentPage - 1);

    }

});


// Next page.

nextButton.addEventListener("click", () => {

    if (hasMore) {

        loadJobs(currentPage + 1);

    }

});


// Bookmark buttons.
//
// Event delegation is used because job cards are
// dynamically generated.

jobsList.addEventListener("click", event => {

    const button = event.target.closest(
        "button[data-action][data-job-id]"
    );

    if (!button || !jobsList.contains(button)) {
        return;
    }

    changeSavedJob(button);

});


// ============================================================
// INITIALIZATION
// ============================================================

async function initializeJobsPage() {

    // Read a keyword supplied by a recommendation card.
    // Example: /jobs?q=Backend%20Developer%20Intern

    const initialKeyword =
        new URLSearchParams(window.location.search).get("q");

    if (initialKeyword) {

        keywordFilter.value =
            initialKeyword.slice(0, 100);

    }

    await loadSkills();

    await loadJobs(1);

}

initializeJobsPage();
