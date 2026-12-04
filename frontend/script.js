const layout = document.getElementById("enrichment-layout");
const form = document.getElementById("enrichment-form");
const nameInput = document.getElementById("name");
const emailInput = document.getElementById("email");
const submitButton = document.getElementById("submit-button");
const loading = document.getElementById("loading");
const errorBox = document.getElementById("error");
const results = document.getElementById("results");

const PROD_API_URL = "https://lead-enrichment-kuls.onrender.com/api/enrich";
const IS_LOCAL =
    window.location.hostname === "127.0.0.1" ||
    window.location.hostname === "localhost";
const API_URL = IS_LOCAL
    ? "http://127.0.0.1:8080/api/enrich"
    : PROD_API_URL;

// Quick-fill sample buttons
document.querySelectorAll(".sample-chip").forEach((chip) => {
    chip.addEventListener("click", () => {
        nameInput.value = chip.dataset.name || "";
        emailInput.value = chip.dataset.email || "";
        errorBox.hidden = true;
        emailInput.focus();
    });
});

form.addEventListener("submit", async function (event) {
    event.preventDefault();

    const name = nameInput.value.trim();
    const email = emailInput.value.trim();

    submitButton.disabled = true;
    submitButton.textContent = "Enriching...";

    loading.hidden = false;
    errorBox.hidden = true;

    try {
        const response = await fetch(API_URL, {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({ name, email })
        });

        const data = await response.json();

        if (!response.ok) {
            throw new Error(
                data.message || data.reason || "Enrichment failed."
            );
        }

        displayResults(data);
    } catch (error) {
        errorBox.textContent = error.message;
        errorBox.hidden = false;
    } finally {
        loading.hidden = true;
        submitButton.disabled = false;
        submitButton.textContent = "Enrich";
    }
});

function createElement(tag, className, text) {
    const element = document.createElement(tag);
    if (className) {
        element.className = className;
    }
    if (text !== undefined && text !== null) {
        element.textContent = text;
    }
    return element;
}

function safeHttpUrl(value) {
    if (typeof value !== "string" || !value.trim()) {
        return null;
    }
    try {
        const parsed = new URL(value.trim());
        if (parsed.protocol === "http:" || parsed.protocol === "https:") {
            return parsed.href;
        }
    } catch {
        return null;
    }
    return null;
}

function formatAddress(address) {
    if (!address) {
        return null;
    }
    if (typeof address === "string") {
        return address.trim() || null;
    }
    if (typeof address === "object") {
        const parts = [
            address.streetAddress,
            address.addressLocality,
            address.addressRegion,
            address.postalCode,
            address.addressCountry
        ].filter((v) => typeof v === "string" && v.trim());
        return parts.length > 0 ? parts.join(", ") : null;
    }
    return null;
}

function formatDate(iso) {
    if (!iso) {
        return null;
    }
    const date = new Date(iso);
    if (Number.isNaN(date.getTime())) {
        return null;
    }
    return date.toLocaleString(undefined, {
        month: "short",
        day: "numeric",
        year: "numeric",
        hour: "numeric",
        minute: "2-digit"
    });
}

function formatDomainAge(iso) {
    if (!iso) {
        return null;
    }
    const date = new Date(iso);
    if (Number.isNaN(date.getTime())) {
        return null;
    }
    const years = Math.floor((Date.now() - date.getTime()) / (365.25 * 24 * 60 * 60 * 1000));
    const dateStr = date.toLocaleDateString(undefined, {
        month: "short",
        year: "numeric"
    });
    if (years >= 1) {
        return `${dateStr} (${years} yr${years === 1 ? "" : "s"})`;
    }
    return `${dateStr} (< 1 yr)`;
}

function addTagList(container, label, items) {
    if (!Array.isArray(items) || items.length === 0) {
        return;
    }
    const field = createElement("div", "result-field result-field-full");
    field.appendChild(createElement("span", "field-label", label));
    const list = createElement("div", "tag-list");
    items.forEach((item) => {
        if (typeof item === "string" && item.trim()) {
            list.appendChild(createElement("span", "tag-pill", item.trim()));
        }
    });
    if (list.children.length > 0) {
        field.appendChild(list);
        container.appendChild(field);
    }
}

function addField(container, label, value, options = {}) {
    const field = createElement("div", "result-field");
    if (options.fullWidth) {
        field.classList.add("result-field-full");
    }

    field.appendChild(createElement("span", "field-label", label));

    const safeHref = options.isUrl ? safeHttpUrl(value) : null;
    if (safeHref) {
        const link = createElement("a", "field-link", value);
        link.href = safeHref;
        link.target = "_blank";
        link.rel = "noopener noreferrer";
        field.appendChild(link);
    } else {
        field.appendChild(
            createElement("p", "field-value", value || "Not available")
        );
    }

    container.appendChild(field);
}

function displayResults(data) {
    results.replaceChildren();

    const lead = data.lead;
    const company = data.company;

    if (!lead) {
        throw new Error("No lead information returned.");
    }

    const header = createElement("div", "result-header");

    const titles = {
        enriched: "Enrichment complete",
        cached: "Cached result retrieved",
        partial: "Partial enrichment",
        failed: "Company enrichment unsuccessful"
    };

    const title = createElement(
        "h2",
        "",
        titles[data.status] || "Enrichment results"
    );

    const badges = createElement("div", "badge-group");
    const statusBadge = createElement(
        "span",
        `result-badge status-${data.status || "default"}`,
        data.status || "unknown"
    );
    const typeBadge = createElement(
        "span",
        "result-badge",
        data.leadType === "b2b" ? "B2B Lead" : "Consumer Lead"
    );
    badges.append(statusBadge, typeBadge);
    if (lead.isRoleEmail) {
        badges.appendChild(createElement("span", "result-badge role-badge", "Role Inbox"));
    }

    header.append(title, badges);
    results.appendChild(header);

    const formattedView = results;

    // Lead profile
    const profile = createElement("div", "lead-profile");

    const initials = (lead.name || "?")
        .split(/\s+/)
        .filter(Boolean)
        .slice(0, 2)
        .map((word) => word[0])
        .join("")
        .toUpperCase();

    const avatar = createElement("div", "lead-avatar", initials || "?");
    const identity = createElement("div", "lead-identity");

    identity.append(
        createElement("h3", "", lead.name),
        createElement("p", "muted", lead.email)
    );

    profile.append(avatar, identity);
    formattedView.appendChild(profile);

    // Lead metadata grid
    const details = createElement("div", "result-grid");
    addField(details, "Email domain", lead.domain);
    addField(details, "Email provider", lead.emailProvider);
    addField(details, "Lead type", data.leadType);
    addField(details, "Pipeline status", data.status);
    formattedView.appendChild(details);

    // Company intelligence
    if (company) {
        const section = createElement("div", "company-section");
        section.appendChild(
            createElement("span", "field-label", "COMPANY INTELLIGENCE")
        );

        const companyHeader = createElement("div", "company-header");
        const safeLogo = safeHttpUrl(company.logo);
        if (safeLogo) {
            const logoImg = document.createElement("img");
            logoImg.className = "company-logo";
            logoImg.src = safeLogo;
            logoImg.alt = `${company.name || company.domain} logo`;
            logoImg.loading = "lazy";
            logoImg.addEventListener("error", () => {
                logoImg.remove();
            });
            companyHeader.appendChild(logoImg);
        }

        const companyHeading = createElement("div", "company-heading");
        companyHeading.appendChild(
            createElement(
                "h3",
                "company-name",
                company.name || company.domain
            )
        );
        if (company.title && company.title !== company.name) {
            companyHeading.appendChild(
                createElement("p", "company-title muted", company.title)
            );
        }
        companyHeader.appendChild(companyHeading);
        section.appendChild(companyHeader);

        section.appendChild(
            createElement(
                "p",
                "company-description",
                company.description || "No company description available."
            )
        );

        // Social profile links
        const socialLinks = [
            { label: "LinkedIn", url: safeHttpUrl(company.linkedinUrl) },
            { label: "Facebook", url: safeHttpUrl(company.facebookUrl) },
            { label: "Instagram", url: safeHttpUrl(company.instagramUrl) }
        ].filter((item) => item.url);

        if (socialLinks.length > 0) {
            const socialRow = createElement("div", "social-links");
            socialLinks.forEach((item) => {
                const a = createElement("a", "social-pill", item.label);
                a.href = item.url;
                a.target = "_blank";
                a.rel = "noopener noreferrer";
                socialRow.appendChild(a);
            });
            section.appendChild(socialRow);
        }

        const companyDetails = createElement("div", "result-grid");
        addField(companyDetails, "Industry", company.industry);
        addField(companyDetails, "Website", company.websiteUrl, { isUrl: true });
        addField(companyDetails, "Phone", company.phone);
        addField(companyDetails, "Contact email", company.contactEmail || company.businessEmail);
        addField(companyDetails, "Founded", company.foundedYear ? String(company.foundedYear) : null);
        addField(companyDetails, "Domain registered", formatDomainAge(company.domainRegisteredAt));
        addField(companyDetails, "Website technology", company.generator);
        addField(companyDetails, "Extraction method", company.extractionMethod);
        addField(companyDetails, "Company status", company.enrichmentStatus);
        addField(companyDetails, "Last enriched", formatDate(company.lastEnrichedAt));
        addField(companyDetails, "Address", formatAddress(company.address), { fullWidth: true });
        addTagList(companyDetails, "Services", company.services);
        addTagList(companyDetails, "Tech stack", company.techStack);

        section.appendChild(companyDetails);
        formattedView.appendChild(section);
    } else {
        const note = createElement(
            "p",
            "result-note",
            data.leadType === "consumer"
                ? "Personal email provider detected. Company enrichment is skipped for consumer leads."
                : "Company intelligence is currently unavailable for this domain."
        );
        formattedView.appendChild(note);
    }

    results.hidden = false;
}
