import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { useChatSession } from "@/context/chat-session-context";
import { ChatSessionProvider } from "@/context/ChatSessionContext";

vi.mock("@clerk/react", () => ({
    useAuth: () => ({ isLoaded: true, isSignedIn: true }),
}));

vi.mock("@/services/chatService", () => ({ ask: vi.fn() }));

vi.mock("@/services/chatMessageService", () => ({
    getMessagesBySession: vi.fn().mockResolvedValue([
        {
            id: 1,
            session_id: 9,
            role: "assistant",
            content: "From the guide.",
            created_at: "2026-01-01T00:00:00Z",
            sources: [{ document_id: 3, name: "guide.pdf", score: 0.5 }],
        },
    ]),
}));

vi.mock("@/services/chatSessionService", () => ({
    getSessions: vi.fn().mockResolvedValue([]),
    updateSession: vi.fn(),
    deleteSession: vi.fn(),
}));

function Probe() {
    const { messages, selectSession } = useChatSession();

    return (
        <>
            <button type="button" onClick={() => selectSession(9)}>Open</button>
            {messages.flatMap((message) => message.sources ?? []).map((source) => (
                <span key={source.document_id}>{source.name}</span>
            ))}
        </>
    );
}

describe("ChatSessionProvider", () => {

    it("restores the sources of a reopened conversation", async () => {
        render(
            <ChatSessionProvider>
                <Probe />
            </ChatSessionProvider>,
        );

        await userEvent.click(screen.getByRole("button", { name: "Open" }));

        expect(await screen.findByText("guide.pdf")).toBeInTheDocument();
    });
});
