import { lazy, Suspense } from "react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";

import type { Components } from "react-markdown";

// The highlighter is large, so it is only downloaded when there is code to
// color. If that fails, the code stays plain instead of breaking the page.
const CodeHighlighter = lazy(() =>
    import("@/components/common/CodeHighlighter").catch(() => ({
        default: ({ code }: { language: string; code: string }) => <code>{code}</code>,
    })),
);

interface MarkdownViewerProps {
    content: string;
}

export default function MarkdownViewer({
    content,
}: MarkdownViewerProps) {

    const components: Components = {
        a({
            children,
            href,
            ...props
        }) {
            return (
                <a
                    href={href}
                    target="_blank"
                    rel="noreferrer"
                    {...props}
                >
                    {children}
                </a>
            );
        },
        table({
            children,
            ...props
        }) {
            return (
                <div className="markdown-table-wrapper">
                    <table {...props}>
                        {children}
                    </table>
                </div>
            );
        },
        code({
            children,
            className,
            ...props
        }) {
            const match = /language-(.+)/.exec(className ?? "");

            if (match) {
                const code = String(children).replace(/\n$/, "");

                return (
                    // The code is readable right away; colors follow once the
                    // highlighter has loaded.
                    <Suspense fallback={<code>{code}</code>}>
                        <CodeHighlighter language={match[1]} code={code} />
                    </Suspense>
                );
            }

            return (
                <code
                    className={className}
                    {...props}
                >
                    {children}
                </code>
            );
        },
    };

    return (
        <div className="markdown-viewer">

            <ReactMarkdown
                remarkPlugins={[remarkGfm]}
                components={components}
            >
                {content}
            </ReactMarkdown>

        </div>
    );
}
