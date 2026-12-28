import { TriangleAlert } from "lucide-react";
import type { ApiError } from "../api/errors";
import { messages } from "../messages";

export function Loading({ text = messages.states.loading }: { text?: string }) {
  return (
    <p role="status" className="p-4 text-muted">
      {text}
    </p>
  );
}

interface Props {
  error: ApiError;
  retry?: () => void;
  /** Shown above what could still be loaded, without taking the whole area. */
  inline?: boolean;
}

/** A failure with its code and the next step (DK-8). */
export function ErrorState({ error, retry, inline }: Props) {
  return (
    <div
      role="alert"
      className={`flex flex-col items-start gap-1 p-3 ${inline ? "border-line border-b bg-raised" : "m-auto max-w-lg"}`}
    >
      <p className="flex items-center gap-1 font-semibold text-warning">
        <TriangleAlert aria-hidden="true" size={15} />
        {messages.states.failed}
      </p>
      <p className="break-words">{error.message}</p>
      {error.hint && <p className="text-muted">{messages.states.hint(error.hint)}</p>}
      <p className="font-mono text-muted text-xs">{error.code}</p>
      {retry && (
        <button type="button" className="btn" onClick={retry}>
          {messages.states.retry}
        </button>
      )}
    </div>
  );
}
