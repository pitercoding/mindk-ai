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

    it.each([
        ["an unsupported type", new File(["x"], "image.png"), "Choose a PDF, Markdown or text file."],
        ["a file over the limit", new File([new Uint8Array(10 * 1024 * 1024 + 1)], "big.txt"), "The file is larger than 10 MB."],
    ])("refuses %s before uploading", async (_, file, message) => {
        render(
            <ToastContext.Provider value={toast}>
                <DocumentUpload onUploadSuccess={vi.fn()} />
            </ToastContext.Provider>,
        );

        // The accept attribute is only a hint in the browser's file dialog.
        await userEvent.setup({ applyAccept: false })
            .upload(screen.getByLabelText("Choose file"), file);

        expect(toast.warning).toHaveBeenCalledWith(message);
        expect(screen.queryByText(/Selected file/)).not.toBeInTheDocument();
    });

    it("accepts a supported file, whatever the case of its extension", async () => {
        render(
            <ToastContext.Provider value={toast}>
                <DocumentUpload onUploadSuccess={vi.fn()} />
            </ToastContext.Provider>,
        );

        await userEvent.upload(screen.getByLabelText("Choose file"), new File(["x"], "NOTES.MD"));

        expect(screen.getByText("Selected file: NOTES.MD")).toBeInTheDocument();
    });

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
