"use strict";

(() => {

    const API_ENDPOINT = "/api/v1/candidate/applications";

    const messageElement = document.getElementById("tracker-message");
    const loadingElement = document.getElementById("applications-loading");
    const emptyElement = document.getElementById("applications-empty");
    const listElement = document.getElementById("applications-list");
    const refreshButton = document.getElementById("refresh-applications");


    // ------------------------------------------------------------
    // APPLICATION STATUS LABELS
    // ------------------------------------------------------------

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


    // ------------------------------------------------------------
    // STATUS CHANGE SOURCE LABELS
    // ------------------------------------------------------------

    const SOURCE_LABELS = {

        candidate: "Candidate",

        recruiter: "Recruiter",

        admin: "Administrator",

        system: "System"

    };


    // ------------------------------------------------------------
    // GET SUPABASE ACCESS TOKEN
    // ------------------------------------------------------------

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


    // ------------------------------------------------------------
    // DISPLAY STATUS MESSAGE
    // ------------------------------------------------------------

    function setMessage(message, type = "info", link) {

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

        messageElement.className = `status-message ${type}`;

        messageElement.hidden = false;
    }


    // ------------------------------------------------------------
    // CLEAR STATUS MESSAGE
    // ------------------------------------------------------------

    function clearMessage() {

        messageElement.replaceChildren();

        messageElement.className = "status-message";

        messageElement.hidden = true;
    }


    // ------------------------------------------------------------
    // FORMAT APPLICATION STATUS
    // ------------------------------------------------------------

    function getStatusLabel(status) {

        if (!status) {
            return "Unknown status";
        }

        return (
            STATUS_LABELS[status] ||
            status.replaceAll("_", " ")
        );
    }


    // ------------------------------------------------------------
    // FORMAT DATE
    // ------------------------------------------------------------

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


    // ------------------------------------------------------------
    // FORMAT ENUM VALUES
    // ------------------------------------------------------------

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


    // ------------------------------------------------------------
    // CREATE HTML ELEMENT SAFELY
    // ------------------------------------------------------------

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


    // ------------------------------------------------------------
    // CREATE CURRENT STATUS BADGE
    // ------------------------------------------------------------

    function createStatusBadge(status) {

        const badge = createElement(

            "span",

            "application-status-badge",

            getStatusLabel(status)

        );

        badge.dataset.status = status || "unknown";

        return badge;
    }


    // ------------------------------------------------------------
    // CREATE ONE TIMELINE EVENT
    // ------------------------------------------------------------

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


        heading.append(
            status,
            time
        );

        content.appendChild(heading);


        // Explain the status transition.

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


        // Display who or what recorded the change.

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


        item.append(
            marker,
            content
        );

        return item;
    }


    // ------------------------------------------------------------
    // CREATE ONE APPLICATION CARD
    // ------------------------------------------------------------

    function createApplicationCard(application) {

        const card = createElement(
            "article",
            "application-card"
        );


        // --------------------------------------------------------
        // APPLICATION HEADER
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
        // STATUS TIMELINE HEADING
        // --------------------------------------------------------

        const timelineHeading = createElement(

            "h4",

            "timeline-heading",

            "Status timeline"

        );

        card.appendChild(timelineHeading);


        // --------------------------------------------------------
        // STATUS HISTORY
        // --------------------------------------------------------

        const history = Array.isArray(application.history)

            ? application.history

            : [];


        if (history.length === 0) {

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

            history.forEach((event) => {

                timeline.appendChild(
                    createTimelineEvent(event)
                );

            });

            card.appendChild(timeline);
        }


        return card;
    }


    // ------------------------------------------------------------
    // LOAD APPLICATIONS FROM BACKEND
    // ------------------------------------------------------------

    async function loadApplications() {

        const token = getAccessToken();


        // Reset the page before loading.

        listElement.replaceChildren();

        emptyElement.hidden = true;

        loadingElement.hidden = false;

        refreshButton.disabled = true;

        clearMessage();


        // --------------------------------------------------------
        // CHECK AUTHENTICATION
        // --------------------------------------------------------

        if (!token) {

            loadingElement.hidden = true;

            setMessage(

                "Sign in to view your applications.",

                "info",

                {
                    href: "/login",
                    text: "Sign in"
                }

            );

            refreshButton.disabled = false;

            return;
        }


        // --------------------------------------------------------
        // SEND API REQUEST
        // --------------------------------------------------------

        try {

            const response = await fetch(

                API_ENDPOINT,

                {

                    method: "GET",

                    headers: {

                        Authorization: `Bearer ${token}`,

                        Accept: "application/json"

                    }

                }

            );


            // Read response body.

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
            // HANDLE UNAUTHORIZED SESSION
            // ----------------------------------------------------

            if (response.status === 401) {

                setMessage(

                    "Your session is missing or has expired. Sign in again to view your applications.",

                    "error",

                    {
                        href: "/login",
                        text: "Sign in"
                    }

                );

                return;
            }


            // ----------------------------------------------------
            // HANDLE OTHER API ERRORS
            // ----------------------------------------------------

            if (!response.ok) {

                throw new Error(

                    result.error ||
                    "Unable to load your applications."

                );

            }


            // ----------------------------------------------------
            // EXTRACT APPLICATION ARRAY
            // ----------------------------------------------------

            const applications = Array.isArray(result.data)

                ? result.data

                : [];


            // ----------------------------------------------------
            // HANDLE EMPTY APPLICATION LIST
            // ----------------------------------------------------

            if (applications.length === 0) {

                emptyElement.hidden = false;

                return;
            }


            // ----------------------------------------------------
            // RENDER APPLICATION CARDS
            // ----------------------------------------------------

            applications.forEach((application) => {

                listElement.appendChild(

                    createApplicationCard(application)

                );

            });

        } catch (error) {

            console.error(

                "Unable to load candidate applications:",

                error

            );

            setMessage(

                error.message ||
                "Unable to load your applications.",

                "error"

            );

        } finally {

            loadingElement.hidden = true;

            refreshButton.disabled = false;

        }
    }


    // ------------------------------------------------------------
    // REFRESH BUTTON
    // ------------------------------------------------------------

    refreshButton.addEventListener(
        "click",
        loadApplications
    );


    // ------------------------------------------------------------
    // INITIAL PAGE LOAD
    // ------------------------------------------------------------

    loadApplications();

})();