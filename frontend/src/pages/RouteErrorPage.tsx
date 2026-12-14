import EmptyState from "@/components/common/EmptyState";
import { AlertIcon } from "@/components/common/icons";

// Shown when a page cannot be rendered. The usual cause is a tab left open
// across a deployment, asking for a file that no longer exists.
export default function RouteErrorPage() {
    return (
        <EmptyState
            tone="error"
            icon={<AlertIcon size={20} />}
            title="This page could not be loaded."
            description="Reload to get the latest version."
            actions={
                <button
                    type="button"
                    className="btn btn-primary"
                    onClick={() => window.location.reload()}
                >
                    Reload
                </button>
            }
        />
    );
}
