import { ApiError } from "@/api/client";

// Statuses whose response body is a short explanation written for the caller.
const EXPLAINED_STATUSES = [400, 413, 415, 422];

// A longer body, or markup, comes from something between us and the API.
const MAX_DETAIL_LENGTH = 200;

/**
 * Turns a failed request into a message for the user. The fallback says what
 * failed; it is used as is when there is nothing more useful to add.
 */
export function describeError(error: unknown, fallback: string): string {

    if (!(error instanceof ApiError)) {
        return fallback;
    }

    if (error.status === 0) {
        return "Could not reach the server. Check your connection.";
    }

    if (error.status === 401) {
        return "Your session has expired. Sign in again.";
    }

    if (error.status === 429) {
        return "Too many requests. Wait a minute and try again.";
    }

    const detail = error.detail.trim();

    if (
        !EXPLAINED_STATUSES.includes(error.status) ||
        !detail ||
        detail.length > MAX_DETAIL_LENGTH ||
        detail.startsWith("<")
    ) {
        return fallback;
    }

    return `${fallback} ${detail[0].toUpperCase()}${detail.slice(1)}.`;
}
