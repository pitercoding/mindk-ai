import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

import ChatPanel from "@/components/dashboard/ChatPanel";

import { useSelectedKnowledge } from "@/context/selected-knowledge-context";

import type { KnowledgeSelection } from "@/types/knowledge";

const sendMessage = vi.fn();

// The syntax highlighter ships ESM files that the test runner cannot load, and
// these tests render no messages.
vi.mock("@/components/common/MarkdownViewer", () => ({
    default: () => null,
}));

vi.mock("@/context/chat-session-context", () => ({
    useChatSession: () => ({
        currentSessionId: null,
        currentSession: null,
        messages: [],
        isSending: false,
        isLoadingMessages: false,
        sendMessage,
    }),
}));

vi.mock("@/context/selected-knowledge-context", () => ({
    useSelectedKnowledge: vi.fn(),
}));

const note: KnowledgeSelection = {
    type: "note",
    item: { id: 7, title: "Go", content: "Go is compiled" },
};

const guide: KnowledgeSelection = {
    type: "document",
    item: { id: 3, name: "guide.md", type: ".md", content: "Guide", created_at: "" },
};

function select(selected: KnowledgeSelection) {
    vi.mocked(useSelectedKnowledge).mockReturnValue({
        selected,
        selectNote: vi.fn(),
        selectDocument: vi.fn(),
        clearSelection: vi.fn(),
    });
}

describe("ChatPanel", () => {

    it("falls back to the knowledge base when the selection is no longer a note", async () => {
        const user = userEvent.setup();

        select(note);
        const { rerender } = render(<ChatPanel />);
        await user.click(screen.getByRole("button", { name: "Current Note" }));

        select(guide);
        rerender(<ChatPanel />);
        await user.type(screen.getByRole("textbox"), "Hello{Enter}");

        expect(sendMessage).toHaveBeenCalledWith("Hello", {
            mode: "knowledge",
            noteId: undefined,
            title: undefined,
        });
    });

    it("starts a note conversation with the selected note", async () => {
        const user = userEvent.setup();

        select(note);
        render(<ChatPanel />);
        await user.click(screen.getByRole("button", { name: "Current Note" }));
        await user.type(screen.getByRole("textbox"), "Hello{Enter}");

        expect(sendMessage).toHaveBeenCalledWith("Hello", {
            mode: "note",
            noteId: 7,
            title: "Go",
        });
    });
});
