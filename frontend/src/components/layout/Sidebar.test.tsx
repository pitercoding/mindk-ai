import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";

import Sidebar from "@/components/layout/Sidebar";
import { ToastContext, type ToastApi } from "@/context/toast-context";

const chatSession = vi.hoisted(() => ({
    sessions: [{ id: 1, title: "Project ideas" }],
    isLoadingSessions: false,
    sessionsError: null,
    currentSessionId: null,
    newChat: vi.fn(),
    selectSession: vi.fn(),
    renameSession: vi.fn(),
    deleteSession: vi.fn(),
}));

vi.mock("@/context/chat-session-context", () => ({
    useChatSession: () => chatSession,
}));

const toast: ToastApi = {
    success: vi.fn(),
    error: vi.fn(),
    info: vi.fn(),
    warning: vi.fn(),
};

function renderSidebar() {
    render(
        <MemoryRouter>
            <ToastContext.Provider value={toast}>
                <Sidebar isOpen onClose={vi.fn()} />
            </ToastContext.Provider>
        </MemoryRouter>,
    );

    return screen.getByRole("button", { name: "Actions for Project ideas" });
}

async function openWithKeyboard() {
    const toggle = renderSidebar();

    toggle.focus();
    await userEvent.keyboard("{Enter}");

    return toggle;
}

describe("Sidebar conversation menu", () => {

    beforeEach(() => {
        vi.clearAllMocks();
    });

    it("moves focus into the menu and between its actions", async () => {
        const toggle = await openWithKeyboard();

        expect(toggle).toHaveAttribute("aria-expanded", "true");
        expect(screen.getByRole("button", { name: "Rename" })).toHaveFocus();

        await userEvent.tab();

        expect(screen.getByRole("button", { name: "Delete" })).toHaveFocus();
    });

    it("closes on Escape and gives focus back to the toggle", async () => {
        const toggle = await openWithKeyboard();

        await userEvent.keyboard("{Escape}");

        expect(screen.queryByRole("button", { name: "Rename" })).not.toBeInTheDocument();
        expect(toggle).toHaveFocus();
        expect(toggle).toHaveAttribute("aria-expanded", "false");
    });

    it("closes when tabbing past the last action", async () => {
        await openWithKeyboard();

        await userEvent.tab();
        await userEvent.tab();

        expect(screen.queryByRole("button", { name: "Delete" })).not.toBeInTheDocument();
    });
});

describe("Sidebar navigation", () => {

    it("announces only Links as coming soon", () => {
        renderSidebar();

        expect(screen.getByText("Links")).toBeInTheDocument();
        expect(screen.getAllByText("Soon")).toHaveLength(1);
        expect(screen.queryByText("PDFs")).not.toBeInTheDocument();
        expect(screen.queryByText("Settings")).not.toBeInTheDocument();
    });
});
