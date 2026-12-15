"use strict";

(() => {

    // ============================================================
    // CONFIGURATION
    // ============================================================

    const API_ENDPOINT =
        "/api/v1/candidate/recommendations";


    // ============================================================
    // DOM ELEMENTS
    // ============================================================

    const messageElement =
        document.getElementById("recommendation-message");

    const profilePanel =
        document.getElementById("recommendation-profile-panel");

    const profileSummary =
        document.getElementById("recommendation-profile-summary");

    const profileMissing =
        document.getElementById("recommendation-profile-missing");

    const loadingElement =
        document.getElementById("recommendations-loading");

    const emptyElement =
        document.getElementById("recommendations-empty");

    const listElement =
        document.getElementById("recommendations-list");

    const refreshButton =
        document.getElementById("refresh-recommendations");


    // Prevent overlapping API requests.

    let requestInProgress = false;


    // ============================================================
    // GET SUPABASE ACCESS TOKEN
    // ============================================================

    function getAccessToken() {

        try {

            const entry = Object.entries(localStorage).find(
                ([key]) =>
                    key.startsWith("sb-") &&
                    key.endsWith("-auth-token")
            );


            if (!entry) {
                return null;
            }


            const session = JSON.parse(entry[1]);


            return (
                session.access_token ||
                session.currentSession?.access_token ||
                null
            );


        } catch (error) {

            console.error(
                "Unable to read the Supabase session:",
                error
            );

            return null;

        }

    }


    // ============================================================
    // READ JSON RESPONSE
    // ============================================================

    async function readJSON(response) {

        const text = await response.text();


        if (!text) {
            return {};
        }


        try {

            return JSON.parse(text);

        } catch {

            throw new Error(
                "The server returned an unreadable response."
            );

        }

    }


    // ============================================================
    // CREATE HTML ELEMENT
    // ============================================================

    function createElement(tag, className, text) {

        const element = document.createElement(tag);


        if (className) {
            element.className = className;
        }


        if (text !== undefined && text !== null) {

            element.textContent = String(text);

        }


        return element;

    }


    // ============================================================
    // GLOBAL MESSAGE
    // ============================================================

    function showMessage(
        message,
        type = "info",
        includeSignIn = false
    ) {

        messageElement.replaceChildren(
            document.createTextNode(message)
        );


        if (includeSignIn) {

            const link = createElement(
                "a",
                "",
                "Sign in"
            );

            link.href = "/login";

            messageElement.append(
                document.createTextNode(" "),
                link
            );

        }


        messageElement.className =
            `recommendation-message ${type}`;

        messageElement.hidden = false;

    }


    function clearMessage() {

        messageElement.replaceChildren();

        messageElement.className =
            "recommendation-message";

        messageElement.hidden = true;

    }


    // ============================================================
    // FORMAT DATE
    // ============================================================

    function formatDate(value) {

        if (!value) {
            return "Not specified";
        }


        const date = new Date(value);


        if (Number.isNaN(date.getTime())) {
            return "Not specified";
        }


        return new Intl.DateTimeFormat(undefined, {

            dateStyle: "medium"

        }).format(date);

    }


    // ============================================================
    // FORMAT ENUM VALUES
    // ============================================================

    function formatChoice(value) {

        if (!value) {
            return "";
        }


        return value

            .split("_")

            .map(word =>
                word.charAt(0).toUpperCase() + word.slice(1)
            )

            .join(" ");

    }


    // ============================================================
    // RENDER PROFILE COMPLETENESS
    // ============================================================

    function renderProfileSummary(profile = {}) {

        const missing = Array.isArray(
            profile.missing_information
        )
            ? profile.missing_information
            : [];


        const parts = [

            `${Number(profile.skill_count || 0)} profile skill(s)`,

            profile.has_department
                ? "department added"
                : "department not added",

            profile.has_graduation_year
                ? "graduation year added"
                : "graduation year not added",

            `${Number(profile.previous_application_count || 0)} previous application(s)`

        ];


        profileSummary.textContent =
            parts.join(" · ");


        profileMissing.replaceChildren();


        missing.forEach(item => {

            profileMissing.appendChild(

                createElement(
                    "li",
                    "",
                    item
                )

            );

        });


        profilePanel.hidden = missing.length === 0;

    }


    // ============================================================
    // CREATE MATCH PERCENTAGE DISPLAY
    // ============================================================

    function createMatchBadge(value) {

        const percentage = Math.max(
            0,
            Math.min(100, Math.round(Number(value) || 0))
        );


        const wrapper = createElement(
            "div",
            "recommendation-match"
        );


        const label = createElement(
            "strong",
            "recommendation-match-label",
            `${percentage}% match`
        );


        const track = createElement(
            "div",
            "recommendation-match-track"
        );


        const fill = createElement(
            "div",
            "recommendation-match-fill"
        );


        track.setAttribute(
            "role",
            "progressbar"
        );

        track.setAttribute(
            "aria-label",
            "Job profile match"
        );

        track.setAttribute(
            "aria-valuemin",
            "0"
        );

        track.setAttribute(
            "aria-valuemax",
            "100"
        );

        track.setAttribute(
            "aria-valuenow",
            String(percentage)
        );


        fill.style.width =
            `${percentage}%`;


        track.appendChild(fill);

        wrapper.append(
            label,
            track
        );


        return wrapper;

    }


    // ============================================================
    // CREATE JOB METADATA
    // ============================================================

    function createMetadataItem(label, value) {

        if (!value) {
            return null;
        }


        return createElement(
            "span",
            "recommendation-meta-item",
            `${label}: ${value}`
        );

    }


    // ============================================================
    // CREATE RECOMMENDATION CARD
    // ============================================================

    function createRecommendationCard(job) {

        const card = createElement(
            "article",
            "recommendation-card"
        );


        // --------------------------------------------------------
        // HEADER
        // --------------------------------------------------------

        const header = createElement(
            "div",
            "recommendation-card-header"
        );


        const titleGroup = createElement(
            "div",
            "recommendation-title-group"
        );


        titleGroup.append(

            createElement(
                "h3",
                "recommendation-job-title",
                job.title || "Untitled job"
            ),

            createElement(
                "p",
                "recommendation-company",
                job.company_name || "Company unavailable"
            )

        );


        header.append(
            titleGroup,
            createMatchBadge(job.match_percentage)
        );


        card.appendChild(header);


        // --------------------------------------------------------
        // JOB METADATA
        // --------------------------------------------------------

        const location = [

            job.city,

            job.country

        ]

            .filter(Boolean)

            .join(", ");


        const metadata = createElement(
            "div",
            "recommendation-metadata"
        );


        const metadataItems = [

            createMetadataItem(
                "Department",
                job.department_name
            ),

            createMetadataItem(
                "Location",
                location
            ),

            createMetadataItem(
                "Employment",
                formatChoice(job.employment_type)
            ),

            createMetadataItem(
                "Workplace",
                formatChoice(job.workplace_type)
            ),

            createMetadataItem(
                "Apply by",
                formatDate(job.application_deadline)
            )

        ];


        metadataItems

            .filter(Boolean)

            .forEach(item => metadata.appendChild(item));


        card.appendChild(metadata);


        // --------------------------------------------------------
        // REQUIRED SKILLS
        // --------------------------------------------------------

        const requiredSkills = Array.isArray(job.required_skills)

            ? job.required_skills

            : [];


        const matchedSkills = new Set(

            Array.isArray(job.matched_skills)

                ? job.matched_skills

                : []

        );


        if (requiredSkills.length > 0) {

            card.appendChild(

                createElement(
                    "h4",
                    "recommendation-subheading",
                    "Required skills"
                )

            );


            const skillList = createElement(
                "div",
                "recommendation-skills"
            );


            requiredSkills.forEach(name => {

                skillList.appendChild(

                    createElement(

                        "span",

                        matchedSkills.has(name)
                            ? "recommendation-skill matched"
                            : "recommendation-skill",

                        name

                    )

                );

            });


            card.appendChild(skillList);

        }


        // --------------------------------------------------------
        // MATCH EXPLANATIONS
        // --------------------------------------------------------

        card.appendChild(

            createElement(

                "h4",

                "recommendation-subheading",

                "Why this job matches your profile"

            )

        );


        const reasons = Array.isArray(job.reasons)

            ? job.reasons

            : [];


        const reasonList = createElement(
            "ul",
            "recommendation-reasons"
        );


        reasons.forEach(reason => {

            reasonList.appendChild(

                createElement(
                    "li",
                    "",
                    reason
                )

            );

        });


        card.appendChild(reasonList);


        // --------------------------------------------------------
        // JOB DESCRIPTION
        // --------------------------------------------------------

        if (job.description) {

            card.appendChild(

                createElement(

                    "p",

                    "recommendation-description",

                    job.description

                )

            );

        }


        // --------------------------------------------------------
        // BROWSE JOB LINK
        // --------------------------------------------------------

        const actions = createElement(
            "div",
            "recommendation-card-actions"
        );


        const browseLink = createElement(

            "a",

            "recommendation-primary-link",

            "Find this job in Browse Jobs"

        );


        browseLink.href =
            `/jobs?q=${encodeURIComponent(job.title || "")}`;


        actions.appendChild(browseLink);

        card.appendChild(actions);


        return card;

    }


    // ============================================================
    // RENDER RECOMMENDATIONS
    // ============================================================

    function renderRecommendations(jobs) {

        listElement.replaceChildren();

        emptyElement.hidden = jobs.length !== 0;


        if (jobs.length === 0) {
            return;
        }


        const fragment =
            document.createDocumentFragment();


        jobs.forEach(job => {

            fragment.appendChild(
                createRecommendationCard(job)
            );

        });


        listElement.appendChild(fragment);

    }


    // ============================================================
    // RESTORE REFRESH BUTTON
    // ============================================================

    function restoreRefreshButton() {

        refreshButton.disabled = false;

        refreshButton.textContent = "Refresh";

        refreshButton.removeAttribute("aria-busy");

    }


    // ============================================================
    // LOAD RECOMMENDATIONS
    // ============================================================

    async function loadRecommendations(manual = false) {

        if (requestInProgress) {
            return;
        }


        requestInProgress = true;


        // --------------------------------------------------------
        // AUTHENTICATION
        // --------------------------------------------------------

        const token = getAccessToken();


        if (!token) {

            loadingElement.hidden = true;

            listElement.replaceChildren();

            profilePanel.hidden = true;

            showMessage(
                "Sign in to view personalized job recommendations.",
                "error",
                true
            );

            requestInProgress = false;

            restoreRefreshButton();

            return;

        }


        // --------------------------------------------------------
        // MANUAL REFRESH FEEDBACK
        // --------------------------------------------------------

        if (manual) {

            refreshButton.disabled = true;

            refreshButton.textContent = "Refreshing...";

            refreshButton.setAttribute(
                "aria-busy",
                "true"
            );

        }


        loadingElement.hidden = false;


        try {

            // ----------------------------------------------------
            // API REQUEST
            // ----------------------------------------------------

            const response = await fetch(

                API_ENDPOINT,

                {

                    method: "GET",

                    cache: "no-store",

                    headers: {

                        Authorization: `Bearer ${token}`,

                        Accept: "application/json"

                    }

                }

            );


            const result = await readJSON(response);


            // ----------------------------------------------------
            // AUTHENTICATION FAILURE
            // ----------------------------------------------------

            if (response.status === 401) {

                listElement.replaceChildren();

                profilePanel.hidden = true;

                showMessage(
                    "Your session has expired. Sign in again to continue.",
                    "error",
                    true
                );

                return;

            }


            // ----------------------------------------------------
            // OTHER API ERRORS
            // ----------------------------------------------------

            if (!response.ok) {

                throw new Error(

                    result.error ||
                    `Unable to load recommendations (HTTP ${response.status}).`

                );

            }


            // ----------------------------------------------------
            // VALIDATE RESPONSE FORMAT
            // ----------------------------------------------------

            if (!Array.isArray(result.data)) {

                throw new Error(
                    "The recommendation response has an invalid data format."
                );

            }


            // ----------------------------------------------------
            // RENDER DATA
            // ----------------------------------------------------

            renderProfileSummary(
                result.profile || {}
            );


            renderRecommendations(result.data);


            clearMessage();


        } catch (error) {

            console.error(
                "Unable to load job recommendations:",
                error
            );


            showMessage(

                error.message ||
                "Unable to load job recommendations.",

                "error"

            );

        } finally {

            loadingElement.hidden = true;

            requestInProgress = false;

            restoreRefreshButton();

        }

    }


    // ============================================================
    // REFRESH BUTTON
    // ============================================================

    refreshButton.addEventListener(
        "click",
        () => loadRecommendations(true)
    );


    // ============================================================
    // INITIALIZATION
    // ============================================================

    loadRecommendations(false);

})();