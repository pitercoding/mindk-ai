import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import Chat from "@/components/chat/Chat";
import { ToastContext, type ToastApi } from "@/context/toast-context";

import type { Message } from "@/types/message";

// The syntax highlighter ships ESM files that the test runner cannot load.
vi.mock("@/components/common/MarkdownViewer", () => ({
    default: ({ content }: { content: string }) => <div>{content}</div>,
}));

const toast: ToastApi = {
    success: vi.fn(),
    error: vi.fn(),
    info: vi.fn(),
    warning: vi.fn(),
};

const onSend = vi.fn();

function renderChat(props: Partial<Parameters<typeof Chat>[0]> = {}) {
    render(
        <ToastContext.Provider value={toast}>
            <Chat
                messages={[]}
                isSending={false}
                isLoadingMessages={false}
                onSend={onSend}
                mode="knowledge"
                {...props}
            />
        </ToastContext.Provider>,
    );
}

const answer: Message = {
    id: 2,
    role: "assistant",
    content: "It uses REST.",
    sources: [{ document_id: 3, name: "guide.pdf", score: 0.824 }],
};

describe("Chat", () => {

    beforeEach(() => {
        vi.clearAllMocks();
        // jsdom does not implement it.
        Element.prototype.scrollIntoView = vi.fn();
    });

    it("sends a suggested question from the empty state", async () => {
        renderChat({ mode: "note" });

        await userEvent.click(screen.getByRole("button", { name: "Summarize this note" }));

        expect(onSend).toHaveBeenCalledWith("Summarize this note");
    });

    it("sends on Enter, keeps Shift+Enter as a new line and clears the field", async () => {
        renderChat();
        const input = screen.getByRole("textbox", { name: "Message" });

        await userEvent.type(input, "first{Shift>}{Enter}{/Shift}second{Enter}");

        expect(onSend).toHaveBeenCalledExactlyOnceWith("first\nsecond");
        expect(input).toHaveValue("");
    });

    it("does not send a blank message", async () => {
        renderChat();

        await userEvent.type(screen.getByRole("textbox", { name: "Message" }), "   {Enter}");

        expect(onSend).not.toHaveBeenCalled();
    });

    it("shows who wrote each message and the sources of an answer", () => {
        renderChat({
            messages: [{ id: 1, role: "user", content: "How does it talk?" }, answer],
        });

        expect(screen.getByText("You")).toBeInTheDocument();
        expect(screen.getByText("MindK AI")).toBeInTheDocument();
        expect(screen.getByText("guide.pdf")).toBeInTheDocument();
        expect(screen.getByText("82%")).toBeInTheDocument();
    });

    it("copies an answer", async () => {
        const user = userEvent.setup();
        renderChat({ messages: [answer] });

        await user.click(screen.getByRole("button", { name: "Copy answer" }));

        expect(await navigator.clipboard.readText()).toBe("It uses REST.");
        expect(screen.getByRole("button", { name: "Copied" })).toBeInTheDocument();
    });

    it("labels an error as coming from the system, with nothing to copy", () => {
        renderChat({
            messages: [{ id: 1, role: "assistant", content: "Failed.", status: "error" }],
        });

        expect(screen.getByText("System")).toBeInTheDocument();
        expect(screen.queryByRole("button", { name: "Copy answer" })).not.toBeInTheDocument();
    });

    it("blocks new messages while an answer is pending", () => {
        renderChat({ messages: [answer], isSending: true });

        expect(screen.getByRole("status", { name: "MindK AI is thinking" })).toBeInTheDocument();
        expect(screen.getByRole("textbox", { name: "Message" })).toBeDisabled();
        expect(screen.getByRole("button", { name: "Send" })).toBeDisabled();
    });

    it("shows a loading state while the history arrives", () => {
        renderChat({ isLoadingMessages: true });

        expect(screen.getByText("Loading messages")).toBeInTheDocument();
        expect(screen.queryByText("Ask anything about your knowledge base")).not.toBeInTheDocument();
    });
});
