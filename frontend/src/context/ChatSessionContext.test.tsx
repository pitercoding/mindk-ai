import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { ApiError } from "@/api/client";
import { useChatSession } from "@/context/chat-session-context";
import { ChatSessionProvider } from "@/context/ChatSessionContext";

const api = vi.hoisted(() => ({
    ask: vi.fn(),
    getMessagesBySession: vi.fn(),
    getSessions: vi.fn(),
    updateSession: vi.fn(),
    deleteSession: vi.fn(),
}));

vi.mock("@clerk/react", () => ({
    useAuth: () => ({ isLoaded: true, isSignedIn: true }),
}));

vi.mock("@/services/chatService", () => ({ ask: api.ask }));

vi.mock("@/services/chatMessageService", () => ({
    getMessagesBySession: api.getMessagesBySession,
}));

vi.mock("@/services/chatSessionService", () => ({
    getSessions: api.getSessions,
    updateSession: api.updateSession,
    deleteSession: api.deleteSession,
}));

const session = { id: 9, title: "Old chat", mode: "knowledge" as const };

const history = [{
    id: 1,
    session_id: 9,
    role: "assistant",
    content: "From the guide.",
    created_at: "2026-01-01T00:00:00Z",
    sources: [{ document_id: 3, name: "guide.pdf", score: 0.5 }],
}];

function Probe() {
    const chat = useChatSession();

    return (
        <>
            <button type="button" onClick={() => chat.selectSession(9)}>Open</button>
            <button type="button" onClick={chat.newChat}>New</button>
            <button type="button" onClick={() => chat.sendMessage("Hi", { mode: "knowledge", title: "Hi" })}>
                Send
            </button>
            <button type="button" onClick={() => chat.deleteSession(9)}>Delete</button>
            <button type="button" onClick={() => chat.removeNoteSessions(4)}>Drop note</button>

            <p data-testid="titles">{chat.sessions.map((item) => item.title).join(", ")}</p>

            <p data-testid="current">{chat.currentSessionId ?? "none"}</p>
            <p data-testid="sending">{String(chat.isSending)}</p>
            <ul>
                {chat.messages.map((message) => (
                    <li key={message.id}>
                        {message.role}: {message.content}
                        {message.sources?.map((source) => ` [${source.name}]`)}
                    </li>
                ))}
            </ul>
        </>
    );
}

function renderProvider() {
    render(
        <ChatSessionProvider>
            <Probe />
        </ChatSessionProvider>,
    );
}

function click(name: string) {
    return userEvent.click(screen.getByRole("button", { name }));
}

function messages() {
    return screen.queryAllByRole("listitem").map((item) => item.textContent);
}

describe("ChatSessionProvider", () => {

    beforeEach(() => {
        vi.resetAllMocks();
        vi.spyOn(console, "error").mockImplementation(() => {});
        api.getSessions.mockResolvedValue([session]);
        api.getMessagesBySession.mockResolvedValue(history);
    });

    it("restores the history of a conversation, sources included", async () => {
        renderProvider();

        await click("Open");

        expect(messages()).toEqual(["assistant: From the guide. [guide.pdf]"]);
    });

    it("adds the answer and adopts the conversation created for it", async () => {
        api.ask.mockResolvedValue({ answer: "Hello!", session_id: 12 });
        renderProvider();

        await click("Send");

        expect(api.ask).toHaveBeenCalledWith(
            expect.objectContaining({ session_id: 0, message: "Hi", mode: "knowledge", title: "Hi" }),
        );
        expect(messages()).toEqual(["user: Hi", "assistant: Hello!"]);
        expect(screen.getByTestId("current")).toHaveTextContent("12");
        // Once on sign in, once to show the new conversation in the sidebar.
        expect(api.getSessions).toHaveBeenCalledTimes(2);
    });

    it("keeps the question and explains why it was not answered", async () => {
        api.ask.mockRejectedValue(new ApiError(429));
        renderProvider();

        await click("Send");

        expect(messages()).toEqual([
            "user: Hi",
            "assistant: Too many requests. Wait a minute and try again.",
        ]);
        expect(screen.getByTestId("sending")).toHaveTextContent("false");
    });

    it("drops an answer that arrives after the user started a new chat", async () => {
        let answer: (value: unknown) => void = () => {};
        api.ask.mockReturnValue(new Promise((resolve) => { answer = resolve; }));
        renderProvider();

        await click("Send");
        await click("New");
        await act(async () => answer({ answer: "Too late", session_id: 12 }));

        expect(messages()).toEqual([]);
        expect(screen.getByTestId("current")).toHaveTextContent("none");
    });

    it("clears the chat when the open conversation is deleted", async () => {
        api.deleteSession.mockResolvedValue(undefined);
        renderProvider();

        await click("Open");
        await click("Delete");

        expect(messages()).toEqual([]);
        expect(screen.getByTestId("current")).toHaveTextContent("none");
    });

    it("forgets the conversations of a deleted note and leaves the open one", async () => {
        api.getSessions.mockResolvedValue([
            { id: 9, title: "About the note", mode: "note", note_id: 4 },
            { id: 10, title: "General", mode: "knowledge" },
        ]);
        renderProvider();

        await click("Open");
        await click("Drop note");

        expect(screen.getByTestId("titles")).toHaveTextContent(/^General$/);
        expect(screen.getByTestId("current")).toHaveTextContent("none");
        expect(messages()).toEqual([]);
    });
});
