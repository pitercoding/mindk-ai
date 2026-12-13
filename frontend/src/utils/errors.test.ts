import { describe, expect, it } from "vitest";

import { ApiError } from "@/api/client";
import { describeError } from "@/utils/errors";

const fallback = "Failed to create note.";

describe("describeError", () => {

    it.each([
        [0, "Could not reach the server. Check your connection."],
        [401, "Your session has expired. Sign in again."],
        [429, "Too many requests. Wait a minute and try again."],
    ])("explains status %i", (status, message) => {
        expect(describeError(new ApiError(status), fallback)).toBe(message);
    });

    it.each([400, 413, 415, 422])("adds the API reason for status %i", (status) => {
        expect(describeError(new ApiError(status, "name exceeds maximum length\n"), fallback))
            .toBe("Failed to create note. Name exceeds maximum length.");
    });

    it("uses the fallback for server errors, other errors and empty reasons", () => {
        expect(describeError(new ApiError(500, "failed to create note"), fallback)).toBe(fallback);
        expect(describeError(new ApiError(400), fallback)).toBe(fallback);
        expect(describeError(new Error("boom"), fallback)).toBe(fallback);
    });
});
