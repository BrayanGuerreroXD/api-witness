import { java } from "@codemirror/lang-java";
import { json } from "@codemirror/lang-json";
import { yaml } from "@codemirror/lang-yaml";
import { HighlightStyle, syntaxHighlighting } from "@codemirror/language";
import { EditorState, type Extension, RangeSetBuilder } from "@codemirror/state";
import { Decoration, EditorView, highlightSpecialChars, lineNumbers } from "@codemirror/view";
import { tags } from "@lezer/highlight";
import { useEffect, useRef } from "react";

const languages = { java, json, yaml, text: (): Extension => [] };

export type Language = keyof typeof languages;

const colour = (name: string) => `var(--aw-code-${name})`;

const highlighting = syntaxHighlighting(
  HighlightStyle.define([
    { tag: [tags.keyword, tags.modifier, tags.bool, tags.null], color: colour("keyword") },
    { tag: [tags.string, tags.special(tags.string)], color: colour("string") },
    { tag: tags.number, color: colour("number") },
    { tag: tags.comment, color: colour("comment") },
    { tag: [tags.meta, tags.annotation], color: colour("meta") },
    { tag: [tags.typeName, tags.className, tags.propertyName], color: colour("type") },
  ]),
);

const theme = EditorView.theme({
  "&": { height: "100%", backgroundColor: "var(--aw-surface)", color: "var(--aw-text)" },
  "&.cm-focused": { outline: "none" },
  ".cm-scroller": { fontFamily: "var(--aw-font-code)", fontSize: "var(--aw-text-sm)" },
  ".cm-gutters": {
    backgroundColor: "var(--aw-surface-raised)",
    color: "var(--aw-text-muted)",
    borderRight: "1px solid var(--aw-border)",
  },
  ".cm-line.cm-cited": { backgroundColor: "var(--aw-code-highlight)" },
});

/** Marks the lines from..to, counted in the numbering of the file. */
function cited(first: number, from: number, to: number): Extension {
  return EditorView.decorations.of((view) => {
    const builder = new RangeSetBuilder<Decoration>();
    for (let n = from; n <= to; n++) {
      const index = n - first + 1;
      if (index < 1 || index > view.state.doc.lines) continue;
      const line = view.state.doc.line(index);
      builder.add(line.from, line.from, Decoration.line({ class: "cm-cited" }));
    }
    return builder.finish();
  });
}

/** Indents wrapped rows past their line, so that code stays readable when narrow. */
const hangingIndent = EditorView.decorations.of((view) => {
  const builder = new RangeSetBuilder<Decoration>();
  for (let n = 1; n <= view.state.doc.lines; n++) {
    const line = view.state.doc.line(n);
    const indent = line.text.length - line.text.trimStart().length + 2;
    const style = `text-indent: -${indent}ch; padding-left: calc(${indent}ch + 6px)`;
    builder.add(line.from, line.from, Decoration.line({ attributes: { style } }));
    // The indentation itself must not wrap, or the first row is left blank.
    if (indent > 2) {
      const to = line.from + indent - 2;
      builder.add(line.from, to, Decoration.mark({ attributes: { style: "white-space: pre" } }));
    }
  }
  return builder.finish();
});

interface Props {
  /** Shown as text only, never as markup (DK-14). */
  text: string;
  label: string;
  language?: Language;
  /** Number of the first line of text in its file. */
  firstLine?: number;
  highlight?: { from: number; to: number };
  numbered?: boolean;
}

/** A read-only code viewer. */
export function CodeView({
  text,
  label,
  language = "text",
  firstLine = 1,
  highlight,
  numbered = true,
}: Props) {
  const host = useRef<HTMLDivElement>(null);
  const from = highlight?.from;
  const to = highlight?.to;

  useEffect(() => {
    if (!host.current) return;
    const view = new EditorView({
      parent: host.current,
      state: EditorState.create({
        doc: text,
        extensions: [
          EditorState.readOnly.of(true),
          EditorView.editable.of(false),
          EditorView.contentAttributes.of({
            "aria-label": label,
            "aria-readonly": "true",
            tabindex: "0",
          }),
          // Bidirectional and invisible characters are drawn, not obeyed (Trojan Source).
          highlightSpecialChars({ addSpecialChars: /[\u202a-\u202c\u2068]/g }),
          EditorView.lineWrapping,
          hangingIndent,
          numbered ? lineNumbers({ formatNumber: (n) => String(n + firstLine - 1) }) : [],
          from === undefined || to === undefined ? [] : cited(firstLine, from, to),
          languages[language](),
          highlighting,
          theme,
        ],
      }),
    });
    return () => view.destroy();
  }, [text, label, language, firstLine, from, to, numbered]);

  return <div ref={host} className="min-w-0 overflow-hidden rounded border border-line" />;
}
