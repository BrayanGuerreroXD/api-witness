import { CircleCheck, CircleX } from "lucide-react";
import type { RecordedResponse, StepResult } from "../api/types";
import { assertionText } from "../components/assertion";
import { EvidenceLabel } from "../components/EvidenceLabel";
import { CodeView } from "../components/LazyCodeView";
import { messages } from "../messages";

const m = messages.runs;

interface Props {
  step: StepResult;
  selected: number;
  onSelect: (assertion: number) => void;
}

function Headers({ headers }: Pick<RecordedResponse, "headers">) {
  return Object.entries(headers ?? {}).map(([name, values]) => (
    <p key={name} className="break-all font-mono text-muted text-sm">
      {name}: {values?.join(", ")}
    </p>
  ));
}

/** The diagnosis, assertions, request and response of one step. */
export function StepResultDetail({ step, selected, onSelect }: Props) {
  const { request, response, assertions, message } = step;
  return (
    <>
      {message && (
        <section aria-label={m.diagnosis} className="rounded border border-failed bg-raised p-2">
          <h2 className="font-semibold text-failed text-sm">{m.diagnosis}</h2>
          <p className="break-words">{message}</p>
        </section>
      )}
      {assertions?.length ? (
        <section aria-label={m.assertions}>
          <h2 className="heading pb-1">{m.assertions}</h2>
          <ul>
            {assertions.map((result, i) => (
              // biome-ignore lint/suspicious/noArrayIndexKey: assertions are identified by position.
              <li key={i} className="border-line border-t">
                <button
                  type="button"
                  aria-pressed={selected === i}
                  onClick={() => onSelect(i)}
                  className="flex w-full flex-col gap-0.5 px-2 py-1 text-left hover:bg-hover aria-pressed:bg-selected"
                >
                  <span className="flex w-full flex-wrap items-center gap-x-2">
                    <span
                      className={`flex items-center gap-1 font-semibold text-sm ${result.passed ? "text-passed" : "text-failed"}`}
                    >
                      {result.passed ? (
                        <CircleCheck aria-hidden="true" size={13} />
                      ) : (
                        <CircleX aria-hidden="true" size={13} />
                      )}
                      {result.passed ? m.passed : m.failed}
                    </span>
                    <span className="font-mono text-sm">{assertionText(result.assertion)}</span>
                    <span className="ml-auto">
                      <EvidenceLabel label={result.label} />
                    </span>
                  </span>
                  {/* A passed check of a body value records neither. */}
                  {(result.expected || result.received) && (
                    <span className="font-mono text-muted text-sm">
                      {m.expected} {result.expected} · {m.received} {result.received}
                    </span>
                  )}
                </button>
              </li>
            ))}
          </ul>
        </section>
      ) : null}
      {request && (
        <section aria-label={m.request} className="flex flex-col gap-1">
          <h2 className="heading">{m.request}</h2>
          <p className="break-all font-mono text-sm">
            {request.method} {request.url}
          </p>
          <Headers headers={request.headers} />
          {request.body && (
            <CodeView
              text={request.body}
              label={messages.code.requestBody}
              language="json"
              numbered={false}
            />
          )}
        </section>
      )}
      <section aria-label={m.response} className="flex flex-col gap-1">
        <h2 className="heading">{m.response}</h2>
        {response ? (
          <>
            <p className="font-mono text-sm">{response.status}</p>
            <Headers headers={response.headers} />
            {response.body && (
              <CodeView
                text={response.body}
                label={messages.code.responseBody}
                language="json"
                numbered={false}
              />
            )}
          </>
        ) : (
          <p className="text-muted">{m.noResponse}</p>
        )}
      </section>
    </>
  );
}
