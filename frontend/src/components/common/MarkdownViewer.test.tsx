import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import MarkdownViewer from "@/components/common/MarkdownViewer";

vi.mock("@/components/common/CodeHighlighter", () => ({
    default: ({ language, code }: { language: string; code: string }) => (
        <div data-testid="highlighted">{`${language}|${code}`}</div>
    ),
}));

describe("MarkdownViewer", () => {

    it("renders markdown, opening links in a new tab", () => {
        render(<MarkdownViewer content="See [the docs](https://example.com)." />);

        expect(screen.getByRole("link", { name: "the docs" })).toHaveAttribute("target", "_blank");
    });

    it("shows code at once and hands it to the highlighter once loaded", async () => {
        render(<MarkdownViewer content={"```ts\nconst a = 1;\n```"} />);

        expect(screen.getByText("const a = 1;")).toBeInTheDocument();
        expect(await screen.findByTestId("highlighted")).toHaveTextContent("ts|const a = 1;");
    });
});
