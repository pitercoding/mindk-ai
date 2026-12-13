import { useState } from "react";

import { useToast } from "@/context/toast-context";

import { uploadDocument } from "../../services/documentUploadService";
import { describeError } from "@/utils/errors";
import { UPLOAD_EXTENSIONS, uploadProblem } from "@/utils/limits";

interface DocumentUploadProps {
    onUploadSuccess: () => void;
}

export default function DocumentUpload({
    onUploadSuccess,
}: DocumentUploadProps) {
    const [file, setFile] = useState<File | null>(null);
    const [uploading, setUploading] = useState(false);

    const toast = useToast();

    function handleFileChange(
        event: React.ChangeEvent<HTMLInputElement>
    ) {
        const selectedFile = event.target.files?.[0];

        // Lets the same file be chosen again after a refusal or an upload.
        event.target.value = "";

        if (!selectedFile) {
            return;
        }

        const problem = uploadProblem(selectedFile);

        if (problem) {
            toast.warning(problem);
            setFile(null);
            return;
        }

        setFile(selectedFile);
    }

    async function handleUpload() {
        if (!file) {
            toast.warning("Please select a file first.");
            return;
        }

        try {
            setUploading(true);

            await uploadDocument(file);

            toast.success("Document uploaded successfully.");

            setFile(null);

            onUploadSuccess();

        } catch (error) {
            console.error(error);

            toast.error(describeError(error, "Error uploading document."));

        } finally {
            setUploading(false);
        }
    }

    return (
        <div className="document-upload">

            <h2>
                Upload Document
            </h2>

            <p>
                PDF, Markdown or text files, up to 10 MB.
            </p>


            <div className="document-upload-actions">

                <label className="btn btn-secondary">

                    Choose file

                    <input
                        type="file"
                        accept={UPLOAD_EXTENSIONS.join(",")}
                        onChange={handleFileChange}
                        disabled={uploading}
                        className="sr-only"
                    />

                </label>


                <button
                    className="btn btn-primary"
                    onClick={handleUpload}
                    disabled={uploading}
                >
                    {
                        uploading
                            ? "Uploading..."
                            : "Upload document"
                    }
                </button>

            </div>

            {file && (
                <p>
                    Selected file: {file.name}
                </p>
            )}

        </div>
    );
}
