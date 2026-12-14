// The deep imports are declared by the package types, which tsconfig does not
// load on its own.
/// <reference types="react-syntax-highlighter" />

import SyntaxHighlighter from "react-syntax-highlighter/dist/esm/prism-light";
import oneDark from "react-syntax-highlighter/dist/esm/styles/prism/one-dark";

import bash from "react-syntax-highlighter/dist/esm/languages/prism/bash";
import c from "react-syntax-highlighter/dist/esm/languages/prism/c";
import cpp from "react-syntax-highlighter/dist/esm/languages/prism/cpp";
import csharp from "react-syntax-highlighter/dist/esm/languages/prism/csharp";
import css from "react-syntax-highlighter/dist/esm/languages/prism/css";
import diff from "react-syntax-highlighter/dist/esm/languages/prism/diff";
import docker from "react-syntax-highlighter/dist/esm/languages/prism/docker";
import go from "react-syntax-highlighter/dist/esm/languages/prism/go";
import java from "react-syntax-highlighter/dist/esm/languages/prism/java";
import javascript from "react-syntax-highlighter/dist/esm/languages/prism/javascript";
import json from "react-syntax-highlighter/dist/esm/languages/prism/json";
import jsx from "react-syntax-highlighter/dist/esm/languages/prism/jsx";
import markdown from "react-syntax-highlighter/dist/esm/languages/prism/markdown";
import markup from "react-syntax-highlighter/dist/esm/languages/prism/markup";
import python from "react-syntax-highlighter/dist/esm/languages/prism/python";
import rust from "react-syntax-highlighter/dist/esm/languages/prism/rust";
import sql from "react-syntax-highlighter/dist/esm/languages/prism/sql";
import tsx from "react-syntax-highlighter/dist/esm/languages/prism/tsx";
import typescript from "react-syntax-highlighter/dist/esm/languages/prism/typescript";
import yaml from "react-syntax-highlighter/dist/esm/languages/prism/yaml";

// Only common languages are bundled; code in other languages is shown without
// colors. Each definition also registers its aliases, such as "ts" or "html".
const LANGUAGES = {
    bash, c, cpp, csharp, css, diff, docker, go, java, javascript,
    json, jsx, markdown, markup, python, rust, sql, tsx, typescript, yaml,
};

for (const [name, definition] of Object.entries(LANGUAGES)) {
    SyntaxHighlighter.registerLanguage(name, definition);
}

interface CodeHighlighterProps {
    language: string;
    code: string;
}

export default function CodeHighlighter({
    language,
    code,
}: CodeHighlighterProps) {

    return (
        <SyntaxHighlighter
            language={language}
            PreTag="div"
            style={oneDark}
            customStyle={{
                margin: 0,
                padding: "18px",
                background: "transparent",
            }}
            codeTagProps={{
                style: {
                    fontFamily: "inherit",
                },
            }}
        >
            {code}
        </SyntaxHighlighter>
    );
}
