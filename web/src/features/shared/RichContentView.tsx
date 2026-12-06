import { useEffect, useMemo, useState, type ReactNode } from "react";
import { Code2, Download, Eye, FileText, X } from "lucide-react";
import { copyFor } from "../../i18n/copy";
import type { Locale } from "../../types";

export type TextPreviewMode = "raw" | "code" | "markdown";

const CODE_KEYWORDS = new Set([
  "async",
  "await",
  "break",
  "case",
  "catch",
  "class",
  "const",
  "continue",
  "def",
  "default",
  "defer",
  "delete",
  "else",
  "enum",
  "export",
  "extends",
  "false",
  "finally",
  "fn",
  "for",
  "from",
  "func",
  "function",
  "go",
  "if",
  "impl",
  "import",
  "in",
  "interface",
  "let",
  "match",
  "mut",
  "new",
  "nil",
  "null",
  "package",
  "pub",
  "return",
  "select",
  "struct",
  "switch",
  "throw",
  "true",
  "try",
  "type",
  "use",
  "var",
  "where",
  "while",
]);

const TOKEN_PATTERN =
  /(\/\/[^\n]*|#[^\n]*)|("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|`(?:\\.|[^`\\])*`)|(\b\d+(?:\.\d+)?\b)|(\b[A-Z][A-Za-z0-9_]*\b)|(\b[a-zA-Z_][a-zA-Z0-9_]*\b)/g;

export function highlightCodeLine(line: string): ReactNode[] {
  if (!line) return ["\u00a0"];
  const nodes: ReactNode[] = [];
  let lastIndex = 0;
  let key = 0;
  TOKEN_PATTERN.lastIndex = 0;
  let match: RegExpExecArray | null;
  while ((match = TOKEN_PATTERN.exec(line)) !== null) {
    if (match.index > lastIndex) {
      nodes.push(line.slice(lastIndex, match.index));
    }
    const [full, comment, str, num, typeIdent, word] = match;
    if (comment) {
      nodes.push(
        <span className="tok-comment" key={key++}>
          {full}
        </span>,
      );
    } else if (str) {
      nodes.push(
        <span className="tok-string" key={key++}>
          {full}
        </span>,
      );
    } else if (num) {
      nodes.push(
        <span className="tok-number" key={key++}>
          {full}
        </span>,
      );
    } else if (typeIdent) {
      nodes.push(
        <span className="tok-type" key={key++}>
          {full}
        </span>,
      );
    } else if (word && CODE_KEYWORDS.has(word)) {
      nodes.push(
        <span className="tok-keyword" key={key++}>
          {full}
        </span>,
      );
    } else {
      nodes.push(full);
    }
    lastIndex = match.index + full.length;
  }
  if (lastIndex < line.length) {
    nodes.push(line.slice(lastIndex));
  }
  return nodes;
}

function safeMarkdownHref(raw: string): string | null {
  const trimmed = raw.trim();
  if (
    trimmed.startsWith("https://") ||
    trimmed.startsWith("http://") ||
    trimmed.startsWith("mailto:")
  ) {
    return trimmed;
  }
  return null;
}

function renderInlineMarkdown(text: string): ReactNode[] {
  const nodes: ReactNode[] = [];
  const pattern =
    /(`[^`]+`)|(\*\*[^*]+\*\*)|(\*[^*]+\*)|(\[([^\]]+)\]\(([^)]+)\))/g;
  let lastIndex = 0;
  let key = 0;
  let match: RegExpExecArray | null;
  while ((match = pattern.exec(text)) !== null) {
    if (match.index > lastIndex) {
      nodes.push(text.slice(lastIndex, match.index));
    }
    if (match[1]) {
      nodes.push(<code key={key++}>{match[1].slice(1, -1)}</code>);
    } else if (match[2]) {
      nodes.push(<strong key={key++}>{match[2].slice(2, -2)}</strong>);
    } else if (match[3]) {
      nodes.push(<em key={key++}>{match[3].slice(1, -1)}</em>);
    } else if (match[4]) {
      const label = match[5];
      const href = safeMarkdownHref(match[6]);
      if (href) {
        nodes.push(
          <a href={href} key={key++} rel="noopener noreferrer" target="_blank">
            {label}
          </a>,
        );
      } else {
        nodes.push(label);
      }
    }
    lastIndex = match.index + match[0].length;
  }
  if (lastIndex < text.length) {
    nodes.push(text.slice(lastIndex));
  }
  return nodes;
}

export function renderSafeMarkdown(markdown: string): ReactNode[] {
  const lines = markdown.replace(/\r\n/g, "\n").split("\n");
  const blocks: ReactNode[] = [];
  let i = 0;
  let blockKey = 0;

  while (i < lines.length) {
    const line = lines[i];
    const trimmed = line.trim();

    if (!trimmed) {
      i++;
      continue;
    }

    if (trimmed.startsWith("```")) {
      const codeLines: string[] = [];
      i++;
      while (i < lines.length && !lines[i].trim().startsWith("```")) {
        codeLines.push(lines[i]);
        i++;
      }
      if (i < lines.length) i++;
      blocks.push(
        <div className="code-view" key={blockKey++}>
          {codeLines.map((codeLine, idx) => (
            <div className="code-line" key={idx}>
              <span aria-hidden="true" className="code-line-num">
                {idx + 1}
              </span>
              <span className="code-line-body">
                {highlightCodeLine(codeLine)}
              </span>
            </div>
          ))}
        </div>,
      );
      continue;
    }

    const headingMatch = line.match(/^(#{1,4})\s+(.+)$/);
    if (headingMatch) {
      const level = headingMatch[1].length;
      const children = renderInlineMarkdown(headingMatch[2]);
      if (level === 1) blocks.push(<h2 key={blockKey++}>{children}</h2>);
      else if (level === 2) blocks.push(<h3 key={blockKey++}>{children}</h3>);
      else blocks.push(<h4 key={blockKey++}>{children}</h4>);
      i++;
      continue;
    }

    if (/^(-{3,}|\*{3,})$/.test(trimmed)) {
      blocks.push(<hr key={blockKey++} />);
      i++;
      continue;
    }

    if (trimmed.startsWith("> ")) {
      const quoteLines: string[] = [];
      while (i < lines.length && lines[i].trim().startsWith(">")) {
        quoteLines.push(lines[i].trim().replace(/^>\s?/, ""));
        i++;
      }
      blocks.push(
        <blockquote key={blockKey++}>
          {renderInlineMarkdown(quoteLines.join(" "))}
        </blockquote>,
      );
      continue;
    }

    if (/^[-*+]\s+/.test(trimmed)) {
      const items: string[] = [];
      while (i < lines.length && /^[-*+]\s+/.test(lines[i].trim())) {
        items.push(lines[i].trim().replace(/^[-*+]\s+/, ""));
        i++;
      }
      blocks.push(
        <ul key={blockKey++}>
          {items.map((item, idx) => (
            <li key={idx}>{renderInlineMarkdown(item)}</li>
          ))}
        </ul>,
      );
      continue;
    }

    if (/^\d+\.\s+/.test(trimmed)) {
      const items: string[] = [];
      while (i < lines.length && /^\d+\.\s+/.test(lines[i].trim())) {
        items.push(lines[i].trim().replace(/^\d+\.\s+/, ""));
        i++;
      }
      blocks.push(
        <ol key={blockKey++}>
          {items.map((item, idx) => (
            <li key={idx}>{renderInlineMarkdown(item)}</li>
          ))}
        </ol>,
      );
      continue;
    }

    const paragraph: string[] = [];
    while (
      i < lines.length &&
      lines[i].trim() !== "" &&
      !lines[i].trim().startsWith("```") &&
      !/^(#{1,4}\s+|[-*+]\s+|\d+\.\s+|>\s+)/.test(lines[i].trim())
    ) {
      paragraph.push(lines[i]);
      i++;
    }
    blocks.push(
      <p key={blockKey++}>{renderInlineMarkdown(paragraph.join(" "))}</p>,
    );
  }
  return blocks;
}

export function detectPreferredTextMode(
  text: string,
  title = "",
): TextPreviewMode {
  const lowerTitle = title.trim().toLowerCase();
  if (lowerTitle.endsWith(".md") || lowerTitle.endsWith(".markdown")) {
    return "markdown";
  }
  if (
    /\.(go|ts|tsx|js|jsx|py|rs|java|c|cpp|h|sh|zsh|json|yaml|yml|toml|sql|css|html|xml)$/.test(
      lowerTitle,
    )
  ) {
    return "code";
  }
  if (/^(#{1,3}\s+|```|[-*]\s+.+\n[-*]\s+)/m.test(text)) {
    return "markdown";
  }
  if (
    /[{};]\s*\n|\b(function|const|import|package|func|def|SELECT|INSERT)\b/.test(
      text,
    )
  ) {
    return "code";
  }
  return "raw";
}

function downloadTextAsFile(text: string, title: string) {
  if (typeof document === "undefined") return;
  const cleanBase =
    title
      .trim()
      .replace(/[^a-zA-Z0-9._-]+/g, "-")
      .replace(/^-+|-+$/g, "") || "pastebox-note";
  const fileName = /\.[a-z0-9]{1,6}$/i.test(cleanBase)
    ? cleanBase
    : `${cleanBase}.txt`;
  const url = URL.createObjectURL(
    new Blob([text], { type: "text/plain;charset=utf-8" }),
  );
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = fileName;
  anchor.click();
  URL.revokeObjectURL(url);
}

export function RichContentView({
  text,
  title = "",
  locale,
}: {
  text: string;
  title?: string;
  locale: Locale;
}) {
  const t = copyFor(locale);
  const detected = useMemo(
    () => detectPreferredTextMode(text, title),
    [text, title],
  );
  const [mode, setMode] = useState<TextPreviewMode>(detected);
  useEffect(() => {
    setMode(detected);
  }, [detected]);

  const codeLines = useMemo(
    () => text.replace(/\r\n/g, "\n").split("\n"),
    [text],
  );

  return (
    <div className="rich-content-box">
      <div className="rich-content-toolbar">
        <div
          aria-label="Content preview mode"
          className="rich-mode-switch"
          role="group"
        >
          <button
            aria-pressed={mode === "raw"}
            className={mode === "raw" ? "active" : ""}
            onClick={() => setMode("raw")}
            type="button"
          >
            <FileText aria-hidden="true" size={14} />
            {t("previewRaw")}
          </button>
          <button
            aria-pressed={mode === "code"}
            className={mode === "code" ? "active" : ""}
            onClick={() => setMode("code")}
            type="button"
          >
            <Code2 aria-hidden="true" size={14} />
            {t("previewCode")}
          </button>
          <button
            aria-pressed={mode === "markdown"}
            className={mode === "markdown" ? "active" : ""}
            onClick={() => setMode("markdown")}
            type="button"
          >
            <Eye aria-hidden="true" size={14} />
            {t("previewMarkdown")}
          </button>
        </div>
        <button
          className="ghost-button rich-download-btn"
          onClick={() => downloadTextAsFile(text, title)}
          type="button"
        >
          <Download aria-hidden="true" size={14} />
          {t("downloadTxt")}
        </button>
      </div>

      {mode === "raw" ? <pre className="shared-text">{text}</pre> : null}
      {mode === "code" ? (
        <div className="code-view" role="region" aria-label={t("previewCode")}>
          {codeLines.map((line, idx) => (
            <div className="code-line" key={idx}>
              <span aria-hidden="true" className="code-line-num">
                {idx + 1}
              </span>
              <span className="code-line-body">{highlightCodeLine(line)}</span>
            </div>
          ))}
        </div>
      ) : null}
      {mode === "markdown" ? (
        <div className="markdown-view">{renderSafeMarkdown(text)}</div>
      ) : null}
    </div>
  );
}

export function ImageLightbox({
  src,
  alt,
  locale,
  onClose,
}: {
  src: string;
  alt: string;
  locale: Locale;
  onClose: () => void;
}) {
  const t = copyFor(locale);
  useEffect(() => {
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") onClose();
    }
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [onClose]);

  if (!src) return null;
  return (
    <div
      aria-label={alt}
      aria-modal="true"
      className="lightbox-backdrop"
      onClick={onClose}
      role="dialog"
    >
      <div
        className="lightbox-content"
        onClick={(event) => event.stopPropagation()}
      >
        <button
          aria-label={t("closePreview")}
          className="ghost-button lightbox-close"
          onClick={onClose}
          type="button"
        >
          <X aria-hidden="true" size={18} />
          {t("closePreview")}
        </button>
        <img alt={alt} className="lightbox-image" src={src} />
      </div>
    </div>
  );
}
