import { useState } from "react";

import Chat from "@/components/chat/Chat";

import { useChatSession } from "@/context/chat-session-context";
import { useSelectedKnowledge } from "@/context/selected-knowledge-context";

import type { ChatMode } from "@/types/chat-session";
import { toSessionTitle } from "@/utils/text";


export default function ChatPanel() {

    const {
        currentSessionId,
        currentSession,
        messages,
        isSending,
        isLoadingMessages,
        sendMessage,
    } = useChatSession();

    const { selected } = useSelectedKnowledge();

    const selectedNote = selected?.type === "note" ? selected.item : null;

    const [newChatMode, setNewChatMode] = useState<ChatMode>("knowledge");

    const isExistingSession = currentSessionId !== null;
    // A new chat can only use note mode while a note is selected.
    const chatMode: ChatMode =
        currentSession?.mode ?? (selectedNote ? newChatMode : "knowledge");

    async function handleSend(message: string) {

        if (isExistingSession) {
            await sendMessage(message);
            return;
        }

        await sendMessage(message, {
            mode: chatMode,
            noteId: chatMode === "note" ? selectedNote?.id : undefined,
            // The header shows the title of a note conversation as the name
            // of its note; other conversations are named after the question.
            title:
                chatMode === "note" && selectedNote
                    ? selectedNote.title
                    : toSessionTitle(message),
        });
    }

    return (

        <section className="dashboard-panel chat-panel">

            <header className="panel-header">
                <div>
                    <h2>MINDK CHAT</h2>

                    <span>
                        {chatMode === "knowledge"
                            ? "Ask questions about your knowledge base."
                            : "Ask questions about the selected note."}
                    </span>
                </div>
            </header>

            <div className="chat-mode-selector">
                <button
                    className={
                        chatMode === "knowledge"
                            ? "chat-mode-button active"
                            : "chat-mode-button"
                    }

                    disabled={isExistingSession}

                    onClick={() => setNewChatMode("knowledge")}

                >
                    Knowledge Base
                </button>

                <button
                    className={
                        chatMode === "note"
                            ? "chat-mode-button active"
                            : "chat-mode-button"
                    }

                    disabled={isExistingSession || !selectedNote}

                    onClick={() => setNewChatMode("note")}
                >
                    Current Note
                </button>
            </div>

            {chatMode === "note" ? (

                <div className="chat-context">
                    <span>Context:</span>

                    <strong>
                        {isExistingSession
                            ? currentSession?.title
                            : selectedNote?.title}
                    </strong>
                </div>

            ) : (

                <div className="chat-context">
                    <span>Context:</span>

                    <strong>Entire knowledge base</strong>
                </div>

            )}

            <Chat
                messages={messages}
                isSending={isSending}
                isLoadingMessages={isLoadingMessages}
                onSend={handleSend}
                mode={chatMode}
            />

        </section>
    );
}
