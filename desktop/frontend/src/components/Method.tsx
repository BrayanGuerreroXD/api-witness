const colours: Record<string, string> = {
  GET: "text-accent",
  POST: "text-passed",
  PUT: "text-warning",
  PATCH: "text-warning",
  DELETE: "text-failed",
};

/** An HTTP method; the text carries the meaning, the colour only helps. */
export function Method({ method }: { method: string }) {
  return (
    <span className={`font-mono font-semibold text-xs ${colours[method] ?? "text-muted"}`}>
      {method}
    </span>
  );
}
