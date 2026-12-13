import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { SelectedKnowledgeProvider } from "@/context/SelectedKnowledgeContext";
import DashboardPage from "@/pages/DashboardPage";

const services = vi.hoisted(() => ({
    getNotes: vi.fn(),
    getDocuments: vi.fn(),
}));

vi.mock("@/services/noteService", () => ({ getNotes: services.getNotes }));
vi.mock("@/services/documentService", () => ({ getDocuments: services.getDocuments }));

// The chat has its own tests.
vi.mock("@/components/dashboard/ChatPanel", () => ({ default: () => null }));

// The syntax highlighter ships ESM files that the test runner cannot load.
vi.mock("@/components/common/MarkdownViewer", () => ({
    default: ({ content }: { content: string }) => <div>{content}</div>,
}));

const notes = [
    { id: 1, title: "Roadmap", content: "Roadmap body" },
    { id: 2, title: "Meeting", content: "Meeting body" },
];

const documents = [
    { id: 3, name: "guide.pdf", type: ".pdf", content: "Guide body", created_at: "" },
];

function renderPage() {
    render(
        <MemoryRouter>
            <SelectedKnowledgeProvider>
                <DashboardPage />
            </SelectedKnowledgeProvider>
        </MemoryRouter>,
    );
}

function viewer() {
    return within(
        screen.getByRole("heading", { name: /^CURRENT/ }).closest("section")!,
    );
}

describe("DashboardPage", () => {

    beforeEach(() => {
        vi.clearAllMocks();
        vi.spyOn(console, "error").mockImplementation(() => {});
        services.getNotes.mockResolvedValue(notes);
        services.getDocuments.mockResolvedValue(documents);
    });

    it("lists notes and documents and opens the first note", async () => {
        renderPage();

        expect(await screen.findByRole("button", { name: "guide.pdf" })).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "Meeting" })).toBeInTheDocument();
        expect(viewer().getByText("Roadmap body")).toBeInTheDocument();
    });

    it("opens the first document when there are no notes", async () => {
        services.getNotes.mockResolvedValue([]);

        renderPage();

        expect(await screen.findByText("Guide body")).toBeInTheDocument();
        expect(screen.getByRole("heading", { name: "CURRENT DOCUMENT" })).toBeInTheDocument();
    });

    it("opens the item chosen with the mouse or the keyboard", async () => {
        renderPage();

        await userEvent.click(await screen.findByRole("button", { name: "guide.pdf" }));
        expect(viewer().getByText("Guide body")).toBeInTheDocument();

        screen.getByRole("button", { name: "Meeting" }).focus();
        await userEvent.keyboard("{Enter}");
        expect(viewer().getByText("Meeting body")).toBeInTheDocument();
    });

    it("filters the list by name and says when nothing matches", async () => {
        renderPage();
        const search = await screen.findByRole("textbox", { name: "Search knowledge" });
        await screen.findByRole("button", { name: "Roadmap" });

        await userEvent.type(search, "GUIDE");

        expect(screen.getByRole("button", { name: "guide.pdf" })).toBeInTheDocument();
        expect(screen.queryByRole("button", { name: "Roadmap" })).not.toBeInTheDocument();

        await userEvent.type(search, "zzz");

        expect(screen.getByText("No results")).toBeInTheDocument();
    });

    it("invites the user to add content when there is none", async () => {
        services.getNotes.mockResolvedValue([]);
        services.getDocuments.mockResolvedValue([]);

        renderPage();

        expect(await screen.findByText("Nothing here yet")).toBeInTheDocument();
        expect(screen.getByRole("link", { name: "New note" })).toHaveAttribute("href", "/notes");
    });

    it("shows a load error and recovers on retry", async () => {
        services.getNotes.mockRejectedValueOnce(new Error("boom"));

        renderPage();

        await userEvent.click(await screen.findByRole("button", { name: "Try again" }));

        expect(await screen.findByRole("button", { name: "Roadmap" })).toBeInTheDocument();
        expect(screen.queryByText("Failed to load knowledge base.")).not.toBeInTheDocument();
    });

    it("switches to the note tab after an item is chosen", async () => {
        renderPage();

        await userEvent.click(await screen.findByRole("button", { name: "Meeting" }));

        expect(screen.getByRole("tab", { name: "Note" })).toHaveAttribute("aria-selected", "true");
    });
});
