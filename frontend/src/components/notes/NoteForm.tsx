import { useState, type FormEvent } from "react";

import type { Note } from "@/types/note";
import { MAX_NOTE_CONTENT_LENGTH, MAX_NOTE_TITLE_LENGTH } from "@/utils/limits";

interface NoteFormProps {
    selectedNote?: Note | null;
    isSaving: boolean;
    onCreated: (note: Omit<Note, "id">) => Promise<boolean>;
    onUpdated: (id: number, note: Omit<Note, "id">) => Promise<boolean>;
}

export default function NoteForm({
    selectedNote,
    isSaving,
    onCreated,
    onUpdated,
}: NoteFormProps) {

    const [title, setTitle] = useState(selectedNote?.title ?? "");
    const [content, setContent] = useState(selectedNote?.content ?? "");

    async function handleSubmit(
        event: FormEvent<HTMLFormElement>
    ) {
        event.preventDefault();

        const trimmedTitle = title.trim();
        const trimmedContent = content.trim();

        if (!trimmedTitle || !trimmedContent) {
            return;
        }

        const success = selectedNote
            ? await onUpdated(
                selectedNote.id,
                {
                    title: trimmedTitle,
                    content: trimmedContent,
                }
            )
            : await onCreated({
                title: trimmedTitle,
                content: trimmedContent,
            });

        if (success) {
            setTitle("");
            setContent("");
        }
    }

    return (
        <form onSubmit={handleSubmit}>

            <input
                type="text"
                placeholder="Title"
                aria-label="Title"
                maxLength={MAX_NOTE_TITLE_LENGTH}
                value={title}
                onChange={(event) =>
                    setTitle(event.target.value)
                }
            />

            <textarea
                placeholder="Content"
                aria-label="Content"
                maxLength={MAX_NOTE_CONTENT_LENGTH}
                value={content}
                onChange={(event) =>
                    setContent(event.target.value)
                }
            />

            <button
                type="submit"
                className="btn btn-primary"
                disabled={isSaving}
            >

                {
                    isSaving
                        ? "Saving..."
                        : selectedNote
                            ? "Update Note"
                            : "Save Note"
                }

            </button>

        </form>
    );
}
