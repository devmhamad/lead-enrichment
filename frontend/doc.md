
# LeadFlow — Automated Lead Enrichment System

**Status:** In Development  
**Current Stage:** Stage 04 — PostgreSQL Persistence  
**Last Updated:** December 2, 2026

---

## 1. Project Overview

LeadFlow is an automated lead enrichment system designed to transform basic contact information into structured and actionable business intelligence.

Given an individual's name and email address, the system validates the provided information, identifies the associated domain and email provider, classifies the lead, retrieves relevant company information, and stores the resulting data in a persistent database.

The primary objective is to provide sales and revenue operations teams with more reliable information about their prospects while reducing manual research, duplicate work, and third-party API costs.

### Core Objectives

- Automate manual lead research.
- Improve the accuracy and reliability of prospect data.
- Prevent duplicate lead records.
- Reduce unnecessary external API requests.
- Minimize enrichment costs.
- Centralize lead and company information.
- Provide an API that can integrate with external applications and CRM systems.

---

## 2. Technology Stack

| Technology | Purpose |
|---|---|
| n8n | Workflow orchestration and automation |
| PostgreSQL | Relational database and persistent storage |
| Prisma Postgres | Hosted database infrastructure |
| JavaScript | Custom processing and validation logic |
| Node.js DNS | DNS and MX record lookups |
| HTTP | Direct website retrieval |
| Oxylabs AI Studio | Secondary website scraping and structured data extraction |
| Webhooks | API communication and external integrations |
| SQL | Database queries, indexing, and data management |

---

## 3. Development Progress

| Stage | Description | Status |
|---|---|---|
| Stage 01 | Lead Validation & Email Intelligence | Implemented |
| Stage 02 | Company & Website Enrichment | Implemented |
| Stage 03 | Webhook API & Response Routing | Implemented |
| Stage 04 | PostgreSQL Persistence | Implemented |
| Stage 05 | Advanced Company Intelligence | Planned |
| Stage 06 | Technology Intelligence | Planned |
| Stage 07 | Professional Enrichment | Planned |
| Stage 08 | Lead Qualification & Scoring | Planned |
| Stage 09 | Application Backend & Frontend | Planned |
| Stage 10 | Production Readiness | Planned |

Implementation status indicates that the corresponding logic exists in the workflow. Complete end-to-end testing is still required.

---

# Stage 01 — Lead Validation & Email Intelligence

## Objective

Establish a reliable foundation for the enrichment process by validating incoming contact information before performing unnecessary or expensive enrichment operations.

## 1.1 — Lead Ingestion

The system receives two initial pieces of information:

- Name
- Email address

Example input:

```json
{
  "name": "John Smith",
  "email": "John@Example.com"
}
```

The email address serves as the primary identifier for duplicate detection and lead enrichment.

## 1.2 — Input Normalization

Before processing the lead, the system normalizes the incoming information.

This includes:

- Removing unnecessary whitespace from the email.
- Converting the email address to lowercase.
- Removing unnecessary whitespace from the name.
- Checking whether the email follows a valid format.

Example:

Input:

```json
{
  "name": " John Smith ",
  "email": " John@Example.com "
}
```

Output:

```json
{
  "name": "John Smith",
  "email": "john@example.com",
  "isEmailValid": true
}
```

Normalizing incoming data ensures consistency when comparing and storing lead records.

## 1.3 — Email Syntax Validation

The system uses n8n's `isEmail()` expression to determine whether the provided email follows a valid email format.

If the email is invalid, the workflow terminates and returns an error.

This prevents unnecessary:

- Database queries.
- DNS lookups.
- Website scraping.
- External API requests.

Example rejection:

```json
{
  "status": "rejected",
  "reason": "invalid_email"
}
```

## 1.4 — Duplicate Lead Detection

Before performing enrichment, the system checks whether the normalized email address already exists in the database.

### Existing Lead

If the email already exists:

- Retrieve the previously enriched record.
- Skip additional DNS lookups.
- Skip website scraping.
- Return the cached lead information.

### New Lead

If the email does not exist:

- Continue to domain extraction.
- Perform DNS validation.
- Identify the email provider.
- Continue through the enrichment pipeline.

### Reasoning

Duplicate detection reduces processing time and prevents unnecessary API credit consumption.

Previously enriched information can be reused instead of repeating the same research.

## 1.5 — Domain Extraction

The system extracts the domain from the portion of the email address following the `@` symbol.

Example:

```text
Email: john@example.com

Local Part: john
Domain: example.com
```

The extracted domain becomes the foundation for:

- DNS validation.
- Email provider identification.
- Company classification.
- Website enrichment.

## 1.6 — DNS MX Record Lookup

The system performs a DNS lookup to retrieve the domain's Mail Exchange (MX) records.

MX records identify the mail servers responsible for receiving email on behalf of a domain.

The system uses Node.js DNS functionality:

```javascript
const dns = require('dns').promises;

const records = await dns.resolveMx(domain);
```

The lookup retrieves:

- Whether MX records exist.
- Mail server hostnames.
- Mail server priorities.

Example records:

| Priority | Mail Server |
|---|---|
| 1 | aspmx.l.google.com |
| 5 | alt1.aspmx.l.google.com |
| 5 | alt2.aspmx.l.google.com |

The system sorts the records by priority and analyzes the primary mail server.

If no MX records are found, or the lookup fails, the current workflow rejects the lead.

```json
{
  "status": "rejected",
  "reason": "invalid_mx"
}
```

### Technical Limitation

The presence of MX records does not guarantee that an individual email address exists.

The current implementation validates email syntax and checks domain-level mail infrastructure. Individual mailbox verification has not yet been implemented.

Temporary DNS failures, null MX records, and implicit MX fallback also require improved handling.

## 1.7 — Email Provider Identification

The system analyzes MX record hostnames to identify the likely email infrastructure provider.

Supported provider mappings include:

| Provider | Infrastructure |
|---|---|
| Google Workspace | Google |
| Microsoft 365 | Microsoft |
| Zoho Mail | Zoho |
| Proofpoint | Email security infrastructure |
| Mimecast | Email security infrastructure |

If a provider cannot be identified through an existing mapping, the system returns the detected MX hostname root.

Provider identification is an inference. Some MX records identify an email security gateway rather than the underlying mailbox provider.

## 1.8 — Stage One Workflow

```mermaid
flowchart TD
    A[Receive Name and Email] --> B[Normalize Input]
    B --> C{Valid Email Syntax?}

    C -->|No| D[Reject Invalid Email]
    C -->|Yes| E[Search Database]

    E --> F{Lead Already Exists?}

    F -->|Yes| G[Return Cached Lead]
    F -->|No| H[Extract Domain]

    H --> I[DNS MX Lookup]
    I --> J{MX Records Found?}

    J -->|No| K[Reject Lead]
    J -->|Yes| L[Identify Email Provider]

    L --> M[Continue to Stage Two]

    classDef error fill:#FEF2F2,stroke:#DC2626,color:#991B1B
    classDef success fill:#ECFDF5,stroke:#059669,color:#065F46

    class D,K error
    class G,M success
```

## 1.9 — Stage One Output

Illustrative output:

```json
{
  "name": "John Smith",
  "email": "john@example.com",
  "domain": "example.com",
  "isEmailValid": true,
  "hasMxRecord": true,
  "emailProvider": "Google Workspace"
}
```

## Stage One Outcome

At the end of this stage, the system has established:

- The normalized name.
- The normalized email address.
- The extracted domain.
- The email syntax validity.
- The presence of MX records.
- The likely email infrastructure provider.

The lead is now ready for company enrichment.

---

# Stage 02 — Company & Website Enrichment

## Objective

Retrieve additional business information associated with the lead's email domain while minimizing external scraping costs.

## 2.1 — Consumer vs. Business Email Classification

Before performing website enrichment, the system determines whether the email belongs to a known consumer email provider or a custom domain.

### Consumer Email Domains

Examples include:

- gmail.com
- yahoo.com
- outlook.com
- hotmail.com
- icloud.com
- aol.com
- proton.me
- protonmail.com

Consumer email addresses are identified using a predefined set of known free email domains.

If the provider starts with `Free`, the lead is classified as a consumer lead.

### Consumer Lead

The system:

- Assigns `leadType = consumer`.
- Skips website scraping.
- Stores the available lead information.
- Returns the resulting record.

### Potential B2B Lead

If the email belongs to a custom domain, the system:

- Assigns `leadType = b2b`.
- Attempts to retrieve the associated website.
- Extracts relevant company metadata.
- Stores the enriched record.

### Reasoning

Scraping websites such as Gmail or Yahoo would provide information about the email provider rather than the company associated with the lead.

Custom email domains are more useful for company enrichment, although they do not independently prove employment or business affiliation.

## 2.2 — Primary Website Retrieval

The system first attempts to retrieve the homepage associated with the extracted domain using a standard HTTP request.

### HTTP Request Configuration

| Setting | Value |
|---|---|
| Method | GET |
| URL | https://{domain} |
| Timeout | 8000 milliseconds |
| User-Agent | Chrome browser identifier |
| Accept | HTML and related document types |
| Accept-Language | en-US |
| Error Handling | Continue workflow on error |

The HTTP request is the primary enrichment method because it does not require paid scraping credits.

## 2.3 — HTML Metadata Extraction

When the HTTP request returns usable HTML, the system extracts metadata from the webpage.

### Currently Extracted Fields

| Field | CSS Selector | Description |
|---|---|---|
| title | `title` | Website title or headline |
| description | `meta[name="description"]` | Website description |

Example HTML:

```html
<head>
    <title>Example Digital Agency</title>

    <meta
        name="description"
        content="We provide website design and digital marketing services."
    >
</head>
```

Extracted data:

```json
{
  "title": "Example Digital Agency",
  "description": "We provide website design and digital marketing services."
}
```

This information provides an initial understanding of the business and its offerings.

## 2.4 — Secondary Scraping Fallback

Not every website can be accessed through a standard HTTP request.

Possible reasons include:

- Bot protection.
- JavaScript-rendered content.
- Server errors.
- SSL errors.
- Request timeouts.
- Access restrictions.

If the HTTP request returns an empty or unavailable `data` field, the workflow routes the request to Oxylabs AI Studio.

Oxylabs acts as the secondary website enrichment method.

### Structured JSON Extraction Schema

```json
{
  "type": "object",
  "properties": {
    "title": {
      "type": "string",
      "description": "The main page title or company headline"
    },
    "description": {
      "type": "string",
      "description": "A brief summary of what the company does"
    }
  },
  "required": [
    "title",
    "description"
  ]
}
```

The schema ensures that the requested output follows the same general structure as the standard HTML extraction method.

## 2.5 — Cost Optimization Strategy

The system follows a prioritized enrichment approach.

### Priority 1 — Database Cache

Reuse previously enriched lead information whenever available.

This avoids additional DNS lookups and scraping requests.

### Priority 2 — Direct HTTP Request

Attempt to retrieve and analyze the company's website without using a paid scraping service.

### Priority 3 — Oxylabs Fallback

Use the external scraping service only when the primary HTTP request fails or returns no usable response.

This approach minimizes unnecessary third-party API expenses.

## 2.6 — Stage Two Workflow

```mermaid
flowchart TD
    A[Validated Lead] --> B{Consumer Email?}

    B -->|Yes| C[Classify as Consumer]
    C --> D[Skip Website Scraping]

    B -->|No| E[Classify as B2B]
    E --> F[Fetch Company Homepage]

    F --> G{HTTP Data Empty?}

    G -->|No| H[Extract HTML Metadata]
    G -->|Yes| I[Oxylabs JSON Extraction]

    H --> J[Prepare Company Metadata]
    I --> J

    D --> K[Store Consumer Lead]
    J --> L[Store B2B Lead]

    classDef fallback fill:#FFFBEB,stroke:#D97706,color:#92400E
    classDef success fill:#ECFDF5,stroke:#059669,color:#065F46

    class I fallback
    class K,L success
```

## 2.7 — Stage Two Output

### Consumer Lead Example

```json
{
  "name": "John Smith",
  "email": "john@gmail.com",
  "domain": "gmail.com",
  "emailProvider": "Free (google.com)",
  "leadType": "consumer",
  "siteTitle": null,
  "siteDescription": null
}
```

### B2B Lead Example

```json
{
  "name": "John Smith",
  "email": "john@example.com",
  "domain": "example.com",
  "emailProvider": "Google Workspace",
  "leadType": "b2b",
  "siteTitle": "Example Digital Agency",
  "siteDescription": "A digital agency specializing in website design and marketing."
}
```

## Stage Two Outcome

The system can now classify leads and retrieve basic company intelligence from publicly available websites.

The enrichment process prioritizes inexpensive methods before using external scraping services.

---

# Stage 03 — Webhook API & Response Routing

## Objective

Transform LeadFlow from a manually triggered automation into an API-driven enrichment service that can communicate with external applications.

## 3.1 — Webhook Implementation

The original manual trigger and mock lead input are replaced with a Webhook node.

### Webhook Configuration

| Setting | Value |
|---|---|
| HTTP Method | POST |
| Path | enrich-lead |
| Content Type | application/json |
| Response Mode | Respond to Webhook Node |

Expected production endpoint:

```text
https://n8n.builtbyhamad.com/webhook/enrich-lead
```

The webhook serves as the entry point for external applications.

Potential integrations include:

- Frontend applications.
- CRM platforms.
- Lead generation forms.
- CSV processing systems.
- Other automation workflows.

## 3.2 — Request Structure

The API accepts a JSON payload containing the lead's name and email.

```json
{
  "name": "John Smith",
  "email": "john@example.com"
}
```

Example cURL request:

```bash
curl -X POST \
  https://n8n.builtbyhamad.com/webhook/enrich-lead \
  -H "Content-Type: application/json" \
  -d '{"name":"John Smith","email":"john@example.com"}'
```

## 3.3 — Incoming Payload Processing

The normalization node extracts the incoming data from the webhook request body or query parameters.

### Email Normalization

```javascript
{{ ($json.body?.email || $json.query?.email || '').trim().toLowerCase() }}
```

### Name Normalization

```javascript
{{ ($json.body?.name || $json.query?.name || '').trim() }}
```

### Email Syntax Validation

```javascript
{{ ($json.body?.email || $json.query?.email || '').trim().isEmail() }}
```

These expressions allow the workflow to process incoming requests consistently.

Additional input type validation is required to safely handle non-string values.

## 3.4 — Cached Lead Response

Previously, duplicate leads were prevented from continuing through the enrichment process.

With an API-driven architecture, the requesting application still expects a response when a duplicate lead is submitted.

The updated workflow returns the previously stored record rather than terminating silently.

### HTTP Status

```text
200 OK
```

### Response

```json
{
  "status": "cached",
  "lead": {
    "name": "John Smith",
    "email": "john@example.com",
    "domain": "example.com",
    "emailProvider": "Google Workspace",
    "leadType": "b2b",
    "siteTitle": "Example Digital Agency",
    "siteDescription": "Website design and marketing services."
  }
}
```

## 3.5 — Invalid Email Response

If the email fails syntax validation:

### HTTP Status

```text
400 Bad Request
```

### Response

```json
{
  "status": "rejected",
  "reason": "invalid_email"
}
```

## 3.6 — Invalid MX Response

If the MX lookup fails or does not return records:

### HTTP Status

```text
400 Bad Request
```

### Response

```json
{
  "status": "rejected",
  "reason": "invalid_mx"
}
```

## 3.7 — Consumer Lead Response

After a consumer lead has been stored:

### HTTP Status

```text
200 OK
```

### Intended Response

```json
{
  "status": "enriched",
  "leadType": "consumer",
  "lead": {
    "name": "John Smith",
    "email": "john@gmail.com",
    "domain": "gmail.com",
    "emailProvider": "Free (google.com)",
    "leadType": "consumer",
    "siteTitle": null,
    "siteDescription": null
  }
}
```

## 3.8 — B2B Lead Response

After website enrichment and database storage:

### HTTP Status

```text
200 OK
```

### Intended Response

```json
{
  "status": "enriched",
  "leadType": "b2b",
  "lead": {
    "name": "John Smith",
    "email": "john@example.com",
    "domain": "example.com",
    "emailProvider": "Google Workspace",
    "siteTitle": "Example Digital Agency",
    "siteDescription": "Website design and marketing services."
  }
}
```

## 3.9 — API Response Summary

| HTTP Status | Status | Reason |
|---|---|---|
| 200 | cached | Existing record found |
| 200 | enriched | Consumer lead processed |
| 200 | enriched | B2B enrichment path completed |
| 400 | rejected | Invalid email syntax |
| 400 | rejected | MX lookup failed or returned no records |

## 3.10 — Stage Three Workflow

```mermaid
flowchart TD
    A[POST /enrich-lead] --> B[Normalize Input]

    B --> C{Valid Email Syntax?}

    C -->|No| D[400 Invalid Email]
    C -->|Yes| E[Database Lookup]

    E --> F{Existing Lead?}

    F -->|Yes| G[200 Cached Lead]
    F -->|No| H[Extract Domain and DNS Lookup]

    H --> I{MX Records Found?}

    I -->|No| J[400 Invalid MX]
    I -->|Yes| K{Consumer Email?}

    K -->|Yes| L[Save Consumer Lead]
    K -->|No| M[Website Enrichment]

    M --> N[Save B2B Lead]

    L --> O[200 Consumer Response]
    N --> P[200 B2B Response]

    classDef error fill:#FEF2F2,stroke:#DC2626,color:#991B1B
    classDef cache fill:#EFF6FF,stroke:#2563EB,color:#1E40AF
    classDef success fill:#ECFDF5,stroke:#059669,color:#065F46

    class D,J error
    class G cache
    class O,P success
```

## Stage Three Outcome

LeadFlow has been configured as an API-driven enrichment service.

Expected workflow outcomes terminate at dedicated webhook response nodes, allowing external applications to receive structured JSON responses.

Unexpected execution failures still require standardized error handling.

---

# Stage 04 — PostgreSQL Persistence & Atomic Upserts

## Objective

Migrate LeadFlow's persistence layer from n8n's internal Data Tables to a dedicated hosted PostgreSQL database.

This introduces:

- Durable external storage.
- Relational database infrastructure.
- Indexed database queries.
- Database-level duplicate prevention.
- Parameterized SQL queries.
- Atomic insert and update operations.

## 4.1 — Database Infrastructure

LeadFlow uses Prisma Postgres as its hosted PostgreSQL infrastructure.

The database is accessed directly through n8n's PostgreSQL nodes.

The current implementation uses a single primary table:

```text
enriched_leads
```

## 4.2 — Database Schema

```sql
CREATE TABLE IF NOT EXISTS enriched_leads (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255),
    domain VARCHAR(255) NOT NULL,
    email_provider VARCHAR(100),
    lead_type VARCHAR(20) NOT NULL,
    site_title TEXT,
    site_description TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
```

## 4.3 — Database Indexing

A secondary index is created on the domain column.

```sql
CREATE INDEX IF NOT EXISTS idx_enriched_leads_domain
ON enriched_leads(domain);
```

The index improves domain-based searches and prepares the database for future company-level lookups.

The unique email constraint also creates an index that supports efficient duplicate detection.

## 4.4 — Database Data Dictionary

| Column | Data Type | Description |
|---|---|---|
| id | SERIAL | Unique internal record identifier |
| email | VARCHAR(255) | Unique normalized email address |
| name | VARCHAR(255) | Name of the lead |
| domain | VARCHAR(255) | Extracted email domain |
| email_provider | VARCHAR(100) | Detected email infrastructure provider |
| lead_type | VARCHAR(20) | Consumer or B2B classification |
| site_title | TEXT | Extracted website title |
| site_description | TEXT | Extracted website description |
| created_at | TIMESTAMPTZ | Record creation timestamp |
| updated_at | TIMESTAMPTZ | Record update timestamp |

## 4.5 — Database Design Decisions

### Primary Key

Each lead receives a unique internal identifier.

### Unique Email Constraint

The email column is marked as `UNIQUE`.

This prevents duplicate email records at the database level, even when multiple requests attempt to insert the same email.

### Domain Index

The domain index improves company-based searches and supports future account-level enrichment.

### Nullable Website Fields

Website title and description are nullable because:

- Consumer leads do not require company scraping.
- Website extraction may fail.
- Some websites do not contain metadata.

### Timestamps

The system stores creation and update timestamps to support future enrichment freshness policies and record management.

## 4.6 — Parameterized Duplicate Lookup

The original n8n Data Table lookup is replaced with a parameterized PostgreSQL query.

```sql
SELECT
    name,
    email,
    domain,
    email_provider AS "emailProvider",
    lead_type AS "leadType",
    site_title AS "siteTitle",
    site_description AS "siteDescription"
FROM enriched_leads
WHERE email = $1
LIMIT 1;
```

### Parameter Binding

```javascript
{{ $json.email }}
```

The normalized email address is passed through the `$1` parameter rather than being directly inserted into the SQL query.

This reduces SQL injection risks and prevents common query formatting issues.

### Column Aliases

The database uses `snake_case` naming conventions.

The API uses `camelCase` naming conventions.

SQL aliases maintain consistency between the database and API response structures.

Example:

```sql
email_provider AS "emailProvider"
```

### Always Output Data

The PostgreSQL node is configured with Always Output Data enabled.

This allows the workflow to continue when the database lookup does not return an existing record.

The following IF node determines whether the returned email field is empty.

## 4.7 — Atomic Upsert Operations

The previous implementation stored lead information during multiple stages of the workflow.

The updated architecture consolidates persistence into the final consumer and B2B execution branches.

An upsert combines an insert and update operation into a single SQL statement.

- If the email does not exist, insert a new record.
- If the email already exists, update the specified fields.

PostgreSQL implements this behavior using:

```sql
INSERT INTO ...
ON CONFLICT (email)
DO UPDATE SET ...
```

### Benefits

- Reduces unnecessary database operations.
- Prevents duplicate email records.
- Supports concurrent database writes.
- Simplifies persistence logic.
- Returns the stored record immediately.

Atomic upserts prevent duplicate database rows but do not independently prevent concurrent requests from repeating enrichment work.

## 4.8 — Consumer Lead Upsert

Consumer leads are stored without company website metadata.

```sql
INSERT INTO enriched_leads (
    email,
    name,
    domain,
    email_provider,
    lead_type,
    site_title,
    site_description
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    'consumer',
    NULL,
    NULL
)
ON CONFLICT (email) DO UPDATE SET
    name = EXCLUDED.name,
    email_provider = EXCLUDED.email_provider,
    updated_at = NOW()
RETURNING
    name,
    email,
    domain,
    email_provider AS "emailProvider",
    lead_type AS "leadType",
    site_title AS "siteTitle",
    site_description AS "siteDescription";
```

### Query Parameters

| Parameter | Value |
|---|---|
| $1 | Normalized email |
| $2 | Normalized name |
| $3 | Extracted domain |
| $4 | Detected email provider |

The `RETURNING` clause retrieves the resulting database record without requiring a separate SELECT query.

## 4.9 — B2B Lead Upsert

B2B leads include company website information retrieved through either direct HTTP extraction or the Oxylabs fallback.

```sql
INSERT INTO enriched_leads (
    email,
    name,
    domain,
    email_provider,
    lead_type,
    site_title,
    site_description
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    'b2b',
    NULLIF($5, ''),
    NULLIF($6, '')
)
ON CONFLICT (email) DO UPDATE SET
    name = EXCLUDED.name,
    email_provider = EXCLUDED.email_provider,
    lead_type = EXCLUDED.lead_type,
    site_title = EXCLUDED.site_title,
    site_description = EXCLUDED.site_description,
    updated_at = NOW()
RETURNING
    name,
    email,
    domain,
    email_provider AS "emailProvider",
    lead_type AS "leadType",
    site_title AS "siteTitle",
    site_description AS "siteDescription";
```

### Query Parameters

| Parameter | Value |
|---|---|
| $1 | Normalized email |
| $2 | Normalized name |
| $3 | Extracted domain |
| $4 | Detected email provider |
| $5 | Extracted website title |
| $6 | Extracted website description |

### NULLIF Function

```sql
NULLIF($5, '')
```

The `NULLIF` function converts empty strings into SQL NULL values.

This prevents the database from storing empty strings when website information is unavailable.

### RETURNING Clause

The `RETURNING` clause allows the workflow to retrieve the newly inserted or updated record immediately.

The returned information is then passed to the webhook response node.

## 4.10 — Stage Four Workflow

```mermaid
flowchart TD
    A[Validated Input] --> B[PostgreSQL SELECT]

    B --> C{Record Found?}

    C -->|Yes| D[Return Cached Record]
    C -->|No| E[Domain Extraction and DNS Lookup]

    E --> F{MX Records Found?}

    F -->|No| G[Reject Lead]
    F -->|Yes| H{Consumer Email?}

    H -->|Yes| I[Consumer Upsert]

    H -->|No| J[Website Enrichment]
    J --> K[B2B Upsert]

    I --> L[PostgreSQL RETURNING]
    K --> L

    L --> M[Structured JSON Response]

    classDef database fill:#EFF6FF,stroke:#2563EB,color:#1E40AF
    classDef success fill:#ECFDF5,stroke:#059669,color:#065F46
    classDef error fill:#FEF2F2,stroke:#DC2626,color:#991B1B

    class B,I,K,L database
    class D,M success
    class G error
```

## 4.11 — Infrastructure Improvements

| Previous Implementation | Current Implementation |
|---|---|
| Internal n8n Data Tables | Hosted PostgreSQL |
| Multiple intermediate writes | Final-branch upserts |
| Workflow-level duplicate detection | Database-enforced uniqueness |
| Basic internal lookups | Indexed SQL queries |
| Internal workflow storage | Independent relational database |
| Multiple persistence operations | Atomic insert or update operations |

## Stage Four Outcome

LeadFlow now has a dedicated relational database architecture capable of storing, retrieving, and updating enriched lead information.

The persistence layer supports indexed duplicate detection, parameterized SQL queries, and atomic database writes.

---

# 4. Current System Architecture

```mermaid
flowchart TD
    A[External Application] --> B[Webhook API]

    B --> C[Normalize Input]
    C --> D{Valid Email?}

    D -->|No| E[400 Invalid Email]
    D -->|Yes| F[PostgreSQL Cache Lookup]

    F --> G{Existing Lead?}

    G -->|Yes| H[200 Cached Lead]
    G -->|No| I[Extract Domain]

    I --> J[DNS MX and Provider Lookup]

    J --> K{MX Records Found?}

    K -->|No| L[400 Invalid MX]
    K -->|Yes| M{Consumer Email?}

    M -->|Yes| N[Consumer Upsert]
    M -->|No| O[HTTP Homepage Request]

    O --> P{HTTP Data Empty?}

    P -->|Yes| Q[Oxylabs Fallback]
    P -->|No| R[HTML Metadata Extraction]

    Q --> S[B2B Upsert]
    R --> S

    N --> T[200 Consumer Lead]
    S --> U[200 B2B Lead]

    classDef error fill:#FEF2F2,stroke:#DC2626,color:#991B1B
    classDef database fill:#EFF6FF,stroke:#2563EB,color:#1E40AF
    classDef fallback fill:#FFFBEB,stroke:#D97706,color:#92400E
    classDef success fill:#ECFDF5,stroke:#059669,color:#065F46

    class E,L error
    class F,N,S database
    class Q fallback
    class H,T,U success
```

---

# 5. Current Enrichment Capabilities

| Data Field | Source | Persisted | Status |
|---|---|---|---|
| name | User input | Yes | Implemented |
| email | User input | Yes | Implemented |
| domain | Email extraction | Yes | Implemented |
| isEmailValid | Syntax validation | No | Implemented |
| hasMxRecord | DNS lookup | No | Implemented |
| mxRecords | DNS lookup | No | Implemented |
| emailProvider | MX analysis | Yes | Implemented |
| leadType | Domain classification | Yes | Implemented |
| siteTitle | Website extraction | Yes | Implemented |
| siteDescription | Website extraction | Yes | Implemented |
| created_at | PostgreSQL | Yes | Implemented |
| updated_at | PostgreSQL | Yes | Implemented |
| mailboxStatus | Mailbox verification | No | Planned |
| isDisposable | Email intelligence | No | Planned |
| companyName | Company intelligence | No | Planned |
| industry | Company intelligence | No | Planned |
| companyLocation | Company intelligence | No | Planned |
| companySize | Company intelligence | No | Planned |
| linkedinUrl | Website extraction | No | Planned |
| websitePlatform | Technology detection | No | Planned |
| jobTitle | Professional intelligence | No | Planned |
| department | Professional intelligence | No | Planned |
| leadScore | Qualification logic | No | Planned |

---

# 6. Current Limitations & Technical Debt

## 6.1 — Individual Mailbox Verification

The presence of MX records does not confirm the existence of an individual mailbox.

A separate mailbox verification status should be introduced.

## 6.2 — Company-Level Caching

The current system caches information using individual email addresses.

Different leads belonging to the same company can trigger repeated website scraping.

Future improvements should introduce a separate companies table that stores shared company information.

## 6.3 — Enrichment Freshness

Previously enriched records are returned without checking their age.

A future implementation should introduce:

- Last enriched timestamps.
- Cache expiration policies.
- Scheduled data refreshes.

## 6.4 — Enrichment Status

The current system may return an enriched status even when website information is unavailable.

More granular statuses should be introduced:

- pending
- partial
- enriched
- failed
- rejected
- cached

## 6.5 — DNS Error Handling

The current DNS implementation treats failed MX lookups as invalid leads.

Future improvements should distinguish between:

- Nonexistent domains.
- Temporary DNS failures.
- Domains without MX records.
- Null MX records.
- Implicit MX fallback.

## 6.6 — API Security

Before exposing LeadFlow to production traffic, the following security measures should be implemented:

- API authentication.
- Request rate limiting.
- Input type validation.
- Server-side request forgery (SSRF) protection.
- Request size limits.
- Secure credential management.
- Standardized error handling.

## 6.7 — Source Verification

The system currently stores extracted information without recording detailed source information.

Future enrichment records should include:

- Source URL.
- Extraction method.
- Collection timestamp.
- Data confidence.
- Verification status.

## 6.8 — Workflow Configuration Issues

The current workflow export contains several issues that require verification:

- Some expressions contain `=={{` instead of `={{` in the exported JSON.
- HTTP response formatting should explicitly return HTML in the expected `data` field.
- Consumer and B2B response structures should be standardized.
- Email provider detection should use more reliable hostname matching.
- Failed scraping operations should not automatically be classified as successful enrichment.
- The B2B fallback output structure should be verified before database insertion.

---

# 7. Testing & Quality Assurance

End-to-end testing is required to verify the behavior of the implemented workflow.

| Test Case | Expected Result | Status |
|---|---|---|
| Missing email | 400 Invalid Email | Pending |
| Invalid email syntax | 400 Invalid Email | Pending |
| Existing email | 200 Cached Lead | Pending |
| New consumer email | 200 Consumer Lead | Pending |
| New business email | 200 B2B Lead | Pending |
| Domain without MX records | 400 Invalid MX | Pending |
| Successful HTTP retrieval | HTML metadata extracted | Pending |
| Failed HTTP retrieval | Oxylabs fallback triggered | Pending |
| Failed Oxylabs request | Explicit failure or partial result | Requires improvement |
| Duplicate database insertion | Existing record updated | Pending |
| Concurrent identical requests | No duplicate database records | Pending |
| Missing website metadata | Nullable database fields | Pending |
| Malformed JSON request | Structured error response | Pending |
| Unauthorized request | Authentication rejection | Not implemented |

---

# 8. Future Development Roadmap

## Stage 05 — Advanced Company Intelligence

### Objective

Expand company enrichment capabilities and eliminate redundant company data.

### Planned Features

- Separate leads and companies tables.
- Foreign key relationships.
- Company-level caching.
- Company name extraction.
- Industry identification.
- Company description.
- Business services.
- Public business phone numbers.
- Company location.
- Official social media profiles.
- Company-level enrichment timestamps.

### Proposed Database Relationship

```mermaid
erDiagram
    COMPANIES ||--o{ LEADS : contains

    COMPANIES {
        int id PK
        string domain UK
        string company_name
        string description
        string industry
        string website_url
        string location
        string linkedin_url
        datetime last_enriched_at
    }

    LEADS {
        int id PK
        string name
        string email UK
        int company_id FK
        string email_provider
        string lead_type
        string email_status
        datetime created_at
        datetime updated_at
    }
```

Multiple leads belonging to the same company will share a single company record.

This will reduce duplicate scraping requests and improve database organization.

---

## Stage 06 — Technology Intelligence

### Objective

Identify technologies used by the company to provide additional business and sales insights.

### Planned Features

- WordPress detection.
- Shopify detection.
- Webflow detection.
- Content management system identification.
- Analytics platform detection.
- Marketing technology detection.
- CRM integration detection.
- Website performance analysis.
- Website metadata analysis.

---

## Stage 07 — Professional Enrichment

### Objective

Expand enrichment beyond company information by retrieving relevant, publicly available professional information about the individual lead.

### Planned Features

- Verified company affiliation.
- Job title.
- Department.
- Professional seniority.
- Public professional profiles.
- Source attribution.
- Data confidence scoring.

---

## Stage 08 — Lead Qualification & Scoring

### Objective

Transform enriched information into actionable lead qualification indicators.

### Planned Features

- Email quality scoring.
- Company relevance scoring.
- Data completeness scoring.
- Data confidence scoring.
- Configurable qualification criteria.
- Lead prioritization.
- Ideal customer profile matching.

---

## Stage 09 — Application Backend & Frontend

### Objective

Develop a user-facing application that communicates with the LeadFlow enrichment engine.

### Proposed Technologies

| Component | Technology |
|---|---|
| Backend | Go |
| Database | PostgreSQL |
| Frontend | React / TypeScript |
| Workflow Engine | n8n |
| Deployment | Docker |

### Planned Features

- User authentication.
- Lead management.
- Manual lead submission.
- CSV upload.
- Bulk enrichment.
- Search and filtering.
- Company management.
- Lead export.
- Enrichment history.
- Usage tracking.
- Dashboard analytics.

---

## Stage 10 — Production Readiness

### Objective

Prepare LeadFlow for reliable and secure production usage.

### Planned Features

- API authentication.
- Rate limiting.
- Request queues.
- Retry policies.
- Automated testing.
- Execution monitoring.
- Error logging.
- Database backups.
- Enrichment cost tracking.
- Cache refresh policies.
- Secure deployment infrastructure.

Security improvements should begin before any public deployment, rather than waiting until this final stage.

---

# 9. Engineering Design Principles

## Cost Efficiency

Prioritize cached information and inexpensive enrichment methods before using paid external services.

## Data Reliability

Validate information before storing it and distinguish verified information from inferred information.

## Data Integrity

Use database constraints and atomic operations to maintain consistent records.

## Modularity

Separate validation, classification, enrichment, persistence, and response handling into distinct components.

## Scalability

Design the architecture to support additional enrichment methods, integrations, and increasing request volume.

## Maintainability

Document implementation decisions, limitations, technical debt, and development progress.

## Security

Protect external endpoints, user information, database credentials, and system infrastructure.

## Traceability

Maintain records of where information originated, how it was collected, and when it was last updated.

---

# 10. AI-Assisted Development

AI-assisted development tools were used to accelerate specific implementation and documentation tasks.

These include:

- SQL schema generation.
- Parameterized SQL queries.
- SQL column aliasing.
- Atomic upsert statements.
- Technical troubleshooting.
- Documentation formatting.
- Workflow visualization.

The project architecture, business requirements, workflow orchestration, and database integration were designed and assembled manually.

The objective of using AI-assisted tools is to accelerate development while maintaining an understanding of the underlying technical concepts and implementation decisions.

---

# 11. Development Log

## Stage 01

Implemented input normalization, email syntax validation, domain extraction, DNS MX lookup, and email provider identification.

## Stage 02

Implemented consumer and B2B classification, direct HTTP website retrieval, HTML metadata extraction, and Oxylabs fallback scraping.

## Stage 03

Replaced manual ingestion with a webhook API and introduced explicit HTTP responses for expected workflow outcomes.

## Stage 04

Migrated persistence to hosted PostgreSQL and introduced indexed duplicate lookups, parameterized SQL queries, and atomic upsert operations.

## Next Milestone

Stage 05 — Advanced Company Intelligence.

The next major architectural improvement will be separating individual leads from company records and introducing company-level caching.

---

# 12. Project Status

LeadFlow currently has a functional enrichment pipeline configured to:

1. Receive lead information through an API.
2. Normalize incoming information.
3. Validate email syntax.
4. Check for existing lead records.
5. Extract the email domain.
6. Retrieve DNS MX records.
7. Identify likely email infrastructure.
8. Classify consumer and potential B2B leads.
9. Retrieve basic website metadata.
10. Store enriched records in PostgreSQL.
11. Return structured JSON responses.

The project remains under active development.

The immediate priorities are improving data reliability, validating the current implementation through testing, securing the API, and expanding company-level enrichment.

---

**End of Documentation**
# Stage 05 — Advanced Company Intelligence & Caching

Status: Completed
Completion Date: December 3, 2026

## 5.0 — Overview

The purpose of this stage was to improve LeadFlow's enrichment
capabilities, database architecture, data accuracy, and operational
efficiency.

Previously, LeadFlow stored individual lead information and company
information within the same database table. This resulted in redundant
company information and could cause unnecessary scraping requests when
multiple leads belonged to the same company.

Stage 05 introduces:

- Relational database architecture
- Separate lead and company records
- Company-level caching
- Advanced website intelligence extraction
- Hybrid HTTP and AI-assisted enrichment
- Data normalization
- Standardized API responses
- Cache expiration and automatic data refreshing

---

## 5.1 — Relational Database Restructuring (05A)

### Problem

The original `enriched_leads` table stored both individual lead
information and company information.

If multiple individuals worked at the same company, their company
information would be stored multiple times.

### Solution

The database was restructured into two separate tables:

- `leads`
- `companies`

The two tables are connected through a foreign key relationship.

### Database Relationship

```mermaid
erDiagram
    COMPANIES ||--o{ LEADS : associated_with

    COMPANIES {
        int id PK
        string domain UK
        string company_name
        string industry
        string enrichment_status
        timestamp last_enriched_at
    }

    LEADS {
        int id PK
        string email UK
        string name
        string domain
        int company_id FK
        string email_provider
        string lead_type
    }
```

A company can be associated with multiple leads.

A consumer lead does not require an associated company record.

### Leads Table

| Column | Data Type | Purpose |
|---|---|---|
| id | SERIAL | Primary key |
| name | VARCHAR(255) | Lead name |
| email | VARCHAR(255) | Unique email address |
| domain | VARCHAR(255) | Extracted email domain |
| company_id | INTEGER | Foreign key to companies |
| email_provider | VARCHAR(100) | Detected email provider |
| lead_type | VARCHAR(20) | Consumer or B2B |
| last_validated_at | TIMESTAMPTZ | Last successful validation |
| created_at | TIMESTAMPTZ | Record creation time |
| updated_at | TIMESTAMPTZ | Record update time |

### Companies Table

| Column | Data Type | Purpose |
|---|---|---|
| id | SERIAL | Primary key |
| domain | VARCHAR(255) | Unique company domain |
| company_name | VARCHAR(255) | Company name |
| website_url | TEXT | Company website |
| site_title | TEXT | Website title |
| site_description | TEXT | Company description |
| industry | VARCHAR(100) | Company industry |
| logo_url | TEXT | Company logo URL |
| linkedin_url | TEXT | LinkedIn company profile |
| facebook_url | TEXT | Facebook profile |
| instagram_url | TEXT | Instagram profile |
| phone | TEXT | Business phone number |
| business_email | TEXT | Public business email |
| address | JSONB | Structured business address |
| website_generator | TEXT | Website CMS or generator |
| extraction_method | VARCHAR(50) | Enrichment method used |
| enrichment_status | VARCHAR(20) | Company enrichment status |
| last_enriched_at | TIMESTAMPTZ | Last successful or partial enrichment |
| last_attempted_at | TIMESTAMPTZ | Last recorded enrichment attempt |
| created_at | TIMESTAMPTZ | Record creation time |
| updated_at | TIMESTAMPTZ | Record update time |

### Database Constraints

- Lead email addresses must be unique.
- Company domains must be unique.
- A lead may reference an existing company through `company_id`.
- Consumer leads have a NULL company_id.
- Deleting a company sets associated lead company IDs to NULL.

### Benefits

- Reduced duplicate data.
- Improved database organization.
- Independent management of company and lead records.
- More efficient company intelligence retrieval.
- Improved scalability.

---

## 5.2 — Two-Layer Caching System (05B)

LeadFlow implements two independent caching layers.

### Layer 1 — Lead-Level Cache

Before performing domain validation or company enrichment, LeadFlow
checks whether the submitted email already exists in PostgreSQL and
whether its cached information is sufficiently fresh.

If a valid cached lead exists:

1. Retrieve the lead record.
2. Retrieve its associated company, if applicable.
3. Return the stored information.
4. Skip unnecessary enrichment operations.

The `Lookup Existing Lead` PostgreSQL node performs this operation.

### Layer 2 — Company-Level Cache

If the individual lead is new or requires revalidation, LeadFlow
continues with email validation and domain classification.

For B2B leads, the extracted domain is used to search the companies
table.

If valid cached company intelligence exists:

1. Retrieve the existing company record.
2. Associate the new lead with the existing company ID.
3. Save the lead.
4. Return the company intelligence.
5. Skip website scraping and AI-assisted extraction.

The `Lookup Existing Company` PostgreSQL node performs this operation.

### Example

The following illustrative email addresses share the same domain:

- employee1@example.com
- employee2@example.com
- employee3@example.com

Instead of creating three separate company records, LeadFlow stores
one company record and associates all three leads with it.

### Benefits

- Reduced external API usage.
- Reduced enrichment costs.
- Faster responses.
- Reduced database redundancy.
- Reusable company intelligence.

---

## 5.3 — Advanced Website Intelligence (05C)

The original enrichment engine primarily extracted website titles
and descriptions.

The advanced enrichment engine collects additional information about
a company's identity, services, industry, technology, and public
business contact information.

### Extracted Company Information

| Field | Description |
|---|---|
| Company Name | Name of the organization |
| Domain | Company email domain |
| Website URL | Company website address |
| Website Title | HTML or Open Graph page title |
| Description | Description of company services |
| Industry | Company's primary industry |
| Logo | Candidate company logo URL |
| LinkedIn | Company LinkedIn profile |
| Facebook | Company Facebook profile |
| Instagram | Company Instagram profile |
| Phone | Public business phone number |
| Business Email | Public business contact email |
| Address | Public business address |
| Generator | Website CMS or generator |
| Extraction Method | Method used to collect intelligence |
| Enrichment Status | Completeness of company intelligence |

Missing or unavailable information is represented using NULL values.

### 5.3.1 — Direct HTTP Extraction

LeadFlow initially attempts to retrieve the company homepage through
an HTTP GET request.

The request uses the extracted email domain.

Example:

https://example.com

The HTTP request includes browser-like request headers and a timeout
of 8 seconds.

This method is prioritized because it avoids using paid AI-assisted
scraping services when sufficient information is readily available.

### HTML Extraction

The `Extract Website Intelligence` node extracts information from
the returned HTML.

| Field | CSS Selector |
|---|---|
| title | title |
| description | meta[name="description"] |
| ogTitle | meta[property="og:title"] |
| ogDescription | meta[property="og:description"] |
| ogSiteName | meta[property="og:site_name"] |
| ogImage | meta[property="og:image"] |
| canonicalUrl | link[rel="canonical"] |
| structuredData | script[type="application/ld+json"] |
| links | a[href] |
| generator | meta[name="generator"] |

### Structured Data Extraction

LeadFlow attempts to parse JSON-LD structured data embedded within
the website.

Organization-related structured data may contain:

- Organization name
- Website URL
- Business description
- Phone number
- Business email
- Address
- Logo
- Social media profiles

This information is used alongside HTML metadata.

### 5.3.2 — Data Normalization

The `Normalize Company Intelligence` node processes information
obtained through direct HTTP extraction.

Normalization includes:

- Removing unnecessary whitespace.
- Filtering generic company names.
- Validating HTTP and HTTPS URLs.
- Resolving relative website URLs.
- Identifying supported social media profiles.
- Parsing structured organization information.
- Representing missing information as NULL.

Generic website names are excluded from company identity fields.

Examples include:

- My WordPress Site
- Just Another WordPress Site
- Homepage
- Home
- Untitled
- Default Website

These names do not provide meaningful company intelligence.

The original website title may still be retained separately.

### 5.3.3 — Data Quality Assessment

The `Is Company Data Sufficient?` node determines whether direct
HTTP extraction produced enough company information.

The minimum requirements are:

1. A non-generic company name.
2. A non-empty company description.

If both requirements are satisfied, LeadFlow can save the extracted
information directly.

Otherwise, LeadFlow uses its AI-assisted fallback.

This is a completeness check, not independent verification that the
extracted information is accurate.

### 5.3.4 — AI-Assisted Fallback

LeadFlow integrates Oxylabs AI Studio for structured website
information extraction.

The fallback is used when:

- The direct HTTP request fails.
- The website response is unavailable.
- The direct extraction does not provide sufficient intelligence.

Oxylabs receives the company homepage URL and a predefined JSON
schema describing the required company information.

The schema requests structured company identity, industry,
contact information, social profiles, and website information.

The extraction instructions request NULL values when information
cannot be identified.

### Benefits

- Improved extraction from difficult websites.
- Structured company intelligence.
- Reduced dependence on consistent HTML metadata.
- More useful company descriptions.
- Selective use of paid enrichment services.

---

## 5.4 — Hybrid Intelligence Normalization

The `Combine and Normalize Intelligence` node combines information
from direct HTTP extraction and Oxylabs AI Studio.

Rather than discarding useful information collected through the
initial HTTP request, LeadFlow attempts to preserve and combine
available information from both extraction methods.

### Normalization Operations

- Filter generic company names.
- Validate website URLs.
- Validate social media domains and profile paths.
- Normalize business email addresses.
- Remove empty address fields.
- Select available company descriptions.
- Represent unavailable fields as NULL.
- Record the extraction method.
- Determine enrichment completeness.

### Extraction Methods

| Method | Description |
|---|---|
| direct_http | Information collected through HTTP extraction |
| oxylabs | Information collected through Oxylabs |
| hybrid | Information combined from both methods |

### Enrichment Status

| Status | Description |
|---|---|
| pending | Record requires enrichment |
| enriched | Company name and description available |
| partial | Company name or description available |
| failed | Neither required field is available |

An enriched status indicates that the minimum company intelligence
requirements have been satisfied.

It does not guarantee that every optional field is available or that
the information has been independently verified.

---

## 5.5 — Advanced Database Persistence

The `Upsert Company` PostgreSQL node saves normalized company
intelligence in the companies table.

PostgreSQL's INSERT ... ON CONFLICT functionality is used to prevent
duplicate company records.

Company uniqueness is determined by the domain.

### Upsert Behavior

If the company does not exist:

- Create a company record.
- Assign a unique company ID.
- Store the collected information.
- Record enrichment timestamps.

If the company already exists:

- Update available company information.
- Preserve previously collected values when incoming values are NULL.
- Update enrichment status.
- Update applicable timestamps.
- Preserve the existing company ID.

### Lead Persistence

Two separate PostgreSQL nodes manage lead persistence:

- `Upsert Consumer Lead`
- `Upsert B2B Lead`

Consumer leads are stored without a company association.

B2B leads are associated with a company through the company's
unique database ID.

Existing leads are updated rather than duplicated.

### Benefits

- Idempotent database operations based on unique keys.
- Preservation of previously collected information.
- Consistent lead-to-company relationships.
- Reduced risk of duplicate records.

---

## 5.6 — Standardized API Responses

All successful lead-processing paths use the same four top-level
JSON properties:

- status
- leadType
- lead
- company

This provides a consistent API contract for future applications,
dashboards, and integrations.

### B2B Lead Response

```json
{
    "status": "enriched",
    "leadType": "b2b",
    "lead": {
        "name": "Company Cache Test",
        "email": "leadflow-company-cache01@infocusmultimedia.net",
        "domain": "infocusmultimedia.net",
        "companyId": 1,
        "emailProvider": "Google Workspace"
    },
    "company": {
        "id": 1,
        "name": "InFocus Multimedia",
        "domain": "infocusmultimedia.net",
        "websiteUrl": "https://infocusmultimedia.net",
        "title": "Home 1 - My WordPress Site",
        "description": "InFocus Multimedia creates highlight videos, videography, post-production, digital marketing, and content strategy solutions for Islamic organizations across the United States.",
        "industry": "Multimedia",
        "logo": null,
        "linkedinUrl": null,
        "facebookUrl": null,
        "instagramUrl": null,
        "phone": "+1(708) 328-1133",
        "businessEmail": "team@infocusmultimedia.net",
        "address": null,
        "generator": "WordPress 7.1.5",
        "extractionMethod": "hybrid",
        "enrichmentStatus": "enriched",
        "lastEnrichedAt": "2026-12-03T22:07:52.859782+00:00"
    }
}
```

### Consumer Lead Response

```json
{
    "status": "enriched",
    "leadType": "consumer",
    "lead": {
        "name": "Consumer API Test",
        "email": "leadflow-consumer-test01@gmail.com",
        "domain": "gmail.com",
        "companyId": null,
        "emailProvider": "Free (google.com)"
    },
    "company": null
}
```

### Cached Lead Response

Cached responses use the same structure.

The primary difference is that the response status is set to
`cached`.

The associated company object is retrieved from PostgreSQL rather
than requiring a new website enrichment operation.

### API Status Values

| Status | Meaning |
|---|---|
| enriched | Lead processed and saved successfully |
| cached | Existing lead retrieved from cache |
| partial | Company intelligence is incomplete |
| failed | Minimum company enrichment requirements were not met |
| rejected | Email validation failed |

A newly processed B2B lead may receive an enriched response even
when its company intelligence was retrieved from the company cache.

---

## 5.7 — Cache Expiration and Data Freshness (05D)

### Problem

Without cache expiration, LeadFlow could return outdated company
information indefinitely.

Companies may change their:

- Services
- Business contact information
- Website content
- Email providers
- Social media profiles
- Website technology

### Solution

LeadFlow uses timestamp-based cache expiration to determine when
existing information should be refreshed.

### Cache Policy

| Record Type | Cache Lifetime |
|---|---|
| Enriched Company | 30 days |
| Partial Company | 7 days |
| Failed Enrichment Retry Cooldown | 24 hours |
| Lead Validation | 30 days |

A recent company enrichment attempt also activates a 24-hour
cooldown for non-pending company records.

The intervals are currently defined in PostgreSQL queries.

### Timestamp Tracking

Three timestamps are used to determine cache validity.

#### last_validated_at

Located in the leads table.

Records the last successful email validation operation associated
with a persisted lead.

#### last_enriched_at

Located in the companies table.

Records the last successful or partial company enrichment.

A completely failed refresh does not overwrite the previous
successful enrichment timestamp.

#### last_attempted_at

Located in the companies table.

Records the last company enrichment attempt saved through the
company upsert operation.

This supports retry cooldowns when enrichment fails.

### Database Schema Updates

```sql
ALTER TABLE public.companies
ADD COLUMN IF NOT EXISTS last_attempted_at TIMESTAMPTZ;

ALTER TABLE public.leads
ADD COLUMN IF NOT EXISTS last_validated_at TIMESTAMPTZ;
```

### Lead Cache Expiration

An existing consumer lead can be returned from cache when its
validation timestamp is within the previous 30 days.

An existing B2B lead can be returned from cache when:

1. Its lead validation timestamp is within the previous 30 days.
2. Its associated company cache satisfies the company freshness
   or retry cooldown policy.

If either condition is not satisfied, the lead continues through
the validation workflow.

### Company Cache Expiration

A company is eligible for cache retrieval when:

- Its enriched status is less than 30 days old; or
- Its partial status is less than 7 days old; or
- A non-pending company has a recorded enrichment attempt within
  the previous 24 hours.

Otherwise, the company is eligible for another enrichment attempt.

Cache refreshes are triggered by incoming requests rather than a
scheduled background process.

### Benefits

- Improved data freshness.
- Controlled enrichment costs.
- Automatic revalidation of existing leads.
- Reduced repeated enrichment attempts.
- Preservation of company relationships during refreshes.

---

## 5.8 — Complete Workflow Architecture

```mermaid
flowchart TD
    A[Webhook] --> B[Normalize and Check Syntax]
    B --> C{Valid Email Syntax?}

    C -->|No| D[Reject Invalid Email]
    C -->|Yes| E[Lookup Existing Lead]

    E --> F{Valid Lead Cache?}
    F -->|Yes| G[Return Cached Lead]
    F -->|No| H[Extract Domain]

    H --> I[DNS MX and Provider Lookup]
    I --> J{Valid MX Records?}

    J -->|No| K[Reject Invalid MX]
    J -->|Yes| L{Consumer Email?}

    L -->|Yes| M[Upsert Consumer Lead]
    M --> N[Return Consumer Response]

    L -->|No| O[Lookup Existing Company]
    O --> P{Valid Company Cache?}

    P -->|Yes| Q[Upsert B2B Lead]
    P -->|No| R[Fetch Homepage]

    R --> S{HTTP Failed?}
    S -->|Yes| T[Oxylabs AI Studio]
    S -->|No| U[Extract Website Intelligence]

    U --> V[Normalize Company Intelligence]
    V --> W{Sufficient Company Data?}

    W -->|No| T
    W -->|Yes| X[Upsert Company]

    T --> Y[Combine and Normalize Intelligence]
    Y --> X

    X --> Q
    Q --> Z[Return B2B Response]
```

---

## 5.9 — Integration Testing

The following scenarios were tested during Stage 05.

| Test Case | Result |
|---|---|
| New B2B lead enrichment | Passed |
| New consumer lead processing | Passed |
| Existing B2B lead retrieval | Passed |
| Existing consumer lead retrieval | Passed |
| Company-level cache reuse | Passed |
| Multiple leads associated with one company | Passed |
| Hybrid intelligence extraction | Passed |
| Advanced company database persistence | Passed |
| Standardized API response structure | Passed |
| Lead validation cache expiration | Passed |
| Company cache expiration | Passed |
| Company ID preservation during refresh | Passed |
| Failed enrichment cooldown | Configured; independent test pending |

### Company Cache Expiration Test

An existing company record was manually assigned outdated timestamps
to simulate an expired cache.

```sql
UPDATE companies
SET
    last_enriched_at = NOW() - INTERVAL '31 days',
    last_attempted_at = NOW() - INTERVAL '2 days'
WHERE domain = 'infocusmultimedia.net';
```

An existing lead associated with the company was then submitted
twice.

### Results

| Metric | Result |
|---|---|
| First request status | enriched |
| Second request status | cached |
| Company ID before refresh | 1 |
| Company ID after refresh | 1 |
| Previous enrichment time (UTC) | 2026-12-03 21:36:01 |
| Updated enrichment time (UTC) | 2026-12-03 22:07:52 |
| Company description | Successfully refreshed |
| Second request timestamp | Unchanged |

The results confirmed that LeadFlow could refresh expired company
intelligence while preserving its existing database relationships.

Subsequent requests successfully retrieved the refreshed information
from cache.

---

## 5.10 — Known Limitations

The following limitations are accepted for the current MVP:

- DNS MX validation does not verify individual mailbox existence.
- Consumer and B2B classification is based on email domain heuristics.
- A company email domain does not prove employment or affiliation.
- Company intelligence is not independently verified.
- Optional company information may be unavailable.
- Website metadata may be inaccurate or outdated.
- Open Graph images may not represent official company logos.
- Individual field-level freshness is not tracked.
- Partial refreshes may retain previously collected information.
- Simultaneous requests may trigger duplicate enrichment attempts.
- Failed enrichment cooldown requires additional independent testing.
- Webhook authentication and request security require implementation
  before public deployment.

These limitations will be addressed according to their priority
during later development stages.

---

## 5.11 — Stage 05 Completion Summary

Stage 05 transformed LeadFlow from a basic lead enrichment workflow
into a relational company intelligence engine.

### Completed Capabilities

- Relational PostgreSQL database architecture.
- Separate lead and company records.
- Foreign key relationships.
- Lead-level caching.
- Company-level caching.
- Direct HTTP website extraction.
- AI-assisted fallback extraction.
- Hybrid company intelligence normalization.
- Advanced company information persistence.
- Standardized API responses.
- Lead validation timestamp tracking.
- Company enrichment timestamp tracking.
- Cache expiration and automatic refresh on incoming requests.

### Technologies Used

- n8n
- PostgreSQL
- Prisma Postgres
- JavaScript
- SQL
- JSON
- JSON-LD
- HTTP
- DNS
- Oxylabs AI Studio

Stage 05 feature development is complete.

Additional enrichment features will be postponed until after the
minimum viable product has been built.

---

## Next Stage

# Stage 06 — Security & Reliability

The next stage focuses on preparing the enrichment engine for
integration with the LeadFlow application.

Planned objectives:

- API authentication.
- Request validation.
- SSRF protection.
- Rate limiting.
- Predictable error handling.
- External service failure handling.

Following Stage 06, development will transition to the Go
application backend.

# Stage 06 — Security & Reliability

Status: Completed (MVP Development Scope)
Completion Date: December 3, 2026

## 6.0 — Overview

The purpose of this stage was to improve the security, stability,
and reliability of the LeadFlow enrichment engine before integrating
it with the Go application backend.

Previously, LeadFlow's webhook endpoint did not require
authentication, had limited input validation, and did not
consistently handle infrastructure failures.

Stage 06 introduces:

- API key authentication.
- Strict input validation.
- Server-Side Request Forgery (SSRF) protection.
- Production execution concurrency control.
- Database error handling.
- DNS error classification.
- Null MX record handling.
- Standardized error responses.

---

## 6.1 — API Authentication (06A)

### Problem

The original LeadFlow webhook endpoint did not require
authentication.

Anyone with access to the endpoint could potentially:

- Submit unauthorized enrichment requests.
- Consume paid enrichment API credits.
- Insert unwanted database records.
- Retrieve existing lead information.
- Consume server resources.

### Solution

LeadFlow uses n8n's native Header Authentication mechanism
to restrict access to authorized applications.

A cryptographically random API key was generated using OpenSSL.

```bash
openssl rand -hex 32
```

This generates a 64-character hexadecimal key containing
256 bits of randomness.

The generated API key is stored securely within n8n's
credential management system.

### Webhook Configuration

| Setting | Value |
|---|---|
| HTTP Method | POST |
| Path | enrich-lead |
| Authentication | Header Auth |
| Credential | LeadFlow API Authentication |
| Response Mode | Respond to Webhook Node |

### Authentication Header

| Header | Value |
|---|---|
| X-API-Key | Private API key |
| Content-Type | application/json |

### API Endpoint

```text
POST https://n8n.builtbyhamad.com/webhook/enrich-lead
```

### Example Request

```bash
curl -X POST \
  https://n8n.builtbyhamad.com/webhook/enrich-lead \
  -H "Content-Type: application/json" \
  -H "X-API-Key: YOUR_API_KEY" \
  -d '{
    "name": "Example Lead",
    "email": "example@gmail.com"
  }'
```

### Authentication Behavior

Requests without valid credentials are rejected before
reaching the enrichment workflow.

Authorized requests continue through the normal
LeadFlow enrichment process.

### Future Application Integration

The API key is intended for server-to-server communication
between the Go application backend and n8n.

The frontend must never receive or store this private API key.

```mermaid
flowchart TD
    A[React Frontend]
    B[Go Application Backend]
    C[n8n Enrichment Engine]
    D[PostgreSQL Database]
    E[External Enrichment Services]

    A -->|Application Authentication| B
    B -->|Private API Key| C
    C --> D
    C --> E
```

### Benefits

- Restricted access to the enrichment engine.
- Reduced unauthorized API usage.
- Protection of paid enrichment credits.
- Separation of frontend and internal service credentials.
- Preparation for backend integration.

---

## 6.2 — Strict Input Validation (06B.1)

### Problem

The original input normalization process assumed that
submitted names and email addresses were strings.

Malformed requests could cause unexpected workflow behavior.

Example:

```json
{
    "name": 12345,
    "email": 67890
}
```

### Solution

The `Normalize & Check Syntax` node was updated to enforce
strict type checking, required fields, and length restrictions.

Input is now accepted exclusively through the JSON request body.

### Normalization Fields

| Field | Type | Purpose |
|---|---|---|
| email | String | Normalized email address |
| name | String | Normalized lead name |
| isEmailValid | Boolean | Email validation result |
| isNameValid | Boolean | Name validation result |

### Email Normalization

```javascript
{{
    typeof $json.body?.email === 'string'
        ? $json.body.email.trim().toLowerCase()
        : ''
}}
```

The email normalization process:

- Verifies that the email is a string.
- Removes leading and trailing whitespace.
- Converts the email address to lowercase.
- Returns an empty string for invalid input types.

### Name Normalization

```javascript
{{
    typeof $json.body?.name === 'string'
        ? $json.body.name.trim()
        : ''
}}
```

The name normalization process:

- Verifies that the name is a string.
- Removes unnecessary whitespace.
- Returns an empty string for invalid input types.

### Email Validation

```javascript
{{
    typeof $json.body?.email === 'string' &&
    $json.body.email.trim().length <= 254 &&
    $json.body.email.trim().isEmail()
}}
```

### Name Validation

```javascript
{{
    typeof $json.body?.name === 'string' &&
    $json.body.name.trim().length > 0 &&
    $json.body.name.trim().length <= 255
}}
```

### Input Requirements

| Field | Required | Type | Maximum Length |
|---|---|---|---|
| name | Yes | String | 255 |
| email | Yes | String | 254 |

Email addresses must also satisfy email syntax validation.

### Validation Decision

The `Is Valid Syntax?` node checks both validation results.

```javascript
{{ $json.isEmailValid && $json.isNameValid }}
```

Both fields must pass validation before the workflow
performs database queries or external enrichment requests.

### Invalid Input Response

The original invalid email response node was renamed to:

```text
Respond 400: Invalid Input
```

The response body dynamically identifies the invalid field.

```javascript
{{ JSON.stringify({
    status: 'rejected',
    reason: !$json.isEmailValid
        ? 'invalid_email'
        : 'invalid_name'
}) }}
```

HTTP Response Code: 400

### Example Invalid Email Response

```json
{
    "status": "rejected",
    "reason": "invalid_email"
}
```

### Example Invalid Name Response

```json
{
    "status": "rejected",
    "reason": "invalid_name"
}
```

### SQL Injection Protection

Existing PostgreSQL queries continue to use parameterized
SQL statements.

User-supplied values are passed through query parameters
rather than directly concatenated into SQL statements.

### Benefits

- Reduced malformed input errors.
- Consistent input normalization.
- Rejection of incorrect data types.
- Reduced unnecessary database operations.
- Reduced unnecessary enrichment requests.
- More predictable API responses.

---

## 6.3 — SSRF Protection (06B.2)

### Problem

LeadFlow constructs website URLs using domains extracted
from user-submitted email addresses.

Example:

```text
https://example.com
```

A malicious domain could potentially resolve to a restricted
IP address rather than a public website.

This creates a security risk known as Server-Side Request
Forgery (SSRF).

Without appropriate protection, an attacker could attempt
to make the enrichment engine access internal infrastructure.

### Potential Risks

- Requests to localhost.
- Requests to private network addresses.
- Access to internal infrastructure.
- Access to restricted network services.
- Requests to cloud metadata endpoints.
- Redirects to restricted destinations.
- DNS rebinding attacks.

### Solution

LeadFlow enables n8n's native SSRF protection through
environment variables configured in Hostinger Managed Apps.

This provides protection within the supported n8n HTTP
request mechanism.

### Environment Configuration

```env
N8N_SSRF_PROTECTION_ENABLED=true
N8N_SSRF_BLOCKED_IP_RANGES=default
```

| Variable | Value | Purpose |
|---|---|---|
| N8N_SSRF_PROTECTION_ENABLED | true | Enable SSRF protection |
| N8N_SSRF_BLOCKED_IP_RANGES | default | Use default restricted IP ranges |

The application was redeployed after the environment
variables were configured.

### Security Architecture

```mermaid
flowchart TD
    A[User Submitted Email]
    B[Extract Email Domain]
    C[Construct Website URL]
    D[n8n SSRF Protection]
    E{Destination Allowed?}
    F[Public Website Request]
    G[Block Restricted Request]

    A --> B
    B --> C
    C --> D
    D --> E
    E -->|Yes| F
    E -->|No| G
```

### SSRF Testing

A temporary n8n workflow was created using:

- Manual Trigger
- HTTP Request

The HTTP Request node was configured to access the
following restricted destination:

```text
http://127.0.0.1:5678
```

### Actual Test Result

```text
The request was blocked because it resolves to a
restricted IP address.

The target 127.0.0.1 is not allowed. This is a security
measure to prevent Server-Side Request Forgery (SSRF).
```

### Test Measurements

| Metric | Result |
|---|---|
| Restricted destination | 127.0.0.1 |
| HTTP Request execution time | 21 ms |
| Request result | Blocked |
| SSRF protection | Confirmed active |

The test confirmed that n8n's HTTP Request node
rejects the tested loopback destination.

### Limitations

The loopback test does not independently verify every
private network range, redirect scenario, DNS rebinding
scenario, or third-party community node.

Additional network-level controls and third-party node
security verification are required before public deployment.

### Benefits

- Reduced risk of unauthorized internal network access.
- Native HTTP request destination protection.
- Reduced reliance on custom security code.
- Improved infrastructure security.

---

## 6.4 — Concurrency Protection (06B.3)

### Problem

Multiple simultaneous enrichment requests could consume
significant server resources and external API credits.

Without execution limits, excessive concurrent requests
could negatively affect application stability.

### Solution

LeadFlow configures n8n's production execution concurrency
limit through Hostinger environment variables.

```env
N8N_CONCURRENCY_PRODUCTION_LIMIT=5
```

### Configuration

| Setting | Value |
|---|---|
| Maximum concurrent production executions | 5 |
| Additional executions | Queued in regular execution mode |
| Configuration scope | n8n instance |

### Execution Behavior

For example, if eight requests arrive simultaneously:

- Up to five executions can be processed concurrently.
- The remaining three executions are queued.
- Queued executions begin when execution capacity becomes
  available.

```mermaid
flowchart TD
    A[Incoming Requests]
    B[Concurrency Controller]
    C[Active Executions]
    D[Execution Queue]

    A --> B
    B -->|Available Capacity| C
    B -->|Capacity Reached| D
    D -->|Capacity Available| C
```

### Concurrency vs. Rate Limiting

Concurrency protection limits the number of simultaneous
executions.

Rate limiting restricts the number of requests an
application or user can submit during a specified period.

These are separate security and reliability mechanisms.

### Planned Application-Level Rate Limits

The following initial limits are proposed for the
Go application backend:

| Setting | Proposed Value |
|---|---|
| Requests per minute per user | 30 |
| Requests per day per user | 1,000 |
| Rate limit response | HTTP 429 |
| Usage tracking | PostgreSQL |

These limits have not yet been implemented.

### Benefits

- Controlled simultaneous workload.
- Reduced risk of server overload.
- Improved execution capacity management.
- Preparation for application-level usage controls.

### Limitations

Concurrency protection does not prevent unlimited queued
requests or enforce individual user quotas.

The configuration was applied, but concurrency enforcement
under load has not been independently tested.

---

## 6.5 — Database Error Handling (06C.1)

### Problem

Previously, PostgreSQL node failures could terminate the
enrichment workflow without returning a consistent API
response.

Potential database failures include:

- Temporary database unavailability.
- Connection failures.
- Database authentication failures.
- SQL execution errors.
- Database timeouts.

### Solution

All five PostgreSQL nodes were configured to use a
separate error output.

### Updated PostgreSQL Nodes

| Node | Error Configuration |
|---|---|
| Lookup Existing Lead | Continue using error output |
| Lookup Existing Company | Continue using error output |
| Upsert Consumer Lead | Continue using error output |
| Upsert Company | Continue using error output |
| Upsert B2B Lead | Continue using error output |

The underlying n8n configuration is:

```json
{
    "onError": "continueErrorOutput"
}
```

All five error outputs connect to a shared response node.

```text
Respond 503: Database Unavailable
```

### Error Response

HTTP Response Code: 503

```json
{
    "status": "error",
    "reason": "database_unavailable",
    "message": "The service is temporarily unavailable."
}
```

### Error Handling Architecture

```mermaid
flowchart TD
    A[Lookup Existing Lead]
    B[Lookup Existing Company]
    C[Upsert Consumer Lead]
    D[Upsert Company]
    E[Upsert B2B Lead]
    F[Respond 503: Database Unavailable]

    A -->|Error| F
    B -->|Error| F
    C -->|Error| F
    D -->|Error| F
    E -->|Error| F
```

Existing successful execution paths remain unchanged.

### Security Considerations

Internal database errors should not be exposed directly
to API consumers.

The standardized response avoids intentionally exposing:

- SQL statements.
- Database credentials.
- Database connection details.
- Internal table structures.
- Detailed infrastructure error messages.

Internal execution details remain available for debugging
through n8n execution logs.

### Testing Status

All five PostgreSQL error configurations and connections
were reviewed in the exported workflow JSON.

A simulated database failure test was intentionally deferred.

| Verification | Status |
|---|---|
| Error output configuration | Verified |
| Error output connections | Verified |
| HTTP 503 response configuration | Verified |
| Simulated SQL failure | Deferred |
| Actual database outage | Deferred |

### Limitations

For the MVP, all PostgreSQL node failures are represented
using HTTP 503.

Future improvements may distinguish temporary database
unavailability from internal SQL or application errors.

---

## 6.6 — DNS Error Handling (06C.2)

### Problem

The original DNS lookup implementation treated every DNS
lookup failure as an invalid MX record.

However, temporary DNS service failures do not necessarily
mean that an email domain is invalid.

This could result in legitimate leads being incorrectly
rejected during temporary DNS outages.

### Solution

The `DNS MX & Provider Lookup` node was updated to
distinguish invalid domains from other DNS lookup failures.

### Updated DNS Output

| Field | Purpose |
|---|---|
| domain | Extracted email domain |
| hasMxRecord | Indicates valid MX records |
| mxRecords | List of MX exchanges |
| emailProvider | Detected email provider |
| dnsError | Indicates DNS lookup failure |
| dnsErrorCode | Underlying DNS error code |

### DNS Error Classification

The following error codes are treated as invalid domain
or missing MX record conditions:

| Error Code | Meaning |
|---|---|
| ENOTFOUND | Domain not found |
| ENODATA | Requested DNS records unavailable |
| EBADNAME | Invalid DNS name |

Other DNS errors are routed through a separate service
failure path.

### Error Classification Logic

```javascript
catch (err) {
    hasMxRecord = false;
    dnsErrorCode = err.code || 'UNKNOWN';

    const invalidDomainErrors = [
        'ENOTFOUND',
        'ENODATA',
        'EBADNAME'
    ];

    if (!invalidDomainErrors.includes(dnsErrorCode)) {
        dnsError = true;
    }
}
```

This is a conservative classification policy intended to
avoid incorrectly rejecting leads during unexpected DNS
lookup failures.

### Null MX Handling

Some domains explicitly publish a null MX record to
indicate that they do not accept email.

The DNS lookup implementation now filters out empty
and null MX exchanges.

```javascript
const validRecords = records.filter(
    record =>
        record.exchange &&
        record.exchange !== '.'
);

hasMxRecord =
    validRecords.length > 0 &&
    validRecords.length === records.length;
```

This also rejects mixed null and non-null MX configurations.

### DNS Failure Decision Node

A new IF node was added:

```text
DNS Lookup Failed?
```

The condition checks:

```javascript
{{ $json.dnsError }}
```

If true, the workflow returns a DNS service error.

Otherwise, the workflow continues to the existing
`Has Valid MX?` node.

### DNS Service Error Response

A new response node was added:

```text
Respond 503: DNS Unavailable
```

HTTP Response Code: 503

```json
{
    "status": "error",
    "reason": "dns_unavailable",
    "message": "Email validation is temporarily unavailable."
}
```

### Invalid MX Response

HTTP Response Code: 400

```json
{
    "status": "rejected",
    "reason": "invalid_mx"
}
```

### Updated DNS Workflow

```mermaid
flowchart TD
    A[Extract Domain]
    B[DNS MX and Provider Lookup]
    C{DNS Lookup Failed?}
    D[Respond 503: DNS Unavailable]
    E{Has Valid MX?}
    F[Respond 400: Invalid MX]
    G[Is Consumer Email?]

    A --> B
    B --> C
    C -->|Yes| D
    C -->|No| E
    E -->|No| F
    E -->|Yes| G
```

### Integration Testing

Two basic DNS validation scenarios were tested.

#### Test 1 — Nonexistent Domain

Request:

```json
{
    "name": "DNS Test",
    "email": "test@nonexistent.invalid"
}
```

Actual response:

```json
{
    "status": "rejected",
    "reason": "invalid_mx"
}
```

Result: Passed.

#### Test 2 — Valid Email Domain

A valid Gmail-domain request was submitted to the
enrichment API.

Result: Successful lead processing was confirmed.

### Limitations

- Actual DNS service outages were not simulated.
- Null MX handling was implemented but not independently
  runtime-tested.
- LeadFlow currently requires explicit MX records.
- Some legitimate email domains may support implicit MX
  delivery without publishing explicit MX records.
- MX validation does not confirm individual mailbox existence.

---

## 6.7 — Standardized API Error Responses

LeadFlow now supports separate response categories for
invalid input, authentication failures, and infrastructure
errors.

### HTTP Status Codes

| HTTP Code | Meaning | Implementation |
|---|---|---|
| 200 | Request processed | Implemented |
| 400 | Invalid input or MX records | Implemented |
| 401 / 403 | Authentication rejected | Native n8n authentication |
| 429 | Rate limit exceeded | Planned in Go |
| 500 | Unexpected internal failure | General platform handling |
| 503 | Database or DNS failure | Implemented |

### Error Reasons

| Reason | HTTP Code |
|---|---|
| invalid_email | 400 |
| invalid_name | 400 |
| invalid_mx | 400 |
| database_unavailable | 503 |
| dns_unavailable | 503 |
| rate_limit_exceeded | 429 - Planned |

### Rejected Request Structure

```json
{
    "status": "rejected",
    "reason": "invalid_email"
}
```

### Infrastructure Error Structure

```json
{
    "status": "error",
    "reason": "database_unavailable",
    "message": "The service is temporarily unavailable."
}
```

Authentication errors are handled by n8n and may use
a different response structure.

Website extraction failures continue to use the existing
company enrichment status system.

---

## 6.8 — Complete Security Configuration

### Hostinger Environment Variables

The following environment variables were added during
Stage 06:

```env
N8N_SSRF_PROTECTION_ENABLED=true
N8N_SSRF_BLOCKED_IP_RANGES=default
N8N_CONCURRENCY_PRODUCTION_LIMIT=5
```

### Credential Configuration

| Credential | Purpose |
|---|---|
| LeadFlow API Authentication | Internal webhook authentication |
| PostgreSQL Account | Database access |
| Oxylabs AI Studio Account | AI-assisted website enrichment |

Actual credentials and API keys must never be included
in public documentation or committed to version control.

### Database Changes

No PostgreSQL schema changes were required during Stage 06.

---

## 6.9 — Updated Workflow Architecture

```mermaid
flowchart TD
    A[Authenticated Webhook]
    B[Normalize and Check Syntax]
    C{Valid Input?}
    D[Respond 400: Invalid Input]
    E[Lookup Existing Lead]
    F{Valid Lead Cache?}
    G[Return Cached Lead]
    H[Extract Domain]
    I[DNS MX and Provider Lookup]
    J{DNS Lookup Failed?}
    K[Respond 503: DNS Unavailable]
    L{Has Valid MX?}
    M[Respond 400: Invalid MX]
    N{Consumer Email?}
    O[Upsert Consumer Lead]
    P[Return Consumer Response]
    Q[Lookup Existing Company]
    R{Valid Company Cache?}
    S[Protected HTTP Website Request]
    T[Direct or Hybrid Company Enrichment]
    U[Upsert Company]
    V[Upsert B2B Lead]
    W[Return B2B Response]
    X[Respond 503: Database Unavailable]

    A --> B
    B --> C
    C -->|No| D
    C -->|Yes| E

    E --> F
    F -->|Yes| G
    F -->|No| H

    H --> I
    I --> J
    J -->|Yes| K
    J -->|No| L

    L -->|No| M
    L -->|Yes| N

    N -->|Yes| O
    O --> P

    N -->|No| Q
    Q --> R

    R -->|Yes| V
    R -->|No| S

    S --> T
    T --> U
    U --> V
    V --> W

    E -.->|Error| X
    Q -.->|Error| X
    O -.->|Error| X
    U -.->|Error| X
    V -.->|Error| X
```

---

## 6.10 — Integration Testing Summary

| Test Case | Result |
|---|---|
| API authentication | User confirmed working |
| Authorized request processing | Passed |
| Valid input processing | Passed |
| Incorrect input data types | Passed |
| Invalid email rejection | Passed |
| Missing name rejection | Implemented |
| Input length restrictions | Implemented |
| Restricted loopback HTTP request | Passed |
| Public website regression after SSRF configuration | Not independently confirmed |
| Concurrency configuration | Applied |
| Concurrency load testing | Deferred |
| Database error output configuration | Verified |
| Database error response runtime testing | Deferred |
| Nonexistent email domain rejection | Passed |
| Valid Gmail domain processing | Passed |
| Null MX handling | Implemented |
| Temporary DNS outage handling | Implemented; runtime test deferred |

---

## 6.11 — Known Limitations and Deferred Tasks

The following tasks remain outside the completed
Stage 06 MVP development scope:

- Application-level user authentication.
- Per-user rate limiting.
- Daily usage quotas.
- Persistent usage tracking.
- Request body size enforcement.
- Database outage runtime testing.
- DNS outage runtime testing.
- Concurrency load testing.
- Comprehensive SSRF edge-case testing.
- Third-party community node security verification.
- Network-level access restrictions.
- Prevention of direct unauthorized webhook access.
- User-specific data ownership and authorization.
- Centralized application logging.
- Comprehensive standardized internal error handling.
- Failed enrichment retry cooldown testing.

These tasks will be addressed during application backend
development and production deployment.

Stage 06 completion does not indicate that the application
is fully production-ready.

---

## 6.12 — Stage 06 Completion Summary

Stage 06 introduced security and reliability controls
to the LeadFlow enrichment engine.

### Completed Implementation

- Private API key authentication.
- Secure credential management.
- Strict input type validation.
- Required name and email fields.
- Input length restrictions.
- Native n8n SSRF protection.
- Production execution concurrency configuration.
- Centralized PostgreSQL error routing.
- DNS error classification.
- Null MX handling.
- Standardized infrastructure error responses.

### Technologies Used

- n8n
- Hostinger Managed Apps
- JavaScript
- PostgreSQL
- Node.js DNS Module
- OpenSSL
- HTTP Header Authentication
- Environment Variables
- Postman

Stage 06 implementation is complete within the defined
MVP development scope.

The enrichment engine will now serve as an internal
service for the LeadFlow application backend.

Additional n8n feature development will be postponed
unless required to resolve integration or security issues.

---

## Next Stage

# Stage 07 — Go Application Backend

The next stage focuses on building LeadFlow's standalone
application backend using Go.

### Planned Objectives

- Establish a maintainable Go project structure.
- Integrate the secured n8n enrichment API.
- Manage application environment variables.
- Implement PostgreSQL database connectivity.
- Implement application-level authentication.
- Implement user-specific data ownership.
- Implement API middleware.
- Implement rate limiting and usage tracking.
- Implement lead management endpoints.
- Prepare the backend for React frontend integration.

The Go backend will serve as the primary application
API, while n8n will remain responsible for the internal
lead enrichment process.

# Stage 07 — Go Backend Development

**Status:** Complete — Local MVP  
**Completion Date:** December 3, 2026

## 07.1 — Project Setup and Configuration

Established the Go backend as the primary application API for LeadFlow.

- Configured the Go development environment using WSL.
- Implemented environment-based configuration using `.env`.
- Created `.env.example` for reproducible development setup.
- Protected credentials from Git commits using `.gitignore`.

## 07.2 — n8n Integration

Implemented a reusable HTTP client that communicates with the existing n8n enrichment workflow.

- Authenticated requests using a server-side API key.
- Implemented request validation and normalization.
- Added HTTP timeouts and redirect protection.
- Forwarded enrichment results to the application client.
- Successfully tested consumer and B2B enrichment.

## 07.3 — PostgreSQL Connectivity

Connected the Go backend to the existing Prisma PostgreSQL database.

- Implemented PostgreSQL connectivity using `pgx`.
- Established a reusable database connection pool.
- Limited the pool to five connections.
- Verified database connectivity during application startup.
- Reused the existing `leads` and `companies` tables.

No additional database tables were required.

## 07.4 — API Development

Implemented the application endpoints required by the frontend dashboard.

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/enrich` | Enrich an individual lead |
| POST | `/api/enrich/bulk` | Enrich multiple leads |
| GET | `/api/leads` | Retrieve saved leads |
| GET | `/api/leads/{id}` | Retrieve individual lead details |
| DELETE | `/api/leads/{id}` | Delete a saved lead |
| GET | `/api/companies` | Retrieve saved companies |
| GET | `/api/companies/{id}` | Retrieve company details |
| GET | `/api/leads/export` | Export saved leads as CSV |
| GET | `/api/stats` | Retrieve dashboard statistics |
| GET | `/api/health` | Verify application health |

Additional capabilities include search, filtering, pagination, and associated company lead counts.

## 07.5 — Middleware and Security

Introduced centralized middleware and application-level protections.

- Global enrichment rate limiting.
- Daily enrichment request quotas.
- Bulk request size restrictions.
- Request logging.
- Panic recovery.
- Server timeouts.
- Request body size restrictions.
- JSON error handling.
- Optional basic access authentication.
- CSV formula injection protection.

The application remains restricted to localhost during development.

## 07.6 — Testing and Validation

Created a reusable Postman regression testing collection containing 14 requests.

Verified functionality includes:

- Application health.
- Database connectivity.
- Dashboard statistics.
- Lead and company retrieval.
- Pagination, searching, and filtering.
- Individual record retrieval.
- CSV export.
- Invalid input rejection.

The regression collection excludes successful live enrichment and destructive deletion requests to avoid unnecessary external API usage and database modifications.

The regression test run was reported successful.

## 07.7 — Project Architecture

- **React:** Planned frontend interface.
- **Go:** Application API, database retrieval, record management, and security.
- **n8n:** Enrichment workflow orchestration.
- **PostgreSQL:** Persistent storage and caching.
- **Oxylabs:** Fallback website intelligence extraction.

## 07.8 — Current Limitations

- Rate limiting is stored in memory and resets when the application restarts.
- Live bulk enrichment and deletion require additional functional testing.
- Production authentication and deployment security require further verification.
- CSV upload will be implemented during frontend development.
- Multi-user management is outside the current MVP scope.

## Stage Outcome

LeadFlow now has a functioning application backend that connects the enrichment engine with persistent lead and company data.

The backend is ready for local frontend integration.

**Next Stage: Stage 08 — Frontend Dashboard Development.**

---

# Stage 08 — Local Frontend & n8n Workflow Polish

**Status:** In Progress — Local MVP  
**Last Updated:** December 3, 2026

## 08.1 — Vanilla Frontend Integration

Built a lightweight, zero-dependency frontend (`frontend/index.html`, `frontend/script.js`, `frontend/styles.css`, `frontend/docs.html`, `frontend/docs.js`) wired to the Go backend.

- Connected the enrichment form to `POST http://127.0.0.1:8080/api/enrich`.
- Added local CORS support in `backend/main.go` and `backend/middleware.go` for `http://127.0.0.1:5500` and `http://localhost:5500` on `/api/enrich`.
- Rendered lead profile, email domain/provider, enrichment status, and B2B company intelligence using safe DOM construction (`textContent`).

## 08.2 — n8n Workflow Layout & Reliability Polish

Reviewed and updated the **Lead Flow** n8n workflow (`ttFxqYwTzOJp6PzG`) via the n8n MCP server (saved as draft, pending publish):

- **Top-to-bottom canvas layout:** Repositioned all 29 nodes vertically (`y = 0` to `4400`) with the happy path down the center, consumer path on the left, and 4xx/5xx/Oxylabs fallback branches on the right.
- **Node groups & metadata:** Organized linear stages into 4 groups (`Input Validation`, `DNS MX Lookup`, `Direct HTTP Extraction`, `Oxylabs Fallback`), added a workflow description, and tagged the workflow (`leadflow`, `api`, `enrichment`).
- **Naming consistency:** Renamed `Respond to Webhook` to `Respond 503: DNS Unavailable`.
- **Transient-failure retries:** Enabled `retryOnFail` (`maxTries: 2`) on `Fetch Homepage (Free HTTP)`, `Scrape Fallback (Oxylabs JSON)`, and all 5 PostgreSQL nodes.
- **Direct-HTTP sanitization:** Added `cleanAddress` and `cleanEmail` (and aligned the `instagramUrl` regex) in `Normalize Company Intelligence` so the direct-HTTP path sanitizes JSON-LD output consistently with `Combine and Normalize Intelligence`.

## 08.3 — Portfolio UI Polish & Split Deployment

**Updated:** December 4, 2026

- **UI & Docs Viewer:** Updated the frontend (`frontend/index.html`, `frontend/styles.css`, `frontend/docs.html`, `frontend/docs.js`) with a white-and-orange theme, tech-stack SVG badges, a permanent two-column lookup/results layout, and Mermaid diagram rendering for `doc.md`.
- **Split Deployment Architecture:** Added `backend/Dockerfile` and environment-driven `BIND_ADDR`, `ALLOWED_HOSTS`, `ALLOWED_ORIGINS`, and `FRONTEND_DIR` in `backend/main.go` and `backend/middleware.go`. Kept `/api/enrich` and `/api/health` public for the live demo while protecting `/api/leads*`, `/api/companies*`, `/api/stats`, and `/api/enrich/bulk` with HTTP Basic Auth.
- **Production Hosting:** Deployed the Go backend on Render (`https://lead-enrichment-kuls.onrender.com`) and the static frontend on Hostinger (`https://leadflow.builtbyhamad.com`).

## 08.4 — Free Enrichment Expansion (Step 1)

Extended the n8n workflow (`ttFxqYwTzOJp6PzG`), Go API (`backend/companies.go`, `backend/leads.go`), and frontend (`frontend/script.js`) to extract six additional fields without adding paid APIs:

- **`is_role_email` (`leads`):** Flags generic role inboxes (`info@`, `sales@`, `support@`, etc.) in `Normalize & Check Syntax`.
- **`domain_registered_at` (`companies`):** Added an `RDAP Domain Age` HTTP Request node (`rdap.org/domain/...`, 5s timeout, `continueRegularOutput`) on the uncached B2B branch.
- **`services` (`companies`):** Extracts up to 8 services/offerings from JSON-LD `makesOffer`/`hasOfferCatalog`, headings, and nav links, filtering generic navigation items.
- **`tech_stack` (`companies`):** Detects platforms and tools (WordPress, Shopify, Webflow, HubSpot, Stripe, PayPal, Klaviyo, Google Analytics, Meta Pixel, etc.) from `script[src]` and `meta[name="generator"]`.
- **`contact_email` (`companies`):** Extracts `mailto:` links from the homepage, preferring same-domain addresses and skipping `noreply@`/`donotreply@`.
- **`founded_year` (`companies`):** Parses JSON-LD `foundingDate` first, falling back to a `founded` / `since` / `est.` regex scan.
- **Safe `jsonb` Upserts:** Updated `Upsert Company` so empty `services` or `tech_stack` arrays do not overwrite previously enriched arrays.

