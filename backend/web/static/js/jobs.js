const pageSize = 20;

let currentPage = 1;
let hasMore = false;

const jobsList = document.getElementById("jobs-list");
const jobsMessage = document.getElementById("jobs-message");

const previousButton = document.getElementById("previous-page");
const nextButton = document.getElementById("next-page");
const pageNumber = document.getElementById("page-number");


async function loadJobs(page) {

    jobsMessage.textContent = "Loading job listings...";
    jobsList.replaceChildren();

    try {

        const url =
            `/api/v1/jobs?page=${page}&page_size=${pageSize}`;

        const response = await fetch(url);

        const result = await response.json();

        if (!response.ok) {
            throw new Error(
                result.error || "Unable to retrieve job listings."
            );
        }

        currentPage = result.pagination.page;
        hasMore = result.pagination.has_more;

        renderJobs(result.data);

        updatePagination();

        if (result.data.length === 0) {

            jobsMessage.textContent =
                "No job opportunities are currently available.";

        } else {

            jobsMessage.textContent =
                `${result.data.length} job opportunities found.`;

        }

    } catch (error) {

        console.error(error);

        jobsMessage.textContent =
            "Unable to load job listings. Please try again later.";

    }
}


function renderJobs(jobs) {

    jobsList.replaceChildren();

    jobs.forEach(job => {

        const card = document.createElement("article");
        card.className = "job-card";

        const title = document.createElement("h2");
        title.textContent = job.title;

        const company = document.createElement("p");
        company.className = "job-company";
        company.textContent = job.company_name;

        const location = document.createElement("p");
        location.className = "job-details";

        location.textContent =
            [job.city, job.country].filter(Boolean).join(", ") ||
            "Location not specified";

        const employment = document.createElement("p");
        employment.className = "job-details";

        employment.textContent =
            `Employment: ${job.employment_type.replaceAll("_", " ")}`;

        const workplace = document.createElement("p");
        workplace.className = "job-details";

        workplace.textContent =
            `Workplace: ${job.workplace_type}`;

        const deadline = document.createElement("p");
        deadline.className = "job-deadline";

        const deadlineDate = new Date(job.application_deadline);

        deadline.textContent =
            `Application deadline: ${deadlineDate.toLocaleDateString()}`;

        const description = document.createElement("p");
        description.textContent = job.description;

        card.append(
            title,
            company,
            location,
            employment,
            workplace,
            deadline,
            description
        );

        jobsList.appendChild(card);

    });

}


function updatePagination() {

    pageNumber.textContent = `Page ${currentPage}`;

    previousButton.disabled = currentPage <= 1;

    nextButton.disabled = !hasMore;

}


previousButton.addEventListener("click", () => {

    if (currentPage > 1) {
        loadJobs(currentPage - 1);
    }

});


nextButton.addEventListener("click", () => {

    if (hasMore) {
        loadJobs(currentPage + 1);
    }

});


// Load the first page when the document is ready.
loadJobs(1);