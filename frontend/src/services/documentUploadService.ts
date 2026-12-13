import { apiClient } from "@/api/client";
import type { Document } from "@/types/document";

export async function uploadDocument(
    file: File,
): Promise<Document> {

    const formData = new FormData();

    formData.append(
        "file",
        file,
    );

    return apiClient<Document>(
        "/documents/upload",
        {
            method: "POST",
            body: formData,
        },
    );
}
