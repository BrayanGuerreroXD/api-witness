/** A failure as the core reports it: a stable code, a message and a next step. */
export class ApiError extends Error {
  readonly code: string;
  readonly hint?: string;

  constructor(code: string, message: string, hint?: string) {
    super(message);
    this.name = "ApiError";
    this.code = code;
    this.hint = hint;
  }
}

/** Reads any failure; a binding error carries the core's answer in `cause`. */
export function toApiError(error: unknown): ApiError {
  if (error instanceof ApiError) return error;
  const cause = (error as { cause?: { code?: unknown; message?: unknown; hint?: unknown } })?.cause;
  if (typeof cause?.code === "string") {
    const hint = typeof cause.hint === "string" ? cause.hint : undefined;
    return new ApiError(cause.code, String(cause.message ?? cause.code), hint);
  }
  return new ApiError("internal", error instanceof Error ? error.message : String(error));
}
