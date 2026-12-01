import katex from "katex";
// kit-ui-check-ignore: math renderer sanitizes KaTeX HTML for direct math code fences and marked extensions.
import DOMPurify from "dompurify";
// kit-ui-check-ignore: math tokenizer extensions target the app's marked instance in markdown.ts.
import type { TokenizerAndRendererExtension } from "marked";

interface MathToken {
  type: "inlineMath" | "blockMath";
  raw: string;
  text: string;
  displayMode: boolean;
}

const MATH_MACROS: Record<string, string> = {
  "\\mat": "\\operatorname{mat}",
  "\\ten": "\\operatorname{ten}",
  "\\bigtimes": "\\operatorname*{\\times}",
};

export function renderMath(text: string, displayMode: boolean): string {
  return DOMPurify.sanitize(
    katex.renderToString(text, {
      displayMode,
      throwOnError: false,
      trust: false,
      macros: { ...MATH_MACROS },
    }),
  );
}

function isEscaped(source: string, index: number): boolean {
  let slashes = 0;
  while (index > 0 && source[--index] === "\\") slashes++;
  return slashes % 2 === 1;
}

function delimitedMath(
  source: string,
  open: string,
  close: string,
  displayMode: boolean,
): MathToken | undefined {
  if (!source.startsWith(open)) return;
  let end = source.indexOf(close, open.length);
  while (end !== -1 && isEscaped(source, end)) {
    end = source.indexOf(close, end + close.length);
  }
  if (end === -1) return;
  const text = source.slice(open.length, end);
  if (!text.trim()) return;
  // Dollar delimiters must not turn prices or spaced prose into mathematics.
  if (
    open === "$" &&
    (/\s/.test(text[0]!) ||
      /\s/.test(text.at(-1)!) ||
      text.includes("\n") ||
      /\d/.test(source[end + 1] ?? ""))
  )
    return;
  return {
    type: displayMode ? "blockMath" : "inlineMath",
    raw: source.slice(0, end + close.length),
    text,
    displayMode,
  };
}

export function mathExtensions(): TokenizerAndRendererExtension[] {
  return [
    {
      name: "blockMath",
      level: "block",
      start(source) {
        return source.search(/^ {0,3}(?:\$\$|\\\[)/m);
      },
      tokenizer(source) {
        const indent = source.match(/^ {0,3}/)![0];
        const body = source.slice(indent.length);
        const token =
          delimitedMath(body, "$$", "$$", true) ?? delimitedMath(body, "\\[", "\\]", true);
        if (token) token.raw = indent + token.raw;
        return token;
      },
      renderer(token) {
        return renderMath(token.text, true);
      },
    },
    {
      name: "inlineMath",
      level: "inline",
      start(source) {
        return source.search(/\$|\\[([]/);
      },
      tokenizer(source) {
        return (
          delimitedMath(source, "$$", "$$", true) ??
          delimitedMath(source, "\\[", "\\]", true) ??
          delimitedMath(source, "\\(", "\\)", false) ??
          delimitedMath(source, "$", "$", false)
        );
      },
      renderer(token) {
        return renderMath(token.text, token.displayMode);
      },
    },
  ];
}
