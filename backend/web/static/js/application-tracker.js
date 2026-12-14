"use strict";

(() => {

    // ============================================================
    // CONFIGURATION
    // ============================================================

    const API_ENDPOINT = "/api/v1/candidate/applications";

    const POLL_INTERVAL_MS = 15_000;


    // ============================================================
    // DOM ELEMENTS
    // ============================================================

    const messageElement =
        document.getElementById("tracker-message");

    const liveStatusElement =
        document.getElementById("tracker-live-status");

    const loadingElement =
        document.getElementById("applications-loading");

    const emptyElement =
        document.getElementById("applications-empty");

    const listElement =
        document.getElementById("applications-list");

    const refreshButton =
        document.getElementById("refresh-applications");


    // Stop rather than silently running with incomplete markup.

    const requiredElements = [
        messageElement,
        liveStatusElement,
        loadingElement,
        emptyElement,
        listElement,
        refreshButton
    ];

    if (requiredElements.some((element) => !element)) {

        console.error(
            "Application tracker initialization failed: one or more required HTML elements are missing."
        );

        return;
    }


    // ============================================================
    // APPLICATION STATUS LABELS
    // ============================================================

    const STATUS_LABELS = {

        submitted: "Submitted",

        under_review: "Under Review",

        shortlisted: "Shortlisted",

        interview: "Interview",

        offered: "Offer",

        hired: "Hired",

        rejected: "Rejected",

        withdrawn: "Withdrawn"

    };


    // ============================================================
    // STATUS CHANGE SOURCES
    // ============================================================

    const SOURCE_LABELS = {

        candidate: "Candidate",

        recruiter: "Recruiter",

        admin: "Administrator",

        system: "System"

    };


    // ============================================================
    // APPLICATION STATE
    // ============================================================

    let requestInProgress = false;

    let hasLoadedSuccessfully = false;

    let lastRenderedSnapshot = null;


    // ============================================================
    // GET SUPABASE ACCESS TOKEN
    // ============================================================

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
                "Unable to read the authentication session:",
                error
            );

            return null;

        }

    }


    // ============================================================
    // DISPLAY GLOBAL MESSAGE
    // ============================================================

    function setMessage(message, type = "info", link = null) {

        messageElement.replaceChildren(
            document.createTextNode(message)
        );


        if (link) {

            messageElement.appendChild(
                document.createTextNode(" ")
            );


            const anchor = document.createElement("a");

            anchor.href = link.href;

            anchor.textContent = link.text;

            messageElement.appendChild(anchor);

        }


        messageElement.className =
            `status-message ${type}`;

        messageElement.hidden = false;

    }


    function clearMessage() {

        messageElement.replaceChildren();

        messageElement.className = "status-message";

        messageElement.hidden = true;

    }


    // ============================================================
    // LIVE UPDATE STATUS
    // ============================================================

    function setLiveStatus(message, state = "connected") {

        liveStatusElement.textContent = message;

        liveStatusElement.dataset.state = state;

    }


    // ============================================================
    // FORMAT STATUS LABEL
    // ============================================================

    function getStatusLabel(status) {

        if (!status) {
            return "Unknown status";
        }


        return (
            STATUS_LABELS[status] ||
            status.replaceAll("_", " ")
        );

    }


    // ============================================================
    // FORMAT DATE
    // ============================================================

    function formatDate(value) {

        if (!value) {
            return "Date unavailable";
        }


        const date = new Date(value);


        if (Number.isNaN(date.getTime())) {
            return "Date unavailable";
        }


        return new Intl.DateTimeFormat(undefined, {

            dateStyle: "medium",

            timeStyle: "short"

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

            .map(
                (word) =>
                    word.charAt(0).toUpperCase() +
                    word.slice(1)
            )

            .join(" ");

    }


    // ============================================================
    // CREATE HTML ELEMENT
    // ============================================================

    function createElement(tagName, className, text) {

        const element = document.createElement(tagName);


        if (className) {
            element.className = className;
        }


        if (text !== undefined && text !== null) {

            element.textContent = String(text);

        }


        return element;

    }


    // ============================================================
    // CREATE STATUS BADGE
    // ============================================================

    function createStatusBadge(status) {

        const badge = createElement(

            "span",

            "application-status-badge",

            getStatusLabel(status)

        );


        badge.dataset.status = status || "unknown";


        return badge;

    }


    // ============================================================
    // CREATE TIMELINE EVENT
    // ============================================================

    function createTimelineEvent(event) {

        const item = createElement(
            "li",
            "timeline-event"
        );


        const marker = createElement(
            "span",
            "timeline-marker"
        );

        marker.setAttribute(
            "aria-hidden",
            "true"
        );


        const content = createElement(
            "div",
            "timeline-event-content"
        );


        const heading = createElement(
            "div",
            "timeline-event-heading"
        );


        const status = createElement(

            "strong",

            "timeline-status",

            getStatusLabel(event.new_status)

        );


        const time = createElement(

            "time",

            "timeline-date",

            formatDate(event.changed_at)

        );


        if (event.changed_at) {
            time.dateTime = event.changed_at;
        }


        heading.append(status, time);

        content.appendChild(heading);


        // Display the previous status when available.

        if (event.previous_status) {

            content.appendChild(

                createElement(

                    "p",

                    "timeline-transition",

                    `Changed from ${getStatusLabel(event.previous_status)}.`

                )

            );

        } else {

            content.appendChild(

                createElement(

                    "p",

                    "timeline-transition",

                    "Initial application status."

                )

            );

        }


        // Show who or what recorded the update.

        if (
            event.change_source &&
            SOURCE_LABELS[event.change_source]
        ) {

            content.appendChild(

                createElement(

                    "p",

                    "timeline-source",

                    `Recorded by ${SOURCE_LABELS[event.change_source]}`

                )

            );

        }


        item.append(marker, content);


        return item;

    }


    // ============================================================
    // CREATE APPLICATION CARD
    // ============================================================

    function createApplicationCard(application) {

        const card = createElement(
            "article",
            "application-card"
        );


        // --------------------------------------------------------
        // HEADER
        // --------------------------------------------------------

        const header = createElement(
            "div",
            "application-card-header"
        );


        const titleGroup = createElement(
            "div",
            "application-title-group"
        );


        titleGroup.appendChild(

            createElement(

                "h3",

                "application-job-title",

                application.job_title || "Untitled job"

            )

        );


        titleGroup.appendChild(

            createElement(

                "p",

                "application-company",

                application.company_name || "Company unavailable"

            )

        );


        header.append(

            titleGroup,

            createStatusBadge(application.status)

        );


        card.appendChild(header);


        // --------------------------------------------------------
        // JOB METADATA
        // --------------------------------------------------------

        const location = [

            application.city,

            application.country

        ]

            .filter(
                (part) => Boolean(part && part.trim())
            )

            .join(", ");


        const metadata = createElement(
            "div",
            "application-metadata"
        );


        if (location) {

            metadata.appendChild(

                createElement(

                    "span",

                    "application-meta-item",

                    location

                )

            );

        }


        if (application.employment_type) {

            metadata.appendChild(

                createElement(

                    "span",

                    "application-meta-item",

                    formatChoice(application.employment_type)

                )

            );

        }


        if (application.workplace_type) {

            metadata.appendChild(

                createElement(

                    "span",

                    "application-meta-item",

                    formatChoice(application.workplace_type)

                )

            );

        }


        metadata.appendChild(

            createElement(

                "span",

                "application-meta-item",

                `Submitted ${formatDate(application.submitted_at)}`

            )

        );


        card.appendChild(metadata);


        // --------------------------------------------------------
        // TIMELINE HEADING
        // --------------------------------------------------------

        card.appendChild(

            createElement(

                "h4",

                "timeline-heading",

                "Status timeline"

            )

        );


        // --------------------------------------------------------
        // STATUS HISTORY
        // --------------------------------------------------------

        const history = Array.isArray(application.history)

            ? application.history

            : [];


        // Remove repeated copies of the same history record ID.
        // Distinct database records are preserved.

        const uniqueHistory = [];

        const seenHistoryIDs = new Set();


        for (const event of history) {

            if (event.id) {

                if (seenHistoryIDs.has(event.id)) {
                    continue;
                }

                seenHistoryIDs.add(event.id);

            }

            uniqueHistory.push(event);

        }


        // Ensure chronological order: oldest first.

        uniqueHistory.sort((a, b) => {

            const first = Date.parse(a.changed_at || "");

            const second = Date.parse(b.changed_at || "");

            const firstTime = Number.isNaN(first) ? 0 : first;

            const secondTime = Number.isNaN(second) ? 0 : second;

            return firstTime - secondTime;

        });


        if (uniqueHistory.length === 0) {

            card.appendChild(

                createElement(

                    "p",

                    "timeline-empty",

                    "No status-history records are available for this application yet."

                )

            );

        } else {

            const timeline = createElement(
                "ol",
                "status-timeline"
            );


            uniqueHistory.forEach((event) => {

                timeline.appendChild(
                    createTimelineEvent(event)
                );

            });


            card.appendChild(timeline);

        }


        return card;

    }


    // ============================================================
    // RENDER APPLICATIONS
    // ============================================================

    function renderApplications(applications) {

        const snapshot = JSON.stringify(applications);


        // No changes: retain the existing DOM.

        if (snapshot === lastRenderedSnapshot) {
            return false;
        }


        lastRenderedSnapshot = snapshot;

        listElement.replaceChildren();


        // Empty state.

        if (applications.length === 0) {

            emptyElement.hidden = false;

            return true;

        }


        emptyElement.hidden = true;


        // Build all cards before inserting them.

        const fragment = document.createDocumentFragment();


        applications.forEach((application) => {

            fragment.appendChild(
                createApplicationCard(application)
            );

        });


        listElement.appendChild(fragment);


        return true;

    }


    // ============================================================
    // HANDLE AUTHENTICATION FAILURE
    // ============================================================

    function handleAuthenticationFailure() {

        listElement.replaceChildren();

        emptyElement.hidden = true;

        lastRenderedSnapshot = null;


        setMessage(

            "Your session is missing or has expired. Sign in again to view your applications.",

            "error",

            {
                href: "/login",
                text: "Sign in"
            }

        );


        setLiveStatus(
            "Automatic updates paused: sign-in required.",
            "error"
        );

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
    // LOAD APPLICATIONS
    // ============================================================

    async function loadApplications({ manual = false } = {}) {

        // Prevent overlapping requests.

        if (requestInProgress) {
            return;
        }


        requestInProgress = true;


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


            setLiveStatus(
                "Refreshing application history...",
                "connecting"
            );

        }


        const token = getAccessToken();


        // --------------------------------------------------------
        // CHECK AUTHENTICATION
        // --------------------------------------------------------

        if (!token) {

            loadingElement.hidden = true;

            handleAuthenticationFailure();

            requestInProgress = false;

            restoreRefreshButton();

            return;

        }


        // Only show the page loading indicator before the first
        // successful response. Do not hide existing data during polling.

        if (!hasLoadedSuccessfully) {

            loadingElement.hidden = false;

        }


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


            // ----------------------------------------------------
            // READ RESPONSE
            // ----------------------------------------------------

            const responseText = await response.text();

            let result = {};


            if (responseText) {

                try {

                    result = JSON.parse(responseText);

                } catch {

                    throw new Error(
                        "The server returned an unreadable response."
                    );

                }

            }


            // ----------------------------------------------------
            // HANDLE UNAUTHORIZED REQUEST
            // ----------------------------------------------------

            if (response.status === 401) {

                handleAuthenticationFailure();

                return;

            }


            // ----------------------------------------------------
            // HANDLE OTHER ERRORS
            // ----------------------------------------------------

            if (!response.ok) {

                throw new Error(

                    result.error ||
                    `Unable to load applications (HTTP ${response.status}).`

                );

            }


            // ----------------------------------------------------
            // VALIDATE RESPONSE STRUCTURE
            // ----------------------------------------------------

            if (!Array.isArray(result.data)) {

                throw new Error(
                    "The server response did not contain an application data array."
                );

            }


            // ----------------------------------------------------
            // RENDER UPDATED APPLICATIONS
            // ----------------------------------------------------

            const dataChanged = renderApplications(result.data);

            hasLoadedSuccessfully = true;

            clearMessage();


            // ----------------------------------------------------
            // DISPLAY LAST-CHECKED INFORMATION
            // ----------------------------------------------------

            const checkedTime = formatDate(
                new Date().toISOString()
            );


            if (manual && dataChanged) {

                setLiveStatus(
                    `Application history updated · Last checked ${checkedTime}`,
                    "connected"
                );

            } else {

                setLiveStatus(
                    `Up to date · Last checked ${checkedTime}`,
                    "connected"
                );

            }


        } catch (error) {

            console.error(
                "Unable to load candidate applications:",
                error
            );


            if (!hasLoadedSuccessfully || manual) {

                setMessage(
                    error.message || "Unable to load your applications.",
                    "error"
                );

            }


            setLiveStatus(
                "Unable to refresh right now. Automatic retry is enabled.",
                "error"
            );


        } finally {

            loadingElement.hidden = true;

            requestInProgress = false;

            restoreRefreshButton();

        }

    }


    // ============================================================
    // SINGLE REFRESH BUTTON EVENT LISTENER
    // ============================================================

    refreshButton.addEventListener("click", () => {

        loadApplications({
            manual: true
        });

    });


    // ============================================================
    // AUTOMATIC POLLING
    // ============================================================

    const pollingTimer = window.setInterval(() => {

        if (document.visibilityState === "visible") {

            loadApplications({
                manual: false
            });

        }

    }, POLL_INTERVAL_MS);


    // ============================================================
    // REFRESH WHEN TAB BECOMES VISIBLE
    // ============================================================

    document.addEventListener("visibilitychange", () => {

        if (document.visibilityState === "visible") {

            loadApplications({
                manual: false
            });

        }

    });


    // ============================================================
    // RETRY WHEN NETWORK RETURNS
    // ============================================================

    window.addEventListener("online", () => {

        loadApplications({
            manual: false
        });

    });


    // ============================================================
    // CLEANUP
    // ============================================================

    window.addEventListener("beforeunload", () => {

        window.clearInterval(pollingTimer);

    });


    // ============================================================
    // INITIAL LOAD
    // ============================================================

    setLiveStatus(
        "Connecting to application updates...",
        "connecting"
    );


    loadApplications({
        manual: false
    });

})();