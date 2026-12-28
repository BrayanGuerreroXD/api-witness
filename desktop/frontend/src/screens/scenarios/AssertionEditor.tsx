import { X } from "lucide-react";
import type { Assertion, Issue } from "../../api/types";
import { Select, TextInput } from "../../components/Field";
import { messages } from "../../messages";
import { type AssertionKind, assertionKinds, kindOf, ofKind, parseValue, valueText } from "./model";

const m = messages.editor;

interface Props {
  index: number;
  assertion: Assertion;
  issues: Issue[];
  onChange: (assertion: Assertion) => void;
  onRemove: () => void;
}

/** The value the person types for the kind of assertion. */
function Expected({ n, a, onChange }: { n: number; a: Assertion; onChange: Props["onChange"] }) {
  const kind = kindOf(a);
  const label = { "aria-label": m.expected(n), className: "w-40" };
  if (kind === "exists") return null;
  if (kind === "status" || kind === "max_ms") {
    return (
      <TextInput
        {...label}
        type="number"
        value={a[kind] ?? ""}
        onChange={(e) => onChange({ ...a, [kind]: Number(e.target.value) })}
      />
    );
  }
  if (kind === "in") {
    return (
      <TextInput
        {...label}
        value={(a.in ?? []).map(valueText).join(", ")}
        onChange={(e) =>
          onChange({
            ...a,
            in: e.target.value.split(",").map((v) => parseValue(v.trim(), a.in?.[0])),
          })
        }
      />
    );
  }
  const key = kind === "equals" ? "equals" : kind === "type" ? "type" : "header";
  return (
    <TextInput
      {...label}
      value={valueText(a[key] ?? "")}
      onChange={(e) =>
        onChange({
          ...a,
          // A new assertion holds "", which says nothing about the type yet.
          [key]:
            kind === "equals"
              ? parseValue(e.target.value, a.equals === "" ? undefined : a.equals)
              : e.target.value,
        })
      }
    />
  );
}

export function AssertionEditor({ index, assertion, issues, onChange, onRemove }: Props) {
  const n = index + 1;
  const kind = kindOf(assertion);
  const onBody = kind === "exists" || kind === "type" || kind === "in" || kind === "equals";
  return (
    <li className="flex flex-col gap-1 border-line border-t py-1">
      <div className="flex flex-wrap items-center gap-1">
        <Select
          aria-label={m.kind(n)}
          value={kind}
          onChange={(e) => onChange(ofKind(e.target.value as AssertionKind, assertion))}
        >
          {assertionKinds.map((k) => (
            <option key={k} value={k}>
              {m.kinds[k]}
            </option>
          ))}
        </Select>
        {onBody && (
          <TextInput
            aria-label={m.path(n)}
            value={assertion.body ?? ""}
            onChange={(e) => onChange({ ...assertion, body: e.target.value })}
            className="w-32"
          />
        )}
        <Expected n={n} a={assertion} onChange={onChange} />
        <TextInput
          aria-label={m.evidence(n)}
          placeholder={m.evidence(n)}
          value={assertion.evidence ?? ""}
          onChange={(e) => onChange({ ...assertion, evidence: e.target.value || undefined })}
          className="min-w-40 flex-1"
        />
        <button type="button" className="btn" aria-label={m.removeAssertion(n)} onClick={onRemove}>
          <X aria-hidden="true" size={13} />
        </button>
      </div>
      {issues.map((issue) => (
        <p key={`${issue.code}-${issue.message}`} className="text-sm text-warning">
          {issue.message}{" "}
          {issue.code === "unbacked_assertion" && issue.suggestion && (
            <button
              type="button"
              className="btn break-all"
              onClick={() => onChange({ ...assertion, evidence: issue.suggestion })}
            >
              {m.applySuggestion(issue.suggestion)}
            </button>
          )}
        </p>
      ))}
    </li>
  );
}
