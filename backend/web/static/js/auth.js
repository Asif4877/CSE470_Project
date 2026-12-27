import { createClient } from
    "https://esm.sh/@supabase/supabase-js@2";

// Where each role lands after signing in.
function homeForRoles(roles = []) {
    if (roles.includes("admin")) {
        return "/admin/companies";
    }

    if (roles.includes("recruiter")) {
        return "/recruiter/jobs";
    }

    return "/candidate/profile";
}

const configResponse = await fetch("/api/v1/public-config");

if (!configResponse.ok) {
    throw new Error("Unable to load authentication configuration.");
}

const config = await configResponse.json();

const supabase = createClient(
    config.supabase_url,
    config.supabase_publishable_key,
    {
        auth: {
            autoRefreshToken: true,
            persistSession: true,
            detectSessionInUrl: true
        }
    }
);

const registerForm = document.getElementById("register-form");
const loginForm = document.getElementById("login-form");
const logoutButton = document.getElementById("logout-button");
const authMessage = document.getElementById("auth-message");

function showMessage(message, isError = false) {
    if (!authMessage) {
        return;
    }

    authMessage.textContent = message;
    authMessage.style.color = isError ? "#dc2626" : "#16a34a";
}

function updateNavigation(session) {
    const loginLink = document.getElementById("login-link");
    const registerLink = document.getElementById("register-link");
    const logoutControl = document.getElementById("logout-button");
    const userLabel = document.getElementById("auth-user");

    if (loginLink) {
        loginLink.hidden = Boolean(session);
    }

    if (registerLink) {
        registerLink.hidden = Boolean(session);
    }

    if (logoutControl) {
        logoutControl.hidden = !session;
    }

    if (userLabel) {
        userLabel.hidden = !session;
        userLabel.textContent = session
            ? session.user.email
            : "";
    }
}

async function verifyBackendSession(session) {
    const response = await fetch("/api/v1/me", {
        headers: {
            Authorization: `Bearer ${session.access_token}`
        }
    });

    const result = await response.json();

    if (!response.ok) {
        throw new Error(
            result.error || "Backend authentication failed."
        );
    }

    return result;
}

// Registration
if (registerForm) {
    registerForm.addEventListener("submit", async (event) => {
        event.preventDefault();

        const fullName = document
            .getElementById("full-name")
            .value
            .trim();

        const email = document
            .getElementById("email")
            .value
            .trim();

        const password = document
            .getElementById("password")
            .value;

        if (!fullName) {
            showMessage("Enter your full name.", true);
            return;
        }

        // "candidate" or "recruiter". The database trigger only accepts these
        // two values; the admin role can never be chosen here.
        const roleInput = registerForm.querySelector(
            'input[name="requested_role"]:checked'
        );

        const requestedRole =
            roleInput && roleInput.value === "recruiter"
                ? "recruiter"
                : "candidate";

        showMessage("Creating your account...");

        const { data, error } = await supabase.auth.signUp({
            email,
            password,
            options: {
                data: {
                    full_name: fullName,
                    requested_role: requestedRole
                },

                emailRedirectTo:
                    `${window.location.origin}/login`
            }
        });

        if (error) {
            showMessage(error.message, true);
            return;
        }

        if (data.session) {
            try {
                const me = await verifyBackendSession(data.session);

                window.location.assign(homeForRoles(me.roles));

            } catch (error) {
                showMessage(error.message, true);
            }
        } else {
            showMessage(
                "Account created. Please check your email to confirm your account."
            );
        }
    });
}

// Login
if (loginForm) {
    loginForm.addEventListener("submit", async (event) => {
        event.preventDefault();

        const email = document
            .getElementById("email")
            .value
            .trim();

        const password = document
            .getElementById("password")
            .value;

        showMessage("Signing in...");

        const { data, error } =
            await supabase.auth.signInWithPassword({
                email,
                password
            });

        if (error) {
            showMessage(error.message, true);
            return;
        }

        try {
            const me = await verifyBackendSession(data.session);

            window.location.assign(homeForRoles(me.roles));

        } catch (error) {
            await supabase.auth.signOut({ scope: "local" });

            showMessage(error.message, true);
        }
    });
}

// Logout
if (logoutButton) {
    logoutButton.addEventListener("click", async () => {
        showMessage("Signing out...");

        const { error } = await supabase.auth.signOut({
            scope: "local"
        });

        if (error) {
            showMessage(error.message, true);
            return;
        }

        window.location.assign("/login");
    });
}

// Restore the existing session when a page loads.
const {
    data: { session },
    error: sessionError
} = await supabase.auth.getSession();

if (sessionError) {
    console.error("Unable to restore session:", sessionError);
}

updateNavigation(session);

// Update the navigation when authentication state changes.
supabase.auth.onAuthStateChange((event, session) => {
    updateNavigation(session);
});