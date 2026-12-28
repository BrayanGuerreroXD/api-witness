import { ArrowDown, ArrowUp, Plus, Trash2 } from "lucide-react";
import { useState } from "react";
import type { Issue, Step } from "../../api/types";
import { Check, Field, Select, TextArea, TextInput } from "../../components/Field";
import { messages } from "../../messages";
import { AssertionEditor } from "./AssertionEditor";
import { ofKind, orNone } from "./model";
import { ValueRows } from "./ValueRows";

const m = messages.editor;

interface Props {
  index: number;
  total: number;
  step: Step;
  operations: string[];
  /** The findings of this step. */
  issues: Issue[];
  onChange: (step: Step) => void;
  onMove: (by: -1 | 1) => void;
  onRemove: () => void;
}

/** The body as JSON text; only valid JSON reaches the scenario. */
function Body({ value, onChange }: { value: unknown; onChange: (body: unknown) => void }) {
  const show = (v: unknown) => (v === undefined ? "" : JSON.stringify(v, null, 2));
  const [draft, setDraft] = useState({ of: value, text: show(value), bad: false });
  // Undo and redo change the value from outside the text.
  if (draft.of !== value) setDraft({ of: value, text: show(value), bad: false });
  return (
    <Field label={m.body}>
      <TextArea
        rows={Math.min(10, draft.text.split("\n").length + 1)}
        value={draft.text}
        onChange={(e) => {
          const text = e.target.value;
          try {
            const next = text.trim() ? JSON.parse(text) : undefined;
            setDraft({ of: next, text, bad: false });
            onChange(next);
          } catch {
            setDraft({ of: value, text, bad: true });
          }
        }}
      />
      {draft.bad && <span className="text-warning">{m.badBody}</span>}
    </Field>
  );
}

/** One step of a scenario, in edit mode. */
export function StepEditor(props: Props) {
  const { index, total, step, operations, issues, onChange, onMove, onRemove } = props;
  const request = step.request ?? {};
  const assertions = step.assert ?? [];
  const part = (name: "path" | "query" | "headers", values: Record<string, unknown>) =>
    onChange({ ...step, request: { ...request, [name]: orNone(values) } });
  const inAssertion = (i: number) => issues.filter((x) => x.path?.includes(`.assert[${i}]`));
  const general = issues.filter((x) => !x.path?.includes(".assert["));

  return (
    <section
      aria-label={messages.step.title(index + 1, step.id)}
      className="flex flex-col gap-2 rounded border border-line p-2"
    >
      <div className="flex flex-wrap items-end gap-2">
        <Field label={m.stepId}>
          <TextInput value={step.id} onChange={(e) => onChange({ ...step, id: e.target.value })} />
        </Field>
        <Field label={m.operation}>
          <Select
            value={step.operation}
            onChange={(e) => onChange({ ...step, operation: e.target.value })}
          >
            {[...new Set([step.operation, ...operations])].map((id) => (
              <option key={id} value={id}>
                {id}
              </option>
            ))}
          </Select>
        </Field>
        <Field label={m.condition}>
          <TextInput
            value={step.condition ?? ""}
            onChange={(e) => onChange({ ...step, condition: e.target.value || undefined })}
          />
        </Field>
        <span className="ml-auto flex gap-1">
          <button
            type="button"
            className="btn"
            disabled={index === 0}
            aria-label={m.moveUp(step.id)}
            onClick={() => onMove(-1)}
          >
            <ArrowUp aria-hidden="true" size={13} />
          </button>
          <button
            type="button"
            className="btn"
            disabled={index === total - 1}
            aria-label={m.moveDown(step.id)}
            onClick={() => onMove(1)}
          >
            <ArrowDown aria-hidden="true" size={13} />
          </button>
          <button
            type="button"
            className="btn"
            aria-label={m.removeStep(step.id)}
            onClick={onRemove}
          >
            <Trash2 aria-hidden="true" size={13} />
          </button>
        </span>
      </div>
      <Check
        label={m.always}
        checked={step.always ?? false}
        onChange={(e) => onChange({ ...step, always: e.target.checked || undefined })}
      />
      {general.map((issue) => (
        <p key={`${issue.code}-${issue.message}`} className="text-sm text-warning">
          {issue.message}
        </p>
      ))}
      <ValueRows
        title={messages.step.path}
        values={request.path ?? {}}
        onChange={(v) => part("path", v)}
      />
      <ValueRows
        title={messages.step.query}
        values={request.query ?? {}}
        onChange={(v) => part("query", v)}
      />
      <ValueRows
        title={messages.step.headers}
        values={request.headers ?? {}}
        onChange={(v) => part("headers", v)}
        textOnly
      />
      <Body
        value={request.body}
        onChange={(body) => onChange({ ...step, request: { ...request, body } })}
      />
      <ValueRows
        title={messages.step.extract}
        values={step.extract ?? {}}
        onChange={(v) => onChange({ ...step, extract: orNone(v) as Record<string, string> })}
        textOnly
      />
      <fieldset>
        <legend className="heading">{messages.step.assertions}</legend>
        <ul>
          {assertions.map((assertion, i) => (
            <AssertionEditor
              // biome-ignore lint/suspicious/noArrayIndexKey: assertions are identified by position.
              key={i}
              index={i}
              assertion={assertion}
              issues={inAssertion(i)}
              onChange={(next) =>
                onChange({ ...step, assert: assertions.map((a, j) => (j === i ? next : a)) })
              }
              onRemove={() => onChange({ ...step, assert: assertions.filter((_, j) => j !== i) })}
            />
          ))}
        </ul>
        <button
          type="button"
          className="btn"
          onClick={() => onChange({ ...step, assert: [...assertions, ofKind("status")] })}
        >
          <Plus aria-hidden="true" size={13} />
          {m.addAssertion}
        </button>
      </fieldset>
    </section>
  );
}
