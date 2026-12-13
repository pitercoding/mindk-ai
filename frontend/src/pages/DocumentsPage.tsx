import { useCallback, useEffect, useRef, useState } from "react";

import ConfirmDialog from "@/components/common/ConfirmDialog";
import EmptyState from "@/components/common/EmptyState";
import { AlertIcon } from "@/components/common/icons";
import { CardSkeletons } from "@/components/common/Skeleton";
import DocumentList from "@/components/documents/DocumentList";
import DocumentUpload from "@/components/documents/DocumentUpload";

import { useToast } from "@/context/toast-context";

import {
    deleteDocument,
    getDocuments,
    searchDocuments,
} from "@/services/documentService";

import type { Document } from "@/types/document";
import { describeError } from "@/utils/errors";
import { MAX_SEARCH_LENGTH } from "@/utils/limits";

// How long the user has to stop typing before the search is sent.
const SEARCH_DEBOUNCE_MS = 300;


export default function DocumentsPage() {

    const toast = useToast();

    const [documents, setDocuments] = useState<Document[]>([]);
    const [isLoading, setIsLoading] = useState(true);
    const [error, setError] = useState<string | null>(null);
    const [deletingId, setDeletingId] = useState<number | null>(null);
    const [documentToDelete, setDocumentToDelete] = useState<Document | null>(null);
    const [search, setSearch] = useState("");
    // The term that produced the documents on screen, which lags behind the input.
    const [appliedSearch, setAppliedSearch] = useState("");

    const searchTerm = useRef("");
    const searchTimer = useRef<number | undefined>(undefined);
    const latestRequest = useRef(0);


    // Every load of the list goes through here: it runs the current search, if
    // any, and drops the response when a newer request has been made since.
    // Does not touch state before the first await, so it can run from an
    // effect (isLoading starts as true).
    const fetchDocuments = useCallback(async () => {

        window.clearTimeout(searchTimer.current);

        const request = ++latestRequest.current;
        const query = searchTerm.current.trim() ? searchTerm.current : "";

        try {

            const response = query
                ? await searchDocuments(query)
                : await getDocuments();

            if (request !== latestRequest.current) {
                return;
            }

            setDocuments(response);
            setAppliedSearch(query);
            setError(null);

        } catch (error) {

            if (request !== latestRequest.current) {
                return;
            }

            if (query) {

                console.error("Failed to search documents:", error);
                toast.error(describeError(error, "Failed to search documents."));

            } else {

                console.error("Failed to load documents:", error);
                setError("Failed to load documents.");
            }
        }

        setIsLoading(false);
    }, [toast]);


    function reloadDocuments() {
        setIsLoading(true);
        setError(null);

        return fetchDocuments();
    }


    function handleSearch(
        value: string,
    ) {

        setSearch(value);
        searchTerm.current = value;
        window.clearTimeout(searchTimer.current);

        if (!value.trim()) {

            reloadDocuments();

            return;
        }

        searchTimer.current = window.setTimeout(fetchDocuments, SEARCH_DEBOUNCE_MS);
    }


    function requestDelete(id: number) {
        setDocumentToDelete(
            documents.find((document) => document.id === id) ?? null,
        );
    }


    async function handleDelete(target: Document) {

        setDocumentToDelete(null);
        setDeletingId(target.id);

        try {

            await deleteDocument(target.id);

            setDocuments((previous) =>
                previous.filter((document) => document.id !== target.id)
            );

            toast.success("Document deleted.");

        } catch (error) {

            console.error(
                "Failed to delete document:",
                error,
            );

            toast.error(describeError(error, "Failed to delete document."));

        } finally {
            setDeletingId(null);
        }
    }


    useEffect(() => {

        // Deferred to a microtask: the loader sets state once its request
        // resolves, and react-hooks/set-state-in-effect disallows a direct call.
        Promise.resolve().then(fetchDocuments);

        return () => window.clearTimeout(searchTimer.current);
    }, [fetchDocuments]);


    return (
        <section className="documents-page">

            <header className="page-header">

                <div>
                    <h1>
                        Documents
                    </h1>

                    <p>
                        Manage your knowledge documents.
                    </p>
                </div>

            </header>


            <div className="documents-search">

                <input
                    type="text"
                    placeholder="Search documents..."
                    maxLength={MAX_SEARCH_LENGTH}
                    aria-label="Search documents"
                    value={search}
                    onChange={(event) =>
                        handleSearch(event.target.value)
                    }
                />

            </div>


            <DocumentUpload
                onUploadSuccess={reloadDocuments}
            />

            {
                isLoading ? (
                    <CardSkeletons label="Loading documents" />
                ) : error ? (
                    <EmptyState
                        tone="error"
                        icon={<AlertIcon size={20} />}
                        title={error}
                        description="Check your connection and try again."
                        actions={
                            <button
                                type="button"
                                className="btn btn-secondary"
                                onClick={reloadDocuments}
                            >
                                Try again
                            </button>
                        }
                    />
                ) : (
                    <DocumentList
                        documents={documents}
                        deletingId={deletingId}
                        onDelete={requestDelete}
                        search={appliedSearch}
                    />
                )
            }

            {documentToDelete && (
                <ConfirmDialog
                    title="Delete document?"
                    message={`"${documentToDelete.name}" will be permanently deleted.`}
                    onConfirm={() => handleDelete(documentToDelete)}
                    onCancel={() => setDocumentToDelete(null)}
                />
            )}

        </section>
    );
}
