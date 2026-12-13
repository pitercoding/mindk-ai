import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import DocumentUpload from "@/components/documents/DocumentUpload";
import { ToastContext, type ToastApi } from "@/context/toast-context";

vi.mock("@/services/documentUploadService", () => ({
    uploadDocument: vi.fn(),
}));

const toast: ToastApi = {
    success: vi.fn(),
    error: vi.fn(),
    info: vi.fn(),
    warning: vi.fn(),
};

describe("DocumentUpload", () => {

    it("lets the keyboard reach the file picker", async () => {
        render(
            <ToastContext.Provider value={toast}>
                <DocumentUpload onUploadSuccess={vi.fn()} />
            </ToastContext.Provider>,
        );

        await userEvent.tab();

        const input = screen.getByLabelText("Choose file");
        expect(input).toHaveFocus();
        // jsdom can focus elements a browser would skip, so check this too.
        expect(input).toBeVisible();
    });
});
