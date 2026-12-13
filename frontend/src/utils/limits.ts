// The same limits the API enforces, so most mistakes are caught before a
// request. The API remains the authority: it counts bytes where the browser
// counts characters.
export const MAX_NOTE_TITLE_LENGTH = 200;
export const MAX_NOTE_CONTENT_LENGTH = 50_000;
export const MAX_CHAT_MESSAGE_LENGTH = 8_000;
export const MAX_SESSION_TITLE_LENGTH = 200;
export const MAX_SEARCH_LENGTH = 500;

export const MAX_UPLOAD_BYTES = 10 * 1024 * 1024;
export const UPLOAD_EXTENSIONS = [".pdf", ".md", ".txt"];

/** Why a file cannot be uploaded, or null when it can. */
export function uploadProblem(file: File): string | null {

    const name = file.name.toLowerCase();

    if (!UPLOAD_EXTENSIONS.some((extension) => name.endsWith(extension))) {
        return "Choose a PDF, Markdown or text file.";
    }

    if (file.size > MAX_UPLOAD_BYTES) {
        return "The file is larger than 10 MB.";
    }

    return null;
}
