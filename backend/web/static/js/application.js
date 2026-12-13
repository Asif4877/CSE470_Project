
"use strict";

// ============================================================
// APPLICATION FORM ELEMENTS
// ============================================================

const applicationDialog =
    document.getElementById("application-dialog");

const applicationForm =
    document.getElementById("application-form");

const applicationJobID =
    document.getElementById("application-job-id");

const applicationTitle =
    document.getElementById("application-dialog-title");

const applicationCompany =
    document.getElementById("application-job-company");

const applicationMessage =
    document.getElementById("application-message");

const applicationResume =
    document.getElementById("application-resume");

const applicationQuestions =
    document.getElementById("application-questions");

const applicationCoverLetter =
    document.getElementById("application-cover-letter");

const applicationSubmit =
    document.getElementById("submit-application");

const applicationClose =
    document.getElementById("close-application-dialog");

const applicationCancel =
    document.getElementById("cancel-application");

const applicationJobsList =
    document.getElementById("jobs-list");


// ============================================================
// APPLICATION STATE
// ============================================================

let activeApplicationQuestions = [];

let activeApplicationJobID = "";


// ============================================================
// AUTHENTICATION
// ============================================================

// Reuse the session created by the existing auth.js.
// Do not create another Supabase client.

function getApplicationAccessToken() {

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

        return session.access_token || null;

    } catch (error) {

        console.error(
            "Unable to read application authentication session:",
            error
        );

        return null;

    }

}


// ============================================================
// GENERAL HELPERS
// ============================================================

async function readApplicationJSON(response) {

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


function setApplicationMessage(message, type = "info") {

    applicationMessage.textContent = message;

    applicationMessage.className =
        `application-message ${type}`;

}


function getResponseArray(result) {

    // Support common response structures used by the API.

    if (Array.isArray(result.data)) {
        return result.data;
    }

    if (Array.isArray(result.resumes)) {
        return result.resumes;
    }

    if (Array.isArray(result.questions)) {
        return result.questions;
    }

    if (Array.isArray(result.data?.resumes)) {
        return result.data.resumes;
    }

    if (Array.isArray(result.data?.questions)) {
        return result.data.questions;
    }

    return [];

}


function createOption(value, text) {

    const option = document.createElement("option");

    option.value = value;

    option.textContent = text;

    return option;

}


// ============================================================
// LOAD CANDIDATE RÉSUMÉS
// ============================================================

async function loadApplicationResumes(token) {

    applicationResume.replaceChildren();

    applicationResume.appendChild(
        createOption("", "Loading your résumés...")
    );

    const response = await fetch(
        "/api/v1/candidate/resumes",
        {
            method: "GET",

            headers: {
                Authorization: `Bearer ${token}`
            }
        }
    );

    const result = await readApplicationJSON(response);

    if (!response.ok) {

        throw new Error(
            result.error ||
            "Unable to retrieve your résumés."
        );

    }

    const allResumes = getResponseArray(result);

    // Never offer archived résumés for a new application.

    const resumes = allResumes.filter(resume => {

        return (
            resume.archived_at == null &&
            resume.archived !== true
        );

    });

    applicationResume.replaceChildren();

    if (resumes.length === 0) {

        applicationResume.appendChild(
            createOption("", "No active résumé available")
        );

        applicationResume.value = "";

        return false;

    }

    applicationResume.appendChild(
        createOption("", "Select a résumé")
    );


    resumes.forEach(resume => {

        const resumeID = resume.id || resume.resume_id;

        if (!resumeID) {
            return;
        }

        const filename =
            resume.original_filename ||
            resume.filename ||
            resume.name ||
            "Uploaded résumé";

        const defaultLabel = resume.is_default
            ? " (Default)"
            : "";

        const option = createOption(
            resumeID,
            filename + defaultLabel
        );

        applicationResume.appendChild(option);

    });


    // Select the default résumé automatically, if available.

    const defaultResume = resumes.find(
        resume => resume.is_default === true
    );

    if (defaultResume) {

        applicationResume.value =
            defaultResume.id || defaultResume.resume_id;

    } else {

        const firstResume = applicationResume.options[1];

        if (firstResume) {
            applicationResume.value = firstResume.value;
        }

    }

    return applicationResume.value !== "";

}


// ============================================================
// LOAD SCREENING QUESTIONS
// ============================================================

async function loadApplicationQuestions(jobID) {

    applicationQuestions.replaceChildren();

    const loading = document.createElement("p");

    loading.textContent = "Loading screening questions...";

    applicationQuestions.appendChild(loading);


    const response = await fetch(
        `/api/v1/jobs/${encodeURIComponent(jobID)}/screening-questions`
    );

    const result = await readApplicationJSON(response);

    if (!response.ok) {

        throw new Error(
            result.error ||
            "Unable to retrieve screening questions."
        );

    }

    activeApplicationQuestions = getResponseArray(result);

    applicationQuestions.replaceChildren();


    if (activeApplicationQuestions.length === 0) {

        const emptyMessage = document.createElement("p");

        emptyMessage.className = "no-screening-questions";

        emptyMessage.textContent =
            "This job does not currently have any screening questions.";

        applicationQuestions.appendChild(emptyMessage);

        return;

    }


    activeApplicationQuestions.forEach(question => {

        const questionElement = createScreeningQuestion(question);

        applicationQuestions.appendChild(questionElement);

    });

}


// ============================================================
// CREATE SCREENING QUESTION
// ============================================================

function createScreeningQuestion(question) {

    const wrapper = document.createElement("fieldset");

    wrapper.className = "screening-question";

    wrapper.dataset.questionId = question.id;

    wrapper.dataset.questionType = question.question_type;


    // Question heading.

    const legend = document.createElement("legend");

    legend.textContent = question.is_required
        ? `${question.question_text} *`
        : question.question_text;

    wrapper.appendChild(legend);


    const type = question.question_type;

    const isRequired = question.is_required === true;


    // --------------------------------------------------------
    // Short text
    // --------------------------------------------------------

    if (type === "short_text") {

        const input = document.createElement("input");

        input.type = "text";

        input.maxLength = 2000;

        input.required = isRequired;

        input.dataset.answerControl = "true";

        input.placeholder = "Enter your answer";

        wrapper.appendChild(input);

    }


    // --------------------------------------------------------
    // Long text
    // --------------------------------------------------------

    else if (type === "long_text") {

        const textarea = document.createElement("textarea");

        textarea.rows = 4;

        textarea.maxLength = 10000;

        textarea.required = isRequired;

        textarea.dataset.answerControl = "true";

        textarea.placeholder = "Write your answer";

        wrapper.appendChild(textarea);

    }


    // --------------------------------------------------------
    // Yes / No
    // --------------------------------------------------------

    else if (type === "yes_no") {

        const select = document.createElement("select");

        select.required = isRequired;

        select.dataset.answerControl = "true";

        select.appendChild(
            createOption("", "Select an answer")
        );

        select.appendChild(
            createOption("yes", "Yes")
        );

        select.appendChild(
            createOption("no", "No")
        );

        wrapper.appendChild(select);

    }


    // --------------------------------------------------------
    // Single choice
    // --------------------------------------------------------

    else if (type === "single_choice") {

        const select = document.createElement("select");

        select.required = isRequired;

        select.dataset.answerControl = "true";

        select.appendChild(
            createOption("", "Select an option")
        );

        const options = Array.isArray(question.options)
            ? question.options
            : [];

        options.forEach(value => {

            select.appendChild(
                createOption(value, value)
            );

        });

        wrapper.appendChild(select);

    }


    // --------------------------------------------------------
    // Multiple choice
    // --------------------------------------------------------

    else if (type === "multiple_choice") {

        const options = Array.isArray(question.options)
            ? question.options
            : [];

        const choiceContainer = document.createElement("div");

        choiceContainer.className = "multiple-choice-options";

        options.forEach((value, index) => {

            const label = document.createElement("label");

            label.className = "multiple-choice-option";

            const checkbox = document.createElement("input");

            checkbox.type = "checkbox";

            checkbox.value = value;

            checkbox.dataset.answerControl = "true";

            const text = document.createElement("span");

            text.textContent = value;

            label.append(
                checkbox,
                text
            );

            choiceContainer.appendChild(label);

        });

        const hint = document.createElement("small");

        hint.textContent = isRequired
            ? "Select at least one option."
            : "You may select multiple options.";

        wrapper.append(
            choiceContainer,
            hint
        );

    }


    // --------------------------------------------------------
    // Number
    // --------------------------------------------------------

    else if (type === "number") {

        const input = document.createElement("input");

        input.type = "number";

        input.step = "any";

        input.required = isRequired;

        input.dataset.answerControl = "true";

        input.placeholder = "Enter a number";

        wrapper.appendChild(input);

    }


    // --------------------------------------------------------
    // Unknown question type
    // --------------------------------------------------------

    else {

        const error = document.createElement("p");

        error.className = "application-error";

        error.textContent =
            "This question type is currently unsupported.";

        wrapper.appendChild(error);

    }

    return wrapper;

}


// ============================================================
// COLLECT SCREENING ANSWERS
// ============================================================

function collectApplicationAnswers() {

    const answers = [];

    for (const question of activeApplicationQuestions) {

        const questionElement = Array.from(
            applicationQuestions.querySelectorAll(
                ".screening-question"
            )
        ).find(
            element =>
                element.dataset.questionId === question.id
        );

        if (!questionElement) {
            continue;
        }

        const type = question.question_type;


        // Multiple-choice answers are JSON arrays.

        if (type === "multiple_choice") {

            const selected = Array.from(
                questionElement.querySelectorAll(
                    'input[type="checkbox"]:checked'
                )
            ).map(
                checkbox => checkbox.value
            );

            if (selected.length === 0) {

                if (question.is_required) {

                    throw new Error(
                        `Please answer: ${question.question_text}`
                    );

                }

                continue;

            }

            answers.push({
                question_id: question.id,
                answer_json: selected
            });

            continue;

        }


        // Text, number, yes/no and single-choice answers
        // use answer_text.

        const control = questionElement.querySelector(
            "[data-answer-control]"
        );

        if (!control) {
            continue;
        }

        const answer = control.value.trim();

        if (answer === "") {

            if (question.is_required) {

                throw new Error(
                    `Please answer: ${question.question_text}`
                );

            }

            continue;

        }

        answers.push({
            question_id: question.id,
            answer_text: answer
        });

    }

    return answers;

}


// ============================================================
// OPEN APPLICATION DIALOG
// ============================================================

async function openApplicationDialog(jobID, button) {

    const token = getApplicationAccessToken();

    applicationForm.reset();

    applicationForm.hidden = false;

    applicationSubmit.disabled = true;

    activeApplicationQuestions = [];

    activeApplicationJobID = jobID;

    applicationJobID.value = jobID;


    // Retrieve job details from its card.

    const card = button.closest(".job-card");

    const title = card?.querySelector(".job-title");

    const company = card?.querySelector(".job-company");

    applicationTitle.textContent = title
        ? `Apply for ${title.textContent}`
        : "Apply for Job";

    applicationCompany.textContent = company
        ? company.textContent
        : "";


    applicationResume.replaceChildren();

    applicationQuestions.replaceChildren();

    setApplicationMessage("");

    applicationDialog.showModal();


    // An unauthenticated visitor must sign in.

    if (!token) {

        applicationForm.hidden = true;

        setApplicationMessage(
            "Please sign in with your candidate account before applying.",
            "error"
        );

        const link = document.createElement("a");

        link.href = "/login";

        link.textContent = "Sign In";

        applicationMessage.appendChild(
            document.createTextNode(" ")
        );

        applicationMessage.appendChild(link);

        return;

    }


    setApplicationMessage(
        "Loading your application form...",
        "info"
    );


    try {

        // Load both data sources.

        const [resumeAvailable] = await Promise.all([
            loadApplicationResumes(token),
            loadApplicationQuestions(jobID)
        ]);

        if (activeApplicationJobID !== jobID) {
            return;
        }

        if (!resumeAvailable) {

            applicationSubmit.disabled = true;

            setApplicationMessage(
                "You do not have an active résumé. Upload a PDF résumé in your candidate profile before applying.",
                "error"
            );

            return;

        }

        applicationSubmit.disabled = false;

        setApplicationMessage(
            "Complete the application form and review your answers before submitting.",
            "info"
        );

    } catch (error) {

        console.error(
            "Unable to load application form:",
            error
        );

        applicationSubmit.disabled = true;

        setApplicationMessage(
            error.message ||
            "Unable to prepare the application form.",
            "error"
        );

    }

}


// ============================================================
// SUBMIT APPLICATION
// ============================================================

async function submitCandidateApplication(event) {

    event.preventDefault();

    if (!applicationForm.reportValidity()) {
        return;
    }

    const token = getApplicationAccessToken();

    if (!token) {

        setApplicationMessage(
            "Your session has expired. Please sign in again.",
            "error"
        );

        return;

    }


    const jobID = activeApplicationJobID;

    const resumeID = applicationResume.value;

    if (!resumeID) {

        setApplicationMessage(
            "Please select an active résumé.",
            "error"
        );

        return;

    }


    // Collect the screening-question answers.

    let answers;

    try {

        answers = collectApplicationAnswers();

    } catch (error) {

        setApplicationMessage(
            error.message,
            "error"
        );

        return;

    }


    // Construct the request body.

    const requestBody = {
        resume_id: resumeID,

        cover_letter:
            applicationCoverLetter.value.trim(),

        answers: answers
    };


    applicationSubmit.disabled = true;

    applicationSubmit.textContent = "Submitting...";

    setApplicationMessage(
        "Submitting your application...",
        "info"
    );


    try {

        const response = await fetch(
            `/api/v1/candidate/jobs/${encodeURIComponent(jobID)}/applications`,
            {
                method: "POST",

                headers: {
                    Authorization: `Bearer ${token}`,
                    "Content-Type": "application/json"
                },

                body: JSON.stringify(requestBody)
            }
        );


        const result = await readApplicationJSON(response);


        if (!response.ok) {

            const messages = {
                400: "Please check your résumé selection and screening answers.",
                401: "Your session is invalid or has expired. Please sign in again.",
                403: "Your account does not have permission to submit applications.",
                404: "This job is no longer available for applications.",
                409: "You have already applied, or this job is no longer accepting applications."
            };

            throw new Error(
                result.error ||
                messages[response.status] ||
                "Unable to submit your application."
            );

        }


        // Successful application.

        setApplicationMessage(
            result.message ||
            "Your application has been submitted successfully.",
            "success"
        );

        applicationSubmit.textContent = "Application Submitted";


        // Update the corresponding job card.

        const applyButtons = document.querySelectorAll(
            "[data-apply-job-id]"
        );

        applyButtons.forEach(button => {

            if (button.dataset.applyJobId === jobID) {

                button.textContent = "Application Submitted";

                button.disabled = true;

            }

        });


        // Prevent another submission from this dialog.

        applicationSubmit.disabled = true;

    } catch (error) {

        console.error(
            "Application submission failed:",
            error
        );

        setApplicationMessage(
            error.message ||
            "Unable to submit your application. Please try again.",
            "error"
        );

        applicationSubmit.disabled = false;

        applicationSubmit.textContent = "Submit Application";

    }

}


// ============================================================
// EVENT LISTENERS
// ============================================================


// Apply Now buttons are created dynamically by jobs.js.
// Event delegation handles clicks on all generated cards.

applicationJobsList.addEventListener("click", event => {

    const button = event.target.closest(
        "button[data-apply-job-id]"
    );

    if (!button || !applicationJobsList.contains(button)) {
        return;
    }

    if (button.disabled) {
        return;
    }

    openApplicationDialog(
        button.dataset.applyJobId,
        button
    );

});


// Form submission.

applicationForm.addEventListener(
    "submit",
    submitCandidateApplication
);


// Close dialog.

applicationClose.addEventListener("click", () => {

    applicationDialog.close();

});


// Cancel application.

applicationCancel.addEventListener("click", () => {

    applicationDialog.close();

});


// Reset state when dialog closes.

applicationDialog.addEventListener("close", () => {

    applicationForm.reset();

    applicationForm.hidden = false;

    applicationSubmit.disabled = false;

    applicationSubmit.textContent = "Submit Application";

    activeApplicationQuestions = [];

    activeApplicationJobID = "";

    applicationMessage.textContent = "";

    applicationMessage.className = "application-message";

});
