const docsContent = document.getElementById("docs-content");
const tableOfContents = document.getElementById("table-of-contents");

async function loadDocumentation() {
    try {
        const response = await fetch("./doc.md");

        if (!response.ok) {
            throw new Error("Unable to load documentation.");
        }

        const markdown = await response.text();
        const html = marked.parse(markdown);
        docsContent.innerHTML = DOMPurify.sanitize(html);

        await renderMermaidDiagrams();
        generateTableOfContents();
    } catch (error) {
        docsContent.textContent = "Documentation could not be loaded.";
        console.error(error);
    }
}

async function renderMermaidDiagrams() {
    if (typeof mermaid === "undefined") {
        return;
    }

    const blocks = docsContent.querySelectorAll("pre > code.language-mermaid");
    if (blocks.length === 0) {
        return;
    }

    blocks.forEach((codeBlock) => {
        const pre = codeBlock.parentElement;
        const container = document.createElement("div");
        container.className = "mermaid";
        container.textContent = codeBlock.textContent;
        pre.replaceWith(container);
    });

    mermaid.initialize({
        startOnLoad: false,
        theme: "base",
        themeVariables: {
            primaryColor: "#fff7ed",
            primaryBorderColor: "#ea580c",
            primaryTextColor: "#18181b",
            lineColor: "#71717a",
            secondaryColor: "#f4f4f5",
            tertiaryColor: "#ffffff"
        }
    });

    await mermaid.run({ querySelector: ".mermaid" });
}

function generateTableOfContents() {
    tableOfContents.replaceChildren();

    const headings = docsContent.querySelectorAll("h1, h2, h3");

    headings.forEach((heading, index) => {
        const id = "section-" + index;
        heading.id = id;

        const link = document.createElement("a");
        link.href = "#" + id;
        link.textContent = heading.textContent;
        link.className = "toc-link toc-" + heading.tagName.toLowerCase();

        tableOfContents.appendChild(link);
    });
}

loadDocumentation();
